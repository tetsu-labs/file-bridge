package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type searchHit struct {
	entry
	Path string `json:"path"`
}
type searchResult struct {
	Hits    []searchHit `json:"hits"`
	Scanned int         `json:"scanned"`
	Skipped int         `json:"skipped"`
	Limited bool        `json:"limited"`
	Cached  bool        `json:"cached"`
}

// One bounded, short-lived metadata snapshot per server. Never persisted.
type searchSnapshot struct {
	root, start, share string
	created            time.Time
	entries            []searchHit
	scanned, skipped   int
}

const searchTTL = 10 * time.Second
const searchPathBudget = 16 << 20

var searchSlots = make(chan struct{}, 2)

func (a *app) searchAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		fail(w, 405, "操作不可")
		return
	}
	select {
	case searchSlots <- struct{}{}:
		defer func() { <-searchSlots }()
	default:
		fail(w, 429, "検索が混雑しています")
		return
	}
	q := r.URL.Query()
	name := strings.ToLower(strings.TrimSpace(q.Get("name")))
	ext := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(q.Get("ext")), "."))
	kind := q.Get("kind")
	if len(name) > 240 || len(ext) > 32 || (kind != "" && kind != "file" && kind != "dir") {
		fail(w, 400, "検索条件が無効")
		return
	}
	parseSize := func(key string) (int64, bool) {
		if q.Get(key) == "" {
			return 0, true
		}
		v, e := strconv.ParseInt(q.Get(key), 10, 64)
		return v, e == nil && v >= 0
	}
	min, ok := parseSize("min")
	max, ok2 := parseSize("max")
	if !ok || !ok2 || (q.Get("max") != "" && max < min) {
		fail(w, 400, "容量条件が無効")
		return
	}
	parseDate := func(key string) (time.Time, error) {
		if q.Get(key) == "" {
			return time.Time{}, nil
		}
		return time.Parse(time.RFC3339, q.Get(key))
	}
	after, e := parseDate("after")
	before, e2 := parseDate("before")
	if e != nil || e2 != nil || (!after.IsZero() && !before.IsZero() && !after.Before(before)) {
		fail(w, 400, "日時条件が無効")
		return
	}
	a.fsMu.Lock()
	root := a.rootPath()
	if s := q.Get("share"); s != "" {
		v, exists := a.shares[s]
		if !exists {
			a.fsMu.Unlock()
			fail(w, 404, "共有先なし")
			return
		}
		root = v.Root
	}
	start, err := resolve(root, q.Get("path"))
	a.fsMu.Unlock()
	if err != nil {
		fail(w, 404, "検索先なし")
		return
	}
	st, err := os.Stat(start)
	if err != nil || !st.IsDir() {
		fail(w, 400, "フォルダーのみ検索可能")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	out := searchResult{Hits: []searchHit{}}
	hasMin, hasMax := q.Get("min") != "", q.Get("max") != ""
	matches := func(h searchHit) bool {
		return strings.Contains(strings.ToLower(h.Name), name) && (kind == "" || (kind == "dir") == h.Dir) && (ext == "" || (!h.Dir && strings.EqualFold(filepath.Ext(h.Name), "."+ext))) && (after.IsZero() || !h.Modified.Before(after)) && (before.IsZero() || h.Modified.Before(before)) && ((!hasMin && !hasMax) || (!h.Dir && h.Size >= min && (!hasMax || h.Size <= max)))
	}
	add := func(h searchHit) {
		if matches(h) {
			if len(out.Hits) < 1000 {
				out.Hits = append(out.Hits, h)
			} else {
				out.Limited = true
			}
		}
	}
	a.searchMu.Lock()
	snap := a.searchCache
	if snap != nil && (time.Since(snap.created) >= searchTTL || q.Get("fresh") == "1") {
		a.searchCache = nil
		snap = nil
	}
	a.searchMu.Unlock()
	if q.Get("fresh") != "1" && snap != nil && snap.root == root && snap.start == start && snap.share == q.Get("share") {
		out.Cached = true
		out.Scanned = snap.scanned
		out.Skipped = snap.skipped
		for _, h := range snap.entries {
			if ctx.Err() != nil {
				out.Limited = true
				break
			}
			if !matches(h) {
				continue
			}
			// A cached path is never authority: resolve again, and use current metadata.
			p, e := resolve(root, h.Path)
			if e != nil {
				out.Skipped++
				continue
			}
			st, e := os.Lstat(p)
			if e != nil || (!st.IsDir() && !st.Mode().IsRegular()) {
				out.Skipped++
				continue
			}
			add(searchHit{entry{h.Name, st.IsDir(), st.Size(), st.ModTime()}, h.Path})
			if out.Limited {
				break
			}
		}
	} else {
		snap = &searchSnapshot{root: root, start: start, share: q.Get("share"), created: time.Now()}
		complete := true
		budget := 0
		var walk func(string, int)
		walk = func(dir string, depth int) {
			if depth > 32 || ctx.Err() != nil {
				complete = false
				return
			}
			rel, e := filepath.Rel(root, dir)
			if e != nil {
				out.Skipped++
				complete = false
				return
			}
			if rel == "." {
				rel = ""
			}
			safe, e := resolve(root, filepath.ToSlash(rel))
			if e != nil {
				out.Skipped++
				complete = false
				return
			}
			f, e := os.Open(safe)
			if e != nil {
				out.Skipped++
				complete = false
				return
			}
			defer f.Close()
			for {
				ds, readErr := f.ReadDir(128)
				for _, d := range ds {
					if ctx.Err() != nil || out.Scanned >= 100000 {
						complete = false
						return
					}
					out.Scanned++
					if !validName(d.Name()) || d.Type()&os.ModeSymlink != 0 {
						continue
					}
					p := filepath.Join(dir, d.Name())
					relative, e := filepath.Rel(root, p)
					if e != nil {
						out.Skipped++
						continue
					}
					relative = filepath.ToSlash(relative)
					if _, e = resolve(root, relative); e != nil {
						out.Skipped++
						continue
					}
					st, e := d.Info()
					if e != nil {
						out.Skipped++
						continue
					}
					if !st.IsDir() && !st.Mode().IsRegular() {
						continue
					}
					h := searchHit{entry{d.Name(), st.IsDir(), st.Size(), st.ModTime()}, relative}
					add(h)
					budget += len(relative) + len(d.Name())
					if budget <= searchPathBudget {
						snap.entries = append(snap.entries, h)
					}
					if st.IsDir() {
						walk(p, depth+1)
					}
				}
				if readErr != nil || len(ds) == 0 {
					if readErr != nil && readErr != io.EOF {
						out.Skipped++
						complete = false
					}
					return
				}
			}
		}
		walk(start, 0)
		if !complete {
			out.Limited = true
		}
		if complete && out.Skipped == 0 && budget <= searchPathBudget && ctx.Err() == nil {
			snap.scanned = out.Scanned
			snap.skipped = out.Skipped
			snap.created = time.Now()
			a.searchMu.Lock()
			a.searchCache = snap
			a.searchMu.Unlock()
		}
	}
	if r.Context().Err() != nil {
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	current := a.rootPath()
	if key := q.Get("share"); key != "" {
		v, exists := a.shares[key]
		if !exists {
			fail(w, 403, "共有設定が変更されました")
			return
		}
		current = v.Root
	}
	if current != root {
		fail(w, 403, "接続または共有設定が変更されました")
		return
	}
	reply(w, 200, out)
}
