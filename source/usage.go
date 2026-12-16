package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type usageItem struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
	Dir   bool   `json:"dir"`
}
type usageResult struct {
	Bytes     int64            `json:"bytes"`
	Files     int              `json:"files"`
	Scanned   int              `json:"scanned"`
	Skipped   int              `json:"skipped"`
	Limited   bool             `json:"limited"`
	Children  []usageItem      `json:"children"`
	Largest   []usageItem      `json:"largest"`
	Types     map[string]int64 `json:"types"`
	Free      uint64           `json:"free"`
	FreeKnown bool             `json:"freeKnown"`
}

var usageSlots = make(chan struct{}, 1)

func (a *app) usageAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		fail(w, 405, "操作不可")
		return
	}
	select {
	case usageSlots <- struct{}{}:
		defer func() { <-usageSlots }()
	default:
		fail(w, 429, "分析中です")
		return
	}
	q := r.URL.Query()
	key := q.Get("share")
	base := q.Get("path")
	getRoot := func() string {
		if key == "" {
			return a.rootPath()
		}
		return a.shares[key].Root
	}
	a.fsMu.Lock()
	root := getRoot()
	var start string
	var err error
	if root != "" {
		start, err = resolve(root, base)
	}
	a.fsMu.Unlock()
	if root == "" || err != nil {
		fail(w, 404, "分析先なし")
		return
	}
	st, e := os.Stat(start)
	if e != nil || !st.IsDir() {
		fail(w, 400, "フォルダーのみ分析可能")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	out := usageResult{Children: []usageItem{}, Largest: []usageItem{}, Types: map[string]int64{}}
	out.Free, out.FreeKnown = availableBytes(start)
	groups := map[string]usageItem{}
	var walk func(string, int, string)
	walk = func(rel string, depth int, group string) {
		if depth > 32 || ctx.Err() != nil || out.Scanned >= 100000 {
			out.Limited = true
			return
		}
		safe, e := resolve(root, rel)
		if e != nil {
			out.Skipped++
			return
		}
		f, e := os.Open(safe)
		if e != nil {
			out.Skipped++
			return
		}
		defer f.Close()
		for {
			ds, re := f.ReadDir(128)
			for _, d := range ds {
				if ctx.Err() != nil || out.Scanned >= 100000 {
					out.Limited = true
					return
				}
				out.Scanned++
				if !validName(d.Name()) || d.Type()&os.ModeSymlink != 0 {
					out.Skipped++
					continue
				}
				p := d.Name()
				if rel != "" {
					p = rel + "/" + p
				}
				safe, e := resolve(root, p)
				if e != nil {
					out.Skipped++
					continue
				}
				info, e := os.Lstat(safe)
				if e != nil {
					out.Skipped++
					continue
				}
				if !info.IsDir() && !info.Mode().IsRegular() {
					out.Skipped++
					continue
				}
				g := group
				if depth == 0 {
					g = p
					groups[g] = usageItem{Path: p, Dir: info.IsDir()}
				}
				if info.IsDir() {
					walk(p, depth+1, g)
					continue
				}
				n := info.Size()
				out.Bytes += n
				out.Files++
				v := groups[g]
				v.Bytes += n
				groups[g] = v
				ext := strings.ToLower(filepath.Ext(p))
				switch ext {
				case ".jpg", ".jpeg", ".png", ".gif", ".heic", ".heif", ".webp", ".bmp":
					ext = "画像"
				case ".mp4", ".mov", ".mkv", ".avi", ".webm":
					ext = "動画"
				case ".mp3", ".wav", ".flac", ".m4a":
					ext = "音楽"
				case ".zip", ".rar", ".7z", ".gz":
					ext = "圧縮"
				case ".pdf", ".docx", ".xlsx", ".txt", ".pptx", ".csv":
					ext = "書類"
				default:
					ext = "その他"
				}
				out.Types[ext] += n
				out.Largest = append(out.Largest, usageItem{p, n, false})
				sort.Slice(out.Largest, func(i, j int) bool { return out.Largest[i].Bytes > out.Largest[j].Bytes })
				if len(out.Largest) > 50 {
					out.Largest = out.Largest[:50]
				}
			}
			if re != nil {
				if re.Error() != "EOF" {
					out.Skipped++
				}
				return
			}
			if len(ds) == 0 {
				return
			}
		}
	}
	walk(base, 0, "")
	for _, v := range groups {
		out.Children = append(out.Children, v)
	}
	sort.Slice(out.Children, func(i, j int) bool { return out.Children[i].Bytes > out.Children[j].Bytes })
	if len(out.Children) > 100 {
		out.Children = out.Children[:100]
	}
	if r.Context().Err() != nil {
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if getRoot() != root {
		fail(w, 403, "共有設定が変更されました")
		return
	}
	reply(w, 200, out)
}
