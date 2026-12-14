package main

import (
	"net/http"
	"time"
)

// Explicit allowlist for read-only devices. Unknown operations fail closed.
func (a *app) deviceAllowed(w http.ResponseWriter, r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		fail(w, 401, "認証が必要です")
		return false
	}
	a.mu.RLock()
	d, detailOK := a.sessionDetails[c.Value]
	expiry, exists := a.sessions[c.Value]
	a.mu.RUnlock()
	if !exists || !time.Now().Before(expiry) || (a.requireApproval && !detailOK) {
		fail(w, 401, "接続が終了しました")
		return false
	}
	if d.Role == "local" {
		if ipOf(r).IsLoopback() {
			return true
		}
		fail(w, 403, "PC専用接続です")
		return false
	}
	if d.Role == "" {
		if !a.requireApproval {
			return true
		}
		fail(w, 403, "端末の権限情報がありません")
		return false
	}
	// A LAN-issued cookie must never become a local-admin credential.
	if ipOf(r).IsLoopback() {
		fail(w, 403, "リモート端末の接続はPC管理に使用できません")
		return false
	}
	if r.URL.Path == "/api/logout" && r.Method == "POST" {
		return true
	}
	if d.Role == "pending" {
		fail(w, 403, "端末の承認待ちです / Waiting for PC approval. 承認後に画面を再読み込みしてください")
		return false
	}
	if d.Role == "write" {
		return true
	}
	if d.Role == "read" && (r.Method == "GET" || r.Method == "HEAD") {
		switch r.URL.Path {
		case "/api/info", "/api/list", "/api/download", "/api/thumbnail", "/api/preview", "/api/viewer", "/api/archive", "/api/search", "/api/usage", "/api/process-info":
			return true
		case "/api/shares":
			switch r.URL.Query().Get("op") {
			case "", "list", "download":
				return true
			}
		}
	}
	fail(w, 403, "読み取り専用端末です / Read-only device")
	return false
}
