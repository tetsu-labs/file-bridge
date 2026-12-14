package main

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPairingLifecycle(t *testing.T) {
	a := &app{code: "12345678", adminCode: "87654321", codeExpires: time.Now().Add(time.Minute), failures: map[string]attempt{}, hosts: map[string]bool{"localhost": true, "192.168.0.1": true}}
	do := func(method, path, body, token string, local bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://localhost"+path, strings.NewReader(body))
		r.RemoteAddr = "192.168.0.2:1234"
		if local {
			r.RemoteAddr = "127.0.0.1:1234"
		}
		r.Header.Set("X-IFB-Request", "1")
		if token != "" {
			r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
		}
		w := httptest.NewRecorder()
		a.serve(w, r)
		return w
	}
	login := func(code string, local bool, status int) string {
		w := do("POST", "/api/login", `{"code":"`+code+`"}`, "", local)
		if w.Code != status {
			t.Fatalf("login %d %s", w.Code, w.Body.String())
		}
		if status == 200 {
			return w.Result().Cookies()[0].Value
		}
		return ""
	}
	admin := login("87654321", true, 200)
	login("87654321", false, 401)
	remote := login("12345678", false, 200)
	if w := do("GET", "/api/sessions", "", remote, false); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := do("POST", "/api/pairing", `{"action":"rotate"}`, remote, false); w.Code != 403 {
		t.Fatal(w.Code)
	}
	a.codeExpires = time.Now().Add(-time.Second)
	login("12345678", false, 401)
	if w := do("GET", "/api/info", "", remote, false); w.Code != 200 {
		t.Fatal(w.Code)
	}
	w := do("POST", "/api/pairing", `{"action":"rotate"}`, admin, true)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var p struct {
		Code   string
		Active bool
	}
	json.Unmarshal(w.Body.Bytes(), &p)
	if !p.Active || p.Code == "12345678" || p.Code == "87654321" {
		t.Fatal(p)
	}
	login("12345678", false, 401)
	newToken := login(p.Code, false, 200)
	w = do("GET", "/api/sessions", "", admin, true)
	if w.Code != 200 || strings.Contains(w.Body.String(), remote) || strings.Contains(w.Body.String(), admin) || !strings.Contains(w.Body.String(), sessionID(remote)) {
		t.Fatal(w.Code, w.Body.String())
	}
	w = do("POST", "/api/sessions", `{"id":"`+sessionID(remote)+`"}`, admin, true)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w = do("GET", "/api/info", "", remote, false); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w = do("GET", "/api/info", "", newToken, false); w.Code != 200 {
		t.Fatal(w.Code)
	}
	if w = do("POST", "/api/logout", `{}`, newToken, false); w.Code != 200 || w.Result().Cookies()[0].MaxAge != -1 {
		t.Fatal(w.Code)
	}
	if w = do("GET", "/api/info", "", newToken, false); w.Code != 401 {
		t.Fatal(w.Code)
	}
}
func TestGeneratedTLS(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tls")
	if e := generateTLS(dir, []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("192.168.1.2")}); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "root.cer"))
	if e != nil {
		t.Fatal(e)
	}
	ca, e := x509.ParseCertificate(b)
	if e != nil {
		t.Fatal(e)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca)
	pair, e := tls.LoadX509KeyPair(filepath.Join(dir, "server.pem"), filepath.Join(dir, "server-key.pem"))
	if e != nil {
		t.Fatal(e)
	}
	leaf, e := x509.ParseCertificate(pair.Certificate[0])
	if e != nil {
		t.Fatal(e)
	}
	for _, host := range []string{"localhost", "127.0.0.1", "192.168.1.2"} {
		if _, e = leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: host}); e != nil {
			t.Fatal(host, e)
		}
	}
	if _, e = leaf.Verify(x509.VerifyOptions{Roots: pool, DNSName: "192.168.1.3"}); e == nil {
		t.Fatal("wrong host accepted")
	}
	if e = generateTLS(dir, nil); e == nil {
		t.Fatal("overwrote existing certs")
	}
	if _, e = os.Stat(filepath.Join(dir, "ca-key.pem")); !os.IsNotExist(e) {
		t.Fatal("CA key persisted")
	}
}
