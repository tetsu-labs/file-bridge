package main

import (
	"archive/zip"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (a *app) archiveAPI(w http.ResponseWriter, r *http.Request) {
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	q := r.URL.Query()
	s := share{Root: a.rootPath()}
	if q.Get("share") != "" {
		var ok bool
		s, ok = a.shares[q.Get("share")]
		if !ok {
			fail(w, 404, "共有先なし")
			return
		}
	}
	p, e := resolve(s.Root, q.Get("path"))
	if e != nil || !strings.EqualFold(filepath.Ext(p), ".zip") {
		fail(w, 400, "ZIPのみ")
		return
	}
	st, e := os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() {
		fail(w, 400, "通常ファイルのみ")
		return
	}
	version := fmt.Sprintf("%d:%d", st.Size(), st.ModTime().UnixNano())
	z, e := zip.OpenReader(p)
	if e != nil {
		fail(w, 400, "ZIP読込失敗")
		return
	}
	defer z.Close()
	if len(z.File) > 10000 {
		fail(w, 400, "最大10000項目")
		return
	}
	entries := []map[string]any{}
	seen := map[string]bool{}
	files := map[string]*zip.File{}
	for _, f := range z.File {
		n := strings.TrimSuffix(f.Name, "/")
		if len(n) > 512 || (!f.Mode().IsRegular() && !f.FileInfo().IsDir()) {
			fail(w, 400, "危険なZIP項目")
			return
		}
		for _, part := range strings.Split(n, "/") {
			if !validName(part) {
				fail(w, 400, "危険なZIPパス")
				return
			}
		}
		key := strings.ToLower(n)
		if seen[key] {
			fail(w, 400, "重複ZIP項目")
			return
		}
		seen[key] = true
		files[f.Name] = f
		entries = append(entries, map[string]any{"name": f.Name, "size": f.UncompressedSize64, "dir": f.FileInfo().IsDir()})
	}
	if r.Method == "GET" {
		reply(w, 200, map[string]any{"entries": entries, "version": version})
		return
	}
	if r.Method != "POST" || s.ReadOnly || a.active > 0 {
		fail(w, 403, "書込不可")
		return
	}
	var in struct {
		Names   []string `json:"names"`
		Version string   `json:"version"`
	}
	if decode(w, r, &in) != nil || in.Version != version || len(in.Names) == 0 || len(in.Names) > 10000 {
		fail(w, 400, "選択またはZIP変更を確認")
		return
	}
	var total uint64
	selected := map[string]bool{}
	for _, n := range in.Names {
		f, ok := files[n]
		if !ok || selected[n] || f.UncompressedSize64 > (20<<30)-total {
			fail(w, 400, "選択または容量上限")
			return
		}
		selected[n] = true
		total += f.UncompressedSize64
	}
	dir := filepath.Dir(p)
	name, e := availableName(dir, strings.TrimSuffix(st.Name(), filepath.Ext(st.Name()))+"_selected")
	if e != nil {
		fail(w, 409, "保存先なし")
		return
	}
	tmp, e := os.MkdirTemp(dir, ".ifb-upload-")
	if e != nil {
		fail(w, 500, "保存不可")
		return
	}
	defer os.RemoveAll(tmp)
	for _, n := range in.Names {
		if r.Context().Err() != nil {
			return
		}
		f := files[n]
		dst := filepath.Join(tmp, filepath.FromSlash(n))
		if !within(tmp, dst) {
			fail(w, 400, "危険なパス")
			return
		}
		if f.FileInfo().IsDir() {
			e = os.MkdirAll(dst, 0700)
		} else {
			e = os.MkdirAll(filepath.Dir(dst), 0700)
			if e == nil {
				e = extractEntry(f, dst)
			}
		}
		if e != nil {
			fail(w, 400, "解凍失敗")
			return
		}
	}
	dst := filepath.Join(dir, name)
	if _, e = os.Lstat(dst); !os.IsNotExist(e) {
		fail(w, 409, "同名あり")
		return
	}
	if e = renameNoReplace(tmp, dst); e != nil {
		fail(w, 500, "保存失敗")
		return
	}
	reply(w, 200, map[string]string{"name": name})
}
