package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type storageDrive struct {
	Root  string `json:"root"`
	Label string `json:"label,omitempty"`
	Kind  string `json:"kind"`
	Free  uint64 `json:"free"`
	Total uint64 `json:"total"`
	Known bool   `json:"known"`
}

// Physical drive discovery is local-only. Remote clients use explicitly registered shares.
func (a *app) storageAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fail(w, 405, "GET only")
		return
	}
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "PC本体のみ")
		return
	}
	a.storageBrowse(w, r, storageDrives())
}

func (a *app) storageBrowse(w http.ResponseWriter, r *http.Request, drives []storageDrive) {
	q := r.URL.Query()
	if q.Get("op") == "" {
		shortcuts := []map[string]string{}
		if home, err := os.UserHomeDir(); err == nil {
			for _, name := range []string{"Desktop", "Downloads", "Documents", "Pictures"} {
				folder := filepath.Join(home, name)
				for _, d := range drives {
					if d.Kind != "fixed" && d.Kind != "removable" && d.Kind != "ram" {
						continue
					}
					if !within(d.Root, folder) {
						continue
					}
					rel, e := filepath.Rel(d.Root, folder)
					if e != nil {
						continue
					}
					rel = filepath.ToSlash(rel)
					p, e := resolve(d.Root, rel)
					if e != nil || (a.cfg != "" && within(filepath.Dir(a.cfg), p)) {
						continue
					}
					if st, e := os.Stat(p); e == nil && st.IsDir() {
						shortcuts = append(shortcuts, map[string]string{"name": name, "drive": d.Root, "path": rel})
					}
				}
			}
		}
		reply(w, 200, map[string]any{"drives": drives, "shortcuts": shortcuts})
		return
	}
	if q.Get("op") != "browse" {
		fail(w, 400, "Invalid operation")
		return
	}
	for _, d := range drives {
		if !strings.EqualFold(d.Root, q.Get("drive")) {
			continue
		}
		if d.Kind != "fixed" && d.Kind != "removable" && d.Kind != "ram" {
			fail(w, 403, "Unsupported drive type")
			return
		}
		p, e := resolve(d.Root, q.Get("path"))
		if e != nil {
			fail(w, 404, "Folder unavailable")
			return
		}
		// Never expose application config directory, even to the local browsing UI.
		if a.cfg != "" && within(filepath.Dir(a.cfg), p) {
			fail(w, 403, "Protected folder")
			return
		}
		ds, e := os.ReadDir(p)
		if e != nil {
			fail(w, 403, "Folder unavailable")
			return
		}
		names := []string{}
		for _, v := range ds {
			if !v.IsDir() || !validName(v.Name()) {
				continue
			}
			rel := strings.TrimPrefix(q.Get("path")+"/"+v.Name(), "/")
			child, e := resolve(d.Root, rel)
			if e != nil || (a.cfg != "" && within(filepath.Dir(a.cfg), child)) {
				continue
			}
			names = append(names, v.Name())
		}
		reply(w, 200, map[string]any{"path": p, "folders": names})
		return
	}
	fail(w, 404, "Drive unavailable")
}
