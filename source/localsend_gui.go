package main

import (
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Outbound transfers are restricted to the authenticated PC administrator.
var lsGUIBusy = make(chan struct{}, 1)

func (a *app) lsGUI(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(cookieName)
	if err != nil || !ipOf(r).IsLoopback() {
		fail(w, 403, "PC administrator only")
		return
	}
	a.mu.RLock()
	role := a.sessionDetails[c.Value].Role
	a.mu.RUnlock()
	if role != "local" || r.Method != http.MethodPost {
		fail(w, 403, "PC administrator only")
		return
	}
	select {
	case lsGUIBusy <- struct{}{}:
		defer func() { <-lsGUIBusy }()
	default:
		fail(w, 429, "LocalSend busy")
		return
	}
	var req struct {
		Op          string          `json:"op"`
		Target      string          `json:"target"`
		Fingerprint string          `json:"fingerprint"`
		PIN         string          `json:"pin"`
		Files       []localLocation `json:"files"`
	}
	if decode(w, r, &req) != nil {
		fail(w, 400, "Invalid request")
		return
	}
	switch req.Op {
	case "scan":
		peers, e := lsScan(5 * time.Second)
		if e != nil {
			fail(w, 503, "Discovery failed")
			return
		}
		reply(w, 200, map[string]any{"peers": peers})
	case "send":
		if len(req.Files) == 0 || len(req.Files) > 100 {
			fail(w, 400, "Select 1–100 files")
			return
		}
		a.fsMu.Lock()
		paths := make([]string, 0, len(req.Files))
		drives := storageDrives()
		for _, l := range req.Files {
			p, e := a.localResolve(l, drives, false)
			if e != nil {
				a.fsMu.Unlock()
				fail(w, 403, "File unavailable")
				return
			}
			st, e := os.Lstat(p)
			if e != nil || !st.Mode().IsRegular() || insideLocalTrash(p) || localSystemProtected(p) || (a.cfg != "" && within(filepath.Dir(a.cfg), p)) {
				a.fsMu.Unlock()
				fail(w, 403, "File unavailable")
				return
			}
			paths = append(paths, p)
		}
		a.fsMu.Unlock()
		if e := lsSendMode(req.Target, req.PIN, paths, false, req.Fingerprint); e != nil {
			fail(w, 502, "Transfer failed: "+e.Error())
			return
		}
		reply(w, 200, map[string]bool{"ok": true})
	default:
		fail(w, 400, "Invalid operation")
	}
}
