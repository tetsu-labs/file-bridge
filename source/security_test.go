package main

import (
	"crypto/tls"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHistoryPersistence(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "folder.txt")
	a := &app{cfg: cfg}
	a.recordTransfer(transferRecord{Name: "日本語.txt", SHA256: "test", Time: time.Now()})
	a.recordTransfer(transferRecord{Name: "next.txt"})
	b := &app{cfg: cfg}
	b.loadHistory()
	if len(b.history) != 2 || b.history[0].Name != "日本語.txt" || b.historyError != "" {
		t.Fatalf("history: %+v %s", b.history, b.historyError)
	}
	r := httptest.NewRequest("GET", "http://localhost/api/history?export=1", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	w := httptest.NewRecorder()
	b.historyAPI(w, r)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Disposition"), "attachment") {
		t.Fatal(w.Code, w.Header())
	}
	r.RemoteAddr = "192.168.1.2:1234"
	w = httptest.NewRecorder()
	b.historyAPI(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestTLSGuardAndCookie(t *testing.T) {
	a := &app{code: "12345678", hosts: map[string]bool{"localhost": true}, failures: map[string]attempt{}, scheme: "https"}
	r := httptest.NewRequest("POST", "https://localhost/api/login", strings.NewReader(`{"code":"12345678"}`))
	r.RemoteAddr = "127.0.0.1:1234"
	r.TLS = &tls.ConnectionState{}
	r.Header.Set("X-IFB-Request", "1")
	r.Header.Set("Origin", "https://localhost")
	w := httptest.NewRecorder()
	a.serve(w, r)
	if w.Code != 200 || !w.Result().Cookies()[0].Secure {
		t.Fatal(w.Code, w.Body.String())
	}
	r.Header.Set("Origin", "http://localhost")
	w = httptest.NewRecorder()
	a.serve(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
