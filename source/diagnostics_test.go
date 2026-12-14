package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDiagnostics(t *testing.T) {
	a := &app{}
	r := httptest.NewRequest("GET", "http://localhost/api/diagnostics", nil)
	r.RemoteAddr = "192.168.1.2:1234"
	w := httptest.NewRecorder()
	a.diagnostics(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
	r = httptest.NewRequest("GET", "http://localhost/api/diagnostics?op=download", nil)
	w = httptest.NewRecorder()
	a.diagnostics(w, r)
	if w.Code != 200 || w.Body.Len() != diagBytes {
		t.Fatal(w.Code, w.Body.Len())
	}
	r = httptest.NewRequest("POST", "http://localhost/api/diagnostics?op=upload", strings.NewReader(strings.Repeat("x", diagBytes)))
	w = httptest.NewRecorder()
	a.diagnostics(w, r)
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	r = httptest.NewRequest("POST", "http://localhost/api/diagnostics?op=upload", strings.NewReader("x"))
	w = httptest.NewRecorder()
	a.diagnostics(w, r)
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
