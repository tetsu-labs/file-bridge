package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDeviceApprovalAndRoles(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "keep.txt"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	a := &app{root: root, requireApproval: true, code: "12345678", adminCode: "87654321", codeExpires: time.Now().Add(time.Hour), failures: map[string]attempt{}, hosts: map[string]bool{"localhost": true}}
	do := func(method, path, body, token string, local bool, want int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://localhost"+path, strings.NewReader(body))
		r.RemoteAddr = "192.168.1.2:1234"
		if local {
			r.RemoteAddr = "127.0.0.1:1234"
		}
		r.Header.Set("X-IFB-Request", "1")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
		}
		w := httptest.NewRecorder()
		a.serve(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, w.Code, want, w.Body.String())
		}
		return w
	}
	admin := do("POST", "/api/login", `{"code":"87654321"}`, "", true, 200).Result().Cookies()[0].Value
	remote := do("POST", "/api/login", `{"code":"12345678"}`, "", false, 200).Result().Cookies()[0].Value
	do("GET", "/api/info", "", admin, false, 403)
	do("GET", "/api/list", "", remote, false, 403)
	do("GET", "/api/download?path=keep.txt", "", remote, false, 403)
	do("POST", "/api/sessions", `{"id":"`+sessionID(remote)+`","role":"write"}`, remote, false, 403)
	do("GET", "/api/sessions", "", remote, true, 403)
	set := func(role string) {
		do("POST", "/api/sessions", `{"id":"`+sessionID(remote)+`","role":"`+role+`"}`, admin, true, 200)
	}
	set("read")
	do("GET", "/api/list", "", remote, false, 200)
	do("GET", "/api/shares", "", remote, false, 200)
	for _, p := range []string{"/api/mkdir", "/api/delete", "/api/rename", "/api/upload", "/api/resume", "/api/batch", "/api/shares?op=upload", "/api/archive", "/api/trash", "/api/clipboard", "/api/erase", "/api/process", "/api/root", "/api/sessions"} {
		do("POST", p, `{}`, remote, false, 403)
	}
	do("GET", "/api/local-files", "", remote, false, 403)
	do("GET", "/api/clipboard", "", remote, false, 403)
	set("write")
	do("GET", "/api/list", "", remote, false, 200)
	do("GET", "/api/storage", "", remote, false, 403)
	do("GET", "/api/sessions", "", remote, false, 403)
	// A write-authorized session reaches existing mutation validation rather than the role gate.
	do("POST", "/api/mkdir", `{"path":"","name":"newdir"}`, remote, false, 200)
	if _, err := os.Stat(filepath.Join(root, "newdir")); err != nil {
		t.Fatal(err)
	}
	set("pending")
	do("GET", "/api/list", "", remote, false, 403)
	do("POST", "/api/sessions", `{"id":"`+sessionID(remote)+`"}`, admin, true, 200)
	do("GET", "/api/list", "", remote, false, 401)
	if b, err := os.ReadFile(filepath.Join(root, "keep.txt")); err != nil || string(b) != "keep" {
		t.Fatal("original changed", err)
	}
}
