package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverwriteVerified(t *testing.T) {
	for _, n := range []int{0, 1, 1048576 + 17} {
		p := filepath.Join(t.TempDir(), "test")
		old := bytes.Repeat([]byte{42}, n)
		if e := os.WriteFile(p, old, 0600); e != nil {
			t.Fatal(e)
		}
		f, e := os.OpenFile(p, os.O_RDWR, 0)
		if e != nil {
			t.Fatal(e)
		}
		e = overwriteVerified(f, int64(n))
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		got, e := os.ReadFile(p)
		if e != nil || len(got) != n || (n > 1 && bytes.Equal(old, got)) {
			t.Fatal("overwrite failed")
		}
	}
}
func TestEraseRemoteDenied(t *testing.T) {
	a := &app{}
	r := httptest.NewRequest("POST", "/api/erase", strings.NewReader(`{}`))
	r.RemoteAddr = "192.168.1.4:1234"
	w := httptest.NewRecorder()
	a.eraseAPI(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestEraseMissingAndDirectory(t *testing.T) {
	a := &app{root: t.TempDir()}
	os.Mkdir(filepath.Join(a.root, "dir"), 0700)
	for _, p := range []string{"missing", "dir", "../bad"} {
		r := httptest.NewRequest("POST", "/api/erase", strings.NewReader(`{"path":"`+p+`"}`))
		r.RemoteAddr = "127.0.0.1:1234"
		w := httptest.NewRecorder()
		a.eraseAPI(w, r)
		if w.Code < 400 {
			t.Fatal(w.Code)
		}
	}
}
