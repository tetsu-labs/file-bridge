package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSessionExpiryAndIsolation(t *testing.T) {
	a := &app{code: "12345678", failures: map[string]attempt{}}
	login := func() string {
		r := httptest.NewRequest("POST", "http://localhost/api/login", strings.NewReader(`{"code":"12345678"}`))
		w := httptest.NewRecorder()
		a.login(w, r)
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		return w.Result().Cookies()[0].Value
	}
	x, y := login(), login()
	if x == y {
		t.Fatal("shared session")
	}
	r := httptest.NewRequest("GET", "http://localhost/", nil)
	r.Header.Set("Cookie", cookieName+"="+x)
	if !a.auth(r) {
		t.Fatal("valid session rejected")
	}
	a.sessions[x] = time.Now().Add(-time.Second)
	if a.auth(r) {
		t.Fatal("expired session accepted")
	}
	r.Header.Set("Cookie", cookieName+"="+y)
	if !a.auth(r) {
		t.Fatal("other session rejected")
	}
}
func TestReplacedRootRejected(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	os.Mkdir(root, 0700)
	os.Mkdir(outside, 0700)
	os.Remove(root)
	if e := os.Symlink(outside, root); e != nil {
		t.Skip(e)
	}
	if _, e := resolve(root, ""); e == nil {
		t.Fatal("replaced root accepted")
	}
	if _, e := trashBase(root, true); e == nil {
		t.Fatal("unsafe trash created")
	}
}
