package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

const chunkSize = 4 * 1024 * 1024
const maxChunkSize = 8 * 1024 * 1024

func (a *app) resumable(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	name, digest, rel := q.Get("name"), q.Get("sha256"), q.Get("path")
	total, e := strconv.ParseInt(q.Get("size"), 10, 64)
	d, de := hex.DecodeString(digest)
	if e != nil || total < 0 || total > maxUpload || de != nil || len(d) != 32 || hex.EncodeToString(d) != digest || !validName(name) {
		fail(w, 400, "転送情報が不正です")
		return
	}
	op := q.Get("op")
	if op != "status" && op != "discard" && op != "chunk" && op != "finish" {
		fail(w, 400, "不明な操作")
		return
	}
	skip := q.Get("skip") == "1"
	var data []byte
	var offset int64
	if op == "chunk" {
		if a.chunkRequests.Add(1) > 4 {
			a.chunkRequests.Add(-1)
			w.Header().Set("Retry-After", "1")
			fail(w, 429, "同時チャンク処理の上限です。再試行してください")
			return
		}
		defer a.chunkRequests.Add(-1)
		offset, e = strconv.ParseInt(q.Get("offset"), 10, 64)
		if e != nil || offset < 0 || offset > total {
			fail(w, 400, "位置が不正です")
			return
		}
		data, e = io.ReadAll(http.MaxBytesReader(w, r.Body, maxChunkSize))
		if e != nil || len(data) == 0 || int64(len(data)) > total-offset {
			fail(w, 400, "チャンクが不正です")
			return
		}
		h := sha256.Sum256(data)
		if hex.EncodeToString(h[:]) != q.Get("chunkHash") {
			fail(w, 422, "チャンクのSHA-256不一致")
			return
		}
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	root := a.rootPath()
	if shareName := q.Get("share"); shareName != "" {
		s, ok := a.shares[shareName]
		if !ok || s.ReadOnly {
			fail(w, 403, "共有先に書き込めません")
			return
		}
		real, err := filepath.EvalSymlinks(s.Root)
		if err != nil || filepath.Clean(real) != filepath.Clean(s.Root) {
			fail(w, 403, "共有先が変更されました")
			return
		}
		root = s.Root
	}
	dir, rel, e := uploadFolder(root, rel, q.Get("subdir"), op == "status")
	if e != nil {
		fail(w, 400, "保存先がありません")
		return
	}
	key := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", name, total, digest)))
	tmp := filepath.Join(dir, fmt.Sprintf(".ifb-upload-resume-%x", key))
	// The guard is created BEFORE any stage mutation. A process crash or
	// uncertain rollback leaves it in place; only explicit discard clears it.
	guard := tmp + ".guard"
	_, guardErr := os.Lstat(guard)
	if guardErr != nil && !os.IsNotExist(guardErr) {
		fail(w, 500, "転送保護状態を確認できません")
		return
	}
	if guardErr == nil && op != "discard" {
		fail(w, 409, "転送状態が不確実です。中断データを破棄してください")
		return
	}
	var n int64
	st, e := os.Lstat(tmp)
	if e == nil {
		if !st.Mode().IsRegular() {
			fail(w, 409, "一時ファイルが不正です")
			return
		}
		n = st.Size()
	} else if !os.IsNotExist(e) {
		fail(w, 500, "一時ファイルを確認できません")
		return
	}
	if n > total && op != "discard" {
		fail(w, 409, "一時ファイルのサイズが不正です。破棄してください")
		return
	}
	switch op {
	case "status":
		if skip && n == 0 && st == nil && identicalDestination(root, rel, name, total, digest) {
			reply(w, 200, map[string]any{"offset": total, "skipped": true, "sha256": digest, "name": name})
			return
		}
		free, known := availableBytes(dir)
		if known && uint64(total-n) > free {
			fail(w, 507, "保存先の空き容量が不足しています")
			return
		}
		reply(w, 200, map[string]any{"offset": n, "spaceKnown": known, "availableBytes": free, "maxChunkBytes": maxChunkSize})
		return
	case "discard":
		if st != nil {
			if os.Remove(tmp) != nil {
				fail(w, 500, "破棄できません")
				return
			}
		}
		// Remove the data first. Never unlock a stage that failed to discard.
		if err := clearResumeGuard(guard); err != nil {
			fail(w, 500, "転送保護状態を解除できません")
			return
		}
		reply(w, 200, map[string]any{"offset": 0})
		return
	case "chunk":
		if n != offset {
			reply(w, 409, map[string]any{"error": "位置が一致しません", "offset": n})
			return
		}
		if free, known := availableBytes(dir); known && uint64(len(data)) > free {
			fail(w, 507, "空き容量不足")
			return
		}
		if e := createResumeGuard(guard); e != nil {
			if resumeDiskFull(e) {
				fail(w, 507, "転送保護状態を保存する空き容量がありません")
			} else {
				fail(w, 500, "転送保護状態を保存できません")
			}
			return
		}
		f, e := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY, 0600)
		if e != nil {
			fail(w, 500, "保存できません")
			return
		}
		e, rollback := writeResumeChunk(f, data, n)
		if e != nil {
			if rollback != nil {
				quarantine := tmp + ".failed-" + strconv.FormatInt(time.Now().UnixNano(), 10)
				if qe := os.Rename(tmp, quarantine); qe != nil {
					fail(w, 500, "復元・隔離に失敗しました。中断データを破棄してください")
					return
				}
				fail(w, 500, "復元失敗。一時データを隔離しました。再転送してください")
				return
			}
			if err := clearResumeGuard(guard); err != nil {
				fail(w, 500, "転送保護状態を解除できません。破棄してください")
				return
			}
			if resumeDiskFull(e) {
				fail(w, 507, "空き容量不足。転送位置を復元しました")
				return
			}
			fail(w, 500, "書き込み失敗。転送位置を復元しました")
			return
		}
		if err := clearResumeGuard(guard); err != nil {
			fail(w, 500, "転送保護状態を解除できません。破棄してください")
			return
		}
		reply(w, 200, map[string]any{"offset": n + int64(len(data))})
		return
	case "finish":
		if n != total {
			fail(w, 409, "転送未完了")
			return
		}
		if st == nil {
			f, e := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				fail(w, 500, "保存できません")
				return
			}
			f.Close()
		}
		f, e := os.Open(tmp)
		if e != nil {
			fail(w, 500, "検証できません")
			return
		}
		h := sha256.New()
		_, e = io.Copy(h, f)
		f.Close()
		if e != nil {
			fail(w, 500, "検証できません")
			return
		}
		if hex.EncodeToString(h.Sum(nil)) != digest {
			fail(w, 422, "SHA-256不一致。中断データを破棄して再転送してください")
			return
		}
		if skip && identicalDestination(root, rel, name, total, digest) {
			if e = os.Remove(tmp); e != nil {
				fail(w, 500, "中断データを整理できません")
				return
			}
			reply(w, 200, map[string]any{"name": name, "size": n, "sha256": digest, "skipped": true})
			return
		}
		dst, e := availableName(dir, name)
		if e == nil {
			e = publishFile(tmp, filepath.Join(dir, dst))
		}
		if e != nil {
			fail(w, 500, "確定できません")
			return
		}
		check := checkFile(filepath.Join(dir, dst), dst)
		recipe := recipeResult{State: "skipped"}
		if check.State != "warning" {
			recipe = a.runRecipe(root, dir, dst)
		}
		a.recordTransfer(transferRecord{Check: &check, Recipe: &recipe, Time: time.Now().UTC(), Name: dst, Share: q.Get("share"), Path: rel, Size: n, SHA256: digest})
		reply(w, 200, map[string]any{"name": dst, "size": n, "sha256": digest, "recipe": recipe, "check": check})
		return
	default:
		fail(w, 400, "不明な操作")
	}
}

type resumeChunkFile interface {
	WriteAt([]byte, int64) (int, error)
	Sync() error
	Truncate(int64) error
	Close() error
}

func writeResumeChunk(f resumeChunkFile, data []byte, offset int64) (err, rollback error) {
	written, err := f.WriteAt(data, offset)
	if err == nil && written != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = f.Sync()
	}
	if err != nil {
		if e := f.Truncate(offset); e != nil {
			rollback = e
		} else {
			rollback = f.Sync()
		}
		rollback = errors.Join(rollback, f.Close())
		return
	}
	if err = f.Close(); err != nil {
		rollback = err
	}
	return
}
func resumeDiskFull(err error) bool {
	if runtime.GOOS == "windows" {
		return errors.Is(err, syscall.Errno(112)) || errors.Is(err, syscall.Errno(39))
	}
	return errors.Is(err, syscall.ENOSPC)
}

// O_EXCL also prevents following an existing symlink. The marker is empty;
// its presence is the state. On Unix sync the parent directory before writing.
func createResumeGuard(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	if err = errors.Join(f.Sync(), f.Close()); err != nil {
		return err
	}
	return syncResumeDir(filepath.Dir(path))
}
func clearResumeGuard(path string) error {
	// Only remove our regular marker, never directories or symlinks.
	st, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || st.Size() != 0 {
		return errors.New("invalid transfer guard")
	}
	if err = os.Remove(path); err != nil {
		return err
	}
	return syncResumeDir(filepath.Dir(path))
}
func syncResumeDir(dir string) error {
	// Windows does not support os.File.Sync on directory handles. The marker
	// survives process restart; power-loss durability is not claimed on Windows.
	if runtime.GOOS == "windows" {
		return nil
	}
	f, err := os.Open(dir)
	if err != nil {
		return err
	}
	return errors.Join(f.Sync(), f.Close())
}
