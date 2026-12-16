package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const trashDir = ".ifb-trash"

type trashItem struct {
	ID        string    `json:"id"`
	Path      string    `json:"path"`
	Deleted   time.Time `json:"deleted"`
	Integrity string    `json:"integrity,omitempty"`
	Version   int       `json:"version,omitempty"`
}

func trashBase(root string, create bool) (string, error) {
	return trashBaseNamed(root, create, trashDir)
}
func trashBaseNamed(root string, create bool, name string) (string, error) {
	if _, e := resolve(root, ""); e != nil {
		return "", e
	}
	p := filepath.Join(root, name)
	if create {
		if e := os.Mkdir(p, 0700); e != nil && !os.IsExist(e) {
			return "", e
		}
	}
	st, e := os.Lstat(p)
	if e != nil {
		return "", e
	}
	real, e := filepath.EvalSymlinks(p)
	if e != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 || filepath.Clean(real) != filepath.Clean(p) {
		return "", errors.New("unsafe trash")
	}
	return p, nil
}

// Flush the recovery metadata and its directory entries before relocating data.
// Windows directory flushing is not supported by syncResumeDir; this does not
// claim power-loss durability there.
func syncTrashBeforeMove(root, base, dir string) error {
	return errors.Join(syncResumeDir(dir), syncResumeDir(base), syncResumeDir(root))
}

func syncTrashAfterMove(src, dst string) error {
	return errors.Join(syncResumeDir(filepath.Dir(src)), syncResumeDir(filepath.Dir(dst)))
}

func trashPut(root, p string) error {
	st, e := os.Lstat(p)
	if e != nil {
		return e
	}
	digest, e := trashDigest(context.Background(), p)
	if e != nil {
		return e
	}
	rel, e := filepath.Rel(root, p)
	if e != nil || !validTrashPath(filepath.ToSlash(rel)) || !within(root, p) {
		return errors.New("invalid path")
	}
	base, e := trashBase(root, true)
	if e != nil {
		return e
	}
	var b [16]byte
	if _, e = rand.Read(b[:]); e != nil {
		return e
	}
	id := hex.EncodeToString(b[:])
	dir := filepath.Join(base, id)
	if e = os.Mkdir(dir, 0700); e != nil {
		return e
	}
	m := trashItem{ID: id, Path: filepath.ToSlash(rel), Deleted: time.Now(), Integrity: digest, Version: 1}
	data, _ := json.Marshal(m)
	f, e := os.OpenFile(filepath.Join(dir, "meta.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e == nil {
		var n int
		n, e = f.Write(data)
		if e == nil && n != len(data) {
			e = io.ErrShortWrite
		}
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e == nil {
			e = ce
		}
	}
	if e == nil {
		e = syncTrashBeforeMove(root, base, dir)
	}
	if e == nil && !unchanged(p, st) {
		e = errors.New("source changed")
	}
	if e == nil {
		dst := filepath.Join(dir, "data")
		e = journalRename(root, "trash-put", p, dst, renameNoReplace, nil)
	}
	if e != nil {
		// Retain recovery metadata if the destination exists or its state is uncertain.
		if _, err := os.Lstat(filepath.Join(dir, "data")); os.IsNotExist(err) && unchanged(p, st) {
			os.Remove(filepath.Join(dir, "meta.json"))
			os.Remove(dir)
		}
	}
	return e
}
func trashRead(base, id string) (trashItem, error) {
	var m trashItem
	b, e := hex.DecodeString(id)
	if e != nil || len(b) != 16 || hex.EncodeToString(b) != id {
		return m, errors.New("invalid id")
	}
	dir := filepath.Join(base, id)
	for _, p := range []string{dir, filepath.Join(dir, "meta.json"), filepath.Join(dir, "data")} {
		st, e := os.Lstat(p)
		if e != nil {
			return m, e
		}
		real, e := filepath.EvalSymlinks(p)
		if e != nil || st.Mode()&os.ModeSymlink != 0 || filepath.Clean(real) != filepath.Clean(p) {
			return m, errors.New("unsafe item")
		}
	}
	metaPath := filepath.Join(dir, "meta.json")
	st, e := os.Lstat(metaPath)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 64<<10 {
		return m, errors.New("invalid metadata file")
	}
	f, e := openRegularDownload(metaPath)
	if e != nil {
		return m, e
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, (64<<10)+1))
	if e != nil || len(data) > 64<<10 || !unchanged(metaPath, st) {
		return m, errors.New("metadata unreadable or changed")
	}
	var fields map[string]json.RawMessage
	if e = json.Unmarshal(data, &fields); e != nil || fields == nil {
		return m, errors.New("invalid metadata")
	}
	e = json.Unmarshal(data, &m)
	if e != nil || m.ID != id || !validTrashPath(m.Path) {
		return m, errors.New("invalid metadata")
	}
	// Versioned items cannot silently lose their integrity check. Old
	// unversioned metadata without a digest remains readable for compatibility.
	_, hasVersion := fields["version"]
	_, hasIntegrity := fields["integrity"]
	if (hasVersion && m.Version != 1) || ((hasVersion || hasIntegrity) && m.Integrity == "") {
		return m, errors.New("invalid integrity metadata")
	}
	return m, nil
}

func validTrashPath(path string) bool {
	for _, part := range strings.Split(path, "/") {
		if !validName(part) {
			return false
		}
	}
	return true
}

// A trash item may have been modified outside File Bridge since deletion.
func validateTrashData(ctx context.Context, src string) (os.FileInfo, error) {
	st, e := os.Lstat(src)
	if e != nil {
		return nil, e
	}
	if st.IsDir() {
		if e = walkDirectory(ctx, src, func(string, os.FileInfo) error { return nil }); e != nil {
			return nil, e
		}
	} else if !st.Mode().IsRegular() {
		return nil, errors.New("unsupported trash data")
	}
	if e = ctx.Err(); e != nil {
		return nil, e
	}
	if !unchanged(src, st) {
		return nil, errors.New("trash data changed")
	}
	return st, nil
}

// Never discard recovery metadata before the relocated name is synchronized.
func finishTrashRestore(src, dst, dir string) error {
	if e := syncTrashAfterMove(src, dst); e != nil {
		return e
	}
	if e := os.Remove(filepath.Join(dir, "meta.json")); e != nil {
		return e
	}
	if e := os.Remove(dir); e != nil {
		return e
	}
	return syncResumeDir(filepath.Dir(dir))
}

func (a *app) trashAPI(w http.ResponseWriter, r *http.Request) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	root := a.rootPath()
	if name := r.URL.Query().Get("share"); name != "" {
		s, ok := a.shares[name]
		if !ok {
			fail(w, 404, "共有先なし")
			return
		}
		if s.ReadOnly {
			fail(w, 403, "読み取り専用")
			return
		}
		root = s.Root
	}
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	base, e := trashBase(root, false)
	if r.Method == "GET" {
		out := []trashItem{}
		if os.IsNotExist(e) {
			reply(w, 200, out)
			return
		}
		if e != nil {
			fail(w, 409, "ごみ箱を開けません")
			return
		}
		ds, e := os.ReadDir(base)
		if e != nil {
			fail(w, 500, "読み込み失敗")
			return
		}
		for _, d := range ds {
			if m, e := trashRead(base, d.Name()); e == nil {
				out = append(out, m)
			}
		}
		reply(w, 200, out)
		return
	}
	if r.Method != "POST" {
		fail(w, 405, "操作不可")
		return
	}
	if e != nil {
		fail(w, 404, "ごみ箱なし")
		return
	}
	var in struct {
		ID string `json:"id"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "入力不正")
		return
	}
	m, e := trashRead(base, in.ID)
	if e != nil {
		fail(w, 404, "対象なし")
		return
	}
	parts := strings.Split(m.Path, "/")
	name := parts[len(parts)-1]
	parent, e := resolve(root, strings.Join(parts[:len(parts)-1], "/"))
	if e != nil || !validName(name) {
		fail(w, 409, "元フォルダーがありません")
		return
	}
	dst := filepath.Join(parent, name)
	if _, e = os.Lstat(dst); !os.IsNotExist(e) {
		fail(w, 409, "同名ファイルがあります。改名してから復元してください")
		return
	}
	dir := filepath.Join(base, in.ID)
	src := filepath.Join(dir, "data")
	if _, e = verifyTrashIntegrity(r.Context(), src, m); e != nil {
		fail(w, 409, "ごみ箱のデータが変更されたか、安全に復元できません")
		return
	}
	if e = journalRename(root, "trash-restore", src, dst, renameNoReplace, func() error { return finishTrashRestore(src, dst, dir) }); e != nil {
		fail(w, 409, "復元を確認できません。ごみ箱と復元先を確認してください")
		return
	}
	reply(w, 200, map[string]bool{"ok": true})
}
func (a *app) cleanupAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || !ipOf(r).IsLoopback() {
		fail(w, 403, "PC本体のみ")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	var in struct {
		Path string `json:"path"`
	}
	if decode(w, r, &in) != nil {
		fail(w, 400, "入力不正")
		return
	}
	dir, e := resolve(a.rootPath(), in.Path)
	if e != nil {
		fail(w, 404, "対象なし")
		return
	}
	ds, e := os.ReadDir(dir)
	if e != nil {
		fail(w, 400, "読込失敗")
		return
	}
	n := 0
	var bytes int64
	for _, d := range ds {
		const prefix = ".ifb-upload-resume-"
		if !strings.HasPrefix(d.Name(), prefix) {
			continue
		}
		id := strings.TrimPrefix(d.Name(), prefix)
		b, e := hex.DecodeString(id)
		if e != nil || len(b) != 32 || hex.EncodeToString(b) != id {
			continue
		}
		st, e := d.Info()
		if e == nil && st.Mode().IsRegular() && time.Since(st.ModTime()) > 7*24*time.Hour {
			if os.Remove(filepath.Join(dir, d.Name())) == nil {
				n++
				bytes += st.Size()
			}
		}
	}
	reply(w, 200, map[string]any{"count": n, "bytes": bytes})
}
