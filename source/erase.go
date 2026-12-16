package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
	"net/http"
	"os"
	"time"
)

// Overwrite the logical byte range once, flush, and verify by reading it back.
// This cannot verify physical media, snapshots, caches, or other copies.
func overwriteVerified(f *os.File, n int64) error {
	if n < 0 {
		return errors.New("invalid size")
	}
	buf := make([]byte, 1024*1024)
	h := sha256.New()
	for left := n; left > 0; {
		k := int64(len(buf))
		if left < k {
			k = left
		}
		b := buf[:k]
		if _, e := rand.Read(b); e != nil {
			return e
		}
		if _, e := io.CopyN(io.MultiWriter(f, h), bytes.NewReader(b), k); e != nil {
			return e
		}
		left -= k
	}
	if e := f.Sync(); e != nil {
		return e
	}
	if _, e := f.Seek(0, io.SeekStart); e != nil {
		return e
	}
	check := sha256.New()
	if _, e := io.CopyN(check, f, n); e != nil {
		return e
	}
	st, e := f.Stat()
	if e != nil {
		return e
	}
	if st.Size() != n || !bytes.Equal(h.Sum(nil), check.Sum(nil)) {
		return errors.New("verification failed")
	}
	return nil
}

type eraseRequest struct {
	Path     string    `json:"path"`
	Share    string    `json:"share"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
	Confirm  string    `json:"confirm"`
	Identity string    `json:"identity"`
}

func (a *app) eraseAPI(w http.ResponseWriter, r *http.Request) {
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "安全消去はWindows本体のみ")
		return
	}
	if r.Method != "POST" {
		fail(w, 405, "POSTのみ")
		return
	}
	var in eraseRequest
	if decode(w, r, &in) != nil || in.Path == "" {
		fail(w, 400, "入力不正")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	root := a.rootPath()
	if in.Share != "" {
		s, ok := a.shares[in.Share]
		if !ok || s.ReadOnly {
			fail(w, 403, "書き込み可能な共有先のみ")
			return
		}
		root = s.Root
	}
	p, e := resolve(root, in.Path)
	if e != nil {
		fail(w, 404, "対象ファイルがありません")
		return
	}
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() {
		fail(w, 400, "通常ファイルのみ")
		return
	}
	if in.Confirm == "" {
		id, e := eraseIdentity(p)
		if e != nil {
			fail(w, 409, e.Error())
			return
		}
		reply(w, 200, map[string]any{"identity": id, "size": st.Size(), "modified": st.ModTime()})
		return
	}
	if in.Confirm != "ERASE" || in.Identity == "" || in.Size != st.Size() || !in.Modified.Equal(st.ModTime()) {
		fail(w, 409, "確認情報不一致。再確認してください")
		return
	}
	if e = erasePlatform(p, in.Identity, in.Size, in.Modified); e != nil {
		fail(w, 409, e.Error())
		return
	}
	reply(w, 200, map[string]any{"ok": true, "verifiedLogicalOverwrite": true, "physicalErasureGuaranteed": false})
}
