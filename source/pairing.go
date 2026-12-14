package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"net/http"
	"sort"
	"time"
)

const pairingLifetime = 10 * time.Minute

type sessionDetail struct {
	Role    string    `json:"role,omitempty"`
	IP      string    `json:"ip"`
	Agent   string    `json:"agent"`
	Created time.Time `json:"created"`
}
type sessionView struct {
	sessionDetail
	ID      string    `json:"id"`
	Expires time.Time `json:"expires"`
	Current bool      `json:"current"`
}

func newPairCode() (string, error) {
	n, e := rand.Int(rand.Reader, big.NewInt(100000000))
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("%08d", n.Int64()), nil
}
func sessionID(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
func (a *app) pruneSessions(now time.Time) { // caller holds mu
	for k, expiry := range a.sessions {
		if !now.Before(expiry) {
			delete(a.sessions, k)
			delete(a.sessionDetails, k)
		}
	}
}
func (a *app) pairingAPI(w http.ResponseWriter, r *http.Request) {
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "Windows側でのみ操作できます")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		fail(w, 405, "操作が不正です")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if r.Method == http.MethodPost {
		var in struct {
			Action string `json:"action"`
			ID     string `json:"id"`
		}
		if decode(w, r, &in) != nil {
			fail(w, 400, "入力が不正です")
			return
		}
		if in.Action != "rotate" {
			fail(w, 400, "操作が不正です")
			return
		}
		code, e := newPairCode()
		if e != nil {
			fail(w, 500, "コード生成失敗")
			return
		}
		for code == a.code || code == a.adminCode {
			code, e = newPairCode()
			if e != nil {
				fail(w, 500, "コード生成失敗")
				return
			}
		}
		a.auditLocked("pairing_rotated", ipOf(r).String(), "")
		a.code = code
		a.codeExpires = time.Now().Add(pairingLifetime)
	}
	reply(w, 200, map[string]any{"code": a.code, "expires": a.codeExpires, "active": time.Now().Before(a.codeExpires)})
}
func (a *app) sessionsAPI(w http.ResponseWriter, r *http.Request) {
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "Windows側でのみ操作できます")
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		fail(w, 405, "操作が不正です")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.pruneSessions(time.Now())
	c, _ := r.Cookie(cookieName)
	current := ""
	if c != nil {
		current = c.Value
	}
	if r.Method == http.MethodPost {
		var in struct {
			ID   string `json:"id"`
			Role string `json:"role,omitempty"`
		}
		if decode(w, r, &in) != nil || len(in.ID) != 64 || (in.Role != "" && in.Role != "read" && in.Role != "write" && in.Role != "pending") {
			fail(w, 400, "入力が不正です")
			return
		}
		if in.ID == sessionID(current) {
			fail(w, 400, "自分の接続はログアウトしてください")
			return
		}
		found := false
		for k := range a.sessions {
			if sessionID(k) == in.ID {
				if in.Role == "" {
					delete(a.sessions, k)
					delete(a.sessionDetails, k)
				} else {
					d := a.sessionDetails[k]
					if d.Role == "" || d.Role == "local" {
						fail(w, 400, "ローカル接続の権限変更は不可")
						return
					}
					d.Role = in.Role
					a.sessionDetails[k] = d
				}
				a.auditLocked("session_changed", ipOf(r).String(), in.Role)
				found = true
				break
			}
		}
		if !found {
			fail(w, 404, "接続が見つかりません")
			return
		}
	}
	out := []sessionView{}
	for k, expiry := range a.sessions {
		out = append(out, sessionView{a.sessionDetails[k], sessionID(k), expiry, k == current})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Created.Before(out[j].Created) })
	reply(w, 200, out)
}
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fail(w, 405, "操作が不正です")
		return
	}
	c, e := r.Cookie(cookieName)
	if e == nil {
		a.mu.Lock()
		a.auditLocked("logout", ipOf(r).String(), "")
		delete(a.sessions, c.Value)
		delete(a.sessionDetails, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: r.TLS != nil, MaxAge: -1})
	reply(w, 200, map[string]bool{"ok": true})
}
