package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRC20Security(t *testing.T) {
	a := &app{requireApproval: true, code: "12345678", adminCode: "87654321", hosts: map[string]bool{"localhost": true}, codeExpires: time.Now().Add(time.Hour)}
	req := func(method, path, body, ip, token, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://localhost"+path, strings.NewReader(body))
		r.RemoteAddr = ip + ":1234"
		r.Header.Set("X-IFB-Request", "1")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if token != "" {
			r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
		}
		w := httptest.NewRecorder()
		a.serve(w, r)
		return w
	}
	login := func(code, ip string) *httptest.ResponseRecorder {
		return req("POST", "/api/login", `{"code":"`+code+`"}`, ip, "", "")
	}
	if w := login(a.code, "127.0.0.1"); w.Code != 401 {
		t.Fatal(w.Code)
	}
	w := login(a.adminCode, "127.0.0.1")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	admin := w.Result().Cookies()[0].Value
	w = login(a.code, "192.168.1.2")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	remote := w.Result().Cookies()[0].Value
	if w = req("GET", "/api/security-audit", "", "192.168.1.2", remote, ""); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w = req("GET", "/api/security-audit", "", "127.0.0.1", admin, "https://evil.example"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	for i := 0; i < 64; i++ {
		if w = login("wrong", fmt.Sprintf("192.168.2.%d", i+1)); w.Code != 401 {
			t.Fatal(i, w.Code)
		}
	}
	if w = login(a.code, "192.168.3.1"); w.Code != 429 {
		t.Fatal(w.Code)
	}
	if w = login(a.adminCode, "127.0.0.1"); w.Code != 200 {
		t.Fatal(w.Code)
	}
	for i := 0; i < 600; i++ {
		login("wrong", "192.168.3.1")
	}
	w = req("GET", "/api/security-audit", "", "127.0.0.1", admin, "")
	if w.Code != 200 || len(a.securityEvents) != 512 {
		t.Fatal(w.Code, len(a.securityEvents))
	}
	for _, secret := range []string{a.code, a.adminCode, admin, remote, "wrong"} {
		if strings.Contains(w.Body.String(), secret) {
			t.Fatal("secret leaked")
		}
	}
}
