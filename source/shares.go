package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type share struct {
	Name     string `json:"name"`
	Root     string `json:"root,omitempty"`
	ReadOnly bool   `json:"readOnly"`
}

func (a *app) sharesAPI(w http.ResponseWriter, r *http.Request) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	local := ipOf(r).IsLoopback()
	q := r.URL.Query()
	op := q.Get("op")
	if r.Method == "GET" && op == "" {
		out := []share{}
		for _, s := range a.shares {
			if !local {
				s.Root = ""
			}
			out = append(out, s)
		}
		reply(w, 200, map[string]any{"shares": out, "local": local})
		return
	}
	if r.Method == "POST" && (op == "register" || op == "remove") {
		if !local {
			fail(w, 403, "PC本体のみ")
			return
		}
		var s share
		if decode(w, r, &s) != nil || !validName(s.Name) {
			fail(w, 400, "無効な設定")
			return
		}
		next := map[string]share{}
		for k, v := range a.shares {
			next[k] = v
		}
		if op == "remove" {
			delete(next, s.Name)
		} else {
			if !filepath.IsAbs(s.Root) {
				fail(w, 400, "絶対パスを指定")
				return
			}
			p, e := filepath.EvalSymlinks(s.Root)
			st, se := os.Stat(p)
			if e != nil || se != nil || !st.IsDir() || a.validateSharedRoot(p) != nil || within(a.rootPath(), p) || within(p, a.rootPath()) {
				fail(w, 400, "既存の独立したフォルダーを指定")
				return
			}
			for k, v := range next {
				if k != s.Name && (within(v.Root, p) || within(p, v.Root)) {
					fail(w, 400, "共有先が重複しています")
					return
				}
			}
			s.Root = p
			next[s.Name] = s
		}
		if a.cfg != "" {
			b, err := json.Marshal(next)
			if err != nil || len(b) > 4<<20 || writeShareConfig(a.cfg+".shares.json", b) != nil {
				fail(w, 500, "設定保存失敗")
				return
			}
		}
		a.shares = next
		reply(w, 200, map[string]bool{"ok": true})
		return
	}
	s, ok := a.shares[q.Get("share")]
	if q.Get("share") == "" && op != "" {
		s, ok = share{Root: a.rootPath()}, true
	}
	if !ok {
		fail(w, 404, "共有先なし")
		return
	}
	real, err := filepath.EvalSymlinks(s.Root)
	if err != nil || filepath.Clean(real) != filepath.Clean(s.Root) {
		fail(w, 403, "共有先が変更されました")
		return
	}
	p, e := resolve(s.Root, q.Get("path"))
	if e != nil {
		fail(w, 404, "対象なし")
		return
	}
	if r.Method == "GET" && op == "list" {
		ds, e := os.ReadDir(p)
		if e != nil {
			fail(w, 400, "読込失敗")
			return
		}
		out := []entry{}
		for _, d := range ds {
			if !validName(d.Name()) {
				continue
			}
			if _, e := resolve(s.Root, strings.TrimPrefix(q.Get("path")+"/"+d.Name(), "/")); e != nil {
				continue
			}
			st, e := d.Info()
			if e == nil && (st.IsDir() || st.Mode().IsRegular()) {
				out = append(out, entry{d.Name(), st.IsDir(), st.Size(), st.ModTime()})
			}
		}
		reply(w, 200, out)
		return
	}
	if (r.Method == "GET" || r.Method == "HEAD") && op == "download" {
		f, e := openRegularDownload(p)
		if e != nil {
			fail(w, 404, "読込失敗")
			return
		}
		defer f.Close()
		st, e := f.Stat()
		if e != nil || !st.Mode().IsRegular() {
			fail(w, 400, "通常ファイルのみ")
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+percent(st.Name()))
		serveVerifiedDownload(w, r, f, st)
		return
	}
	if r.Method != "POST" {
		fail(w, 405, "操作不可")
		return
	}
	if op == "delete" {
		if s.ReadOnly {
			fail(w, 403, "読み取り専用")
			return
		}
		if a.active > 0 || p == s.Root {
			fail(w, 409, "削除不可")
			return
		}
		if e := trashPut(s.Root, p); e != nil {
			fail(w, 409, "ごみ箱への移動失敗")
			return
		}
		reply(w, 200, map[string]bool{"ok": true})
		return
	}
	if op == "upload" {
		if s.ReadOnly {
			fail(w, 403, "読み取り専用")
			return
		}
		name := q.Get("name")
		if !validName(name) {
			fail(w, 400, "無効な名前")
			return
		}
		n, e := availableName(p, name)
		if e != nil {
			fail(w, 400, "保存不可")
			return
		}
		f, e := os.CreateTemp(p, ".ifb-upload-*")
		if e != nil {
			fail(w, 500, "保存不可")
			return
		}
		defer os.Remove(f.Name())
		size, e := io.Copy(f, http.MaxBytesReader(w, r.Body, maxUpload))
		if e == nil {
			e = f.Sync()
		}
		ce := f.Close()
		if e != nil || ce != nil || (r.ContentLength >= 0 && size != r.ContentLength) || publishFile(f.Name(), filepath.Join(p, n)) != nil {
			fail(w, 500, "転送失敗")
			return
		}
		reply(w, 200, map[string]any{"name": n, "size": size})
		return
	}
	if op == "mkdir" || op == "rename" {
		if s.ReadOnly || a.active > 0 {
			fail(w, 403, "書込不可または転送中")
			return
		}
		var in struct {
			Name string `json:"name"`
		}
		if decode(w, r, &in) != nil || !validName(in.Name) {
			fail(w, 400, "無効な名前")
			return
		}
		if op == "mkdir" {
			e = os.Mkdir(filepath.Join(p, in.Name), 0700)
		} else {
			if p == s.Root {
				fail(w, 400, "ルートは改名不可")
				return
			}
			dst := filepath.Join(filepath.Dir(p), in.Name)
			if _, err := os.Lstat(dst); !os.IsNotExist(err) {
				fail(w, 409, "同名ファイルあり")
				return
			}
			e = journalRename(s.Root, "rename-or-move", p, dst, renameNoReplace, nil)
		}
		if e != nil {
			fail(w, 409, "操作失敗")
			return
		}
		reply(w, 200, map[string]bool{"ok": true})
		return
	}
	if op == "copy" || op == "move" {
		if a.active > 0 {
			fail(w, 409, "転送中です")
			return
		}
		if op == "move" && s.ReadOnly {
			fail(w, 403, "読み取り専用")
			return
		}
		var in struct {
			Dest string `json:"dest"`
			Path string `json:"path"`
		}
		if decode(w, r, &in) != nil {
			fail(w, 400, "無効な入力")
			return
		}
		d, ok := a.shares[in.Dest]
		if in.Dest == "" {
			d, ok = share{Root: a.rootPath()}, true
		}
		if !ok || d.ReadOnly {
			fail(w, 403, "書込不可")
			return
		}
		real, err := filepath.EvalSymlinks(d.Root)
		if err != nil || filepath.Clean(real) != filepath.Clean(d.Root) {
			fail(w, 403, "共有先が変更されました")
			return
		}
		dir, e := resolve(d.Root, in.Path)
		st, se := os.Stat(p)
		if e == nil && se == nil && st.IsDir() {
			if p == s.Root || within(p, dir) {
				fail(w, 400, "自身・配下・ルートは操作不可")
				return
			}
			n, err := availableName(dir, filepath.Base(p))
			if err != nil {
				fail(w, 409, "名前確保失敗")
				return
			}
			dst := filepath.Join(dir, n)
			if op == "move" { // Cross-volume fallback retains original in trash.
				err = walkDirectory(r.Context(), p, func(string, os.FileInfo) error { return nil })
				if err == nil {
					if _, x := os.Lstat(dst); !os.IsNotExist(x) {
						err = fmt.Errorf("同名あり")
					} else {
						err = journalRename(s.Root, "rename-or-move", p, dst, renameNoReplace, nil)
						if crossDevice(err) {
							err = protectedDirectoryMove(r.Context(), s.Root, p, dst)
						}
					}
				}
			} else {
				err = copyDirectory(r.Context(), p, dst)
			}
			if err != nil {
				fail(w, 409, "フォルダー操作失敗（コピーの場合は復旧用の一時フォルダーが残る場合があります）: "+err.Error())
				return
			}
			reply(w, 200, map[string]string{"name": n})
			return
		}
		if e != nil || se != nil || !st.Mode().IsRegular() {
			fail(w, 400, "通常ファイルのみ")
			return
		}
		n, e := availableName(dir, filepath.Base(p))
		if e == nil {
			if op == "move" {
				e = protectedMove(r.Context(), s.Root, p, filepath.Join(dir, n))
			} else {
				e = protectedCopy(r.Context(), p, filepath.Join(dir, n))
			}
		}
		if e != nil {
			fail(w, 500, fmt.Sprint("コピー失敗: ", e))
			return
		}
		reply(w, 200, map[string]string{"name": n})
		return
	}
	fail(w, 400, "操作不可")
}

// Stage configuration in the same directory before replacing it. A failed
// write must not truncate the previous read-only policy or follow a symlink.
func writeShareConfig(path string, data []byte) error {
	if st, err := os.Lstat(path); err == nil {
		if !st.Mode().IsRegular() {
			return fmt.Errorf("unsafe share configuration")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".ifb-share-config-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	n, err := f.Write(data)
	if err == nil && n != len(data) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
