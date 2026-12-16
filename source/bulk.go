package main

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (a *app) clip(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		a.mu.RLock()
		defer a.mu.RUnlock()
		reply(w, 200, map[string]any{"text": a.clipboard, "updated": a.clipboardAt})
		return
	}
	if r.Method != "POST" {
		fail(w, 405, "操作不可")
		return
	}
	var in struct {
		Text string `json:"text"`
	}
	if decode(w, r, &in) != nil || len(in.Text) > 16000 {
		fail(w, 400, "最大16KBです")
		return
	}
	a.mu.Lock()
	a.clipboard = in.Text
	a.clipboardAt = time.Now()
	a.mu.Unlock()
	reply(w, 200, map[string]bool{"ok": true})
}

type batchInput struct {
	Paths  []string `json:"paths"`
	Op     string   `json:"op"`
	Dest   string   `json:"dest"`
	Prefix string   `json:"prefix"`
}

func (a *app) batch(w http.ResponseWriter, r *http.Request) {
	var in batchInput
	if decode(w, r, &in) != nil || len(in.Paths) == 0 || len(in.Paths) > 500 {
		fail(w, 400, "1〜500件を選択してください")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	root := a.rootPath()
	var dest string
	var err error
	if in.Op == "copy" || in.Op == "move" {
		dest, err = resolve(root, in.Dest)
		if err != nil {
			fail(w, 400, "移動先がありません")
			return
		}
		st, e := os.Stat(dest)
		if e != nil || !st.IsDir() {
			fail(w, 400, "フォルダーを指定してください")
			return
		}
	}
	if in.Op != "delete" && in.Op != "copy" && in.Op != "move" && in.Op != "rename" {
		fail(w, 400, "操作不可")
		return
	}
	if in.Op == "rename" && !validName(in.Prefix) {
		fail(w, 400, "無効な接頭辞")
		return
	}
	results := []map[string]any{}
	seen := map[string]bool{}
	for _, rel := range in.Paths {
		if seen[rel] {
			continue
		}
		seen[rel] = true
		err = nil
		p, e := resolve(root, rel)
		if rel == "" || e != nil {
			err = fmt.Errorf("対象がありません")
		} else {
			st, e := os.Stat(p)
			if e != nil {
				err = e
			} else if !st.Mode().IsRegular() {
				err = fmt.Errorf("一括操作は通常ファイルのみ")
			} else {
				switch in.Op {
				case "delete":
					err = trashPut(root, p)
				case "rename":
					n := in.Prefix + filepath.Base(p)
					if !validName(n) {
						err = fmt.Errorf("無効な名前")
					} else {
						dst := filepath.Join(filepath.Dir(p), n)
						if _, e := os.Lstat(dst); !os.IsNotExist(e) {
							err = fmt.Errorf("同名ファイルあり")
						} else {
							err = journalRename(root, "rename-or-move", p, dst, renameNoReplace, nil)
						}
					}
				case "copy", "move":
					n, e := availableName(dest, filepath.Base(p))
					if e != nil {
						err = e
					} else if in.Op == "move" {
						err = protectedMove(r.Context(), root, p, filepath.Join(dest, n))
					} else {
						err = protectedCopy(r.Context(), p, filepath.Join(dest, n))
					}
				}
			}
		}
		res := map[string]any{"path": rel, "ok": err == nil}
		if err != nil {
			res["error"] = err.Error()
		}
		results = append(results, res)
	}
	reply(w, 200, results)
}
func copyFile(src, dst string) error { return protectedCopy(context.Background(), src, dst) }
func (a *app) zipFiles(w http.ResponseWriter, r *http.Request) {
	var in batchInput
	if decode(w, r, &in) != nil || len(in.Paths) == 0 || len(in.Paths) > 500 {
		fail(w, 400, "1〜500件を選択してください")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	root := a.rootPath()
	dir, e := resolve(root, in.Dest)
	if e != nil {
		fail(w, 400, "保存先がありません")
		return
	}
	name, e := availableName(dir, "selection.zip")
	if e != nil {
		fail(w, 409, "名前を確保できません")
		return
	}
	f, e := os.CreateTemp(dir, ".ifb-upload-*")
	if e != nil {
		fail(w, 500, "保存不可")
		return
	}
	defer os.Remove(f.Name())
	z := zip.NewWriter(f)
	seen := map[string]bool{}
	for _, rel := range in.Paths {
		p, x := resolve(root, rel)
		if x != nil || rel == "" {
			e = fmt.Errorf("無効な対象")
			break
		}
		st, x := os.Stat(p)
		if x != nil || !st.Mode().IsRegular() {
			e = fmt.Errorf("通常ファイルのみ")
			break
		}
		key := strings.ToLower(filepath.Base(p))
		if seen[key] {
			e = fmt.Errorf("ZIP内で同名ファイルが重複")
			break
		}
		seen[key] = true
		var out io.Writer
		out, e = z.Create(filepath.Base(p))
		if e != nil {
			break
		}
		var src *os.File
		src, e = os.Open(p)
		if e != nil {
			break
		}
		_, e = io.Copy(out, src)
		src.Close()
		if e != nil {
			break
		}
	}
	ze := z.Close()
	ce := f.Close()
	if e == nil {
		e = ze
	}
	if e == nil {
		e = ce
	}
	if e == nil {
		e = publishFile(f.Name(), filepath.Join(dir, name))
	}
	if e != nil {
		fail(w, 409, "ZIP作成失敗")
		return
	}
	reply(w, 200, map[string]string{"name": name})
}
