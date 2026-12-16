package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRC29SavedSharePolicy(t *testing.T) {
	base := t.TempDir()
	mk := func(rel string) string {
		p := filepath.Join(base, rel)
		if e := os.MkdirAll(p, 0700); e != nil {
			t.Fatal(e)
		}
		return p
	}
	root, ro, rw, cfg := mk("root"), mk("read-only"), mk("writable"), mk("private")
	nested, hidden := mk("read-only/nested"), mk("writable/.ifb-trash/item")
	a := &app{root: root, cfg: filepath.Join(cfg, "folder.txt")}
	save := func(v map[string]share) {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(e)
		}
		if e = os.WriteFile(a.cfg+".shares.json", b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	valid := map[string]share{"ro": {"ro", ro, true}, "rw": {"rw", rw, false}}
	save(valid)
	if e := a.loadValidatedShares(); e != nil || !a.shares["ro"].ReadOnly {
		t.Fatal(e, a.shares)
	}
	cases := []struct {
		name string
		v    map[string]share
	}{
		{"main root alias", map[string]share{"ro": {"ro", root, true}}},
		{"nested writable alias", map[string]share{"ro": {"ro", ro, true}, "nested": {"nested", nested, false}}},
		{"internal trash", map[string]share{"hidden": {"hidden", hidden, false}}},
		{"config storage", map[string]share{"cfg": {"cfg", cfg, false}}},
		{"name mismatch", map[string]share{"other": {"ro", ro, true}}},
		{"relative root", map[string]share{"ro": {"ro", "relative", true}}},
		{"missing root", map[string]share{"ro": {"ro", filepath.Join(base, "missing"), true}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			save(tc.v)
			if e := a.loadValidatedShares(); e == nil {
				t.Fatal("unsafe persisted share accepted")
			}
			if len(a.shares) != 2 || !a.shares["ro"].ReadOnly {
				t.Fatal("active map changed on failure")
			}
		})
	}
	save(valid)
	a.root = nested
	if e := a.loadValidatedShares(); e == nil {
		t.Fatal("main root bypassed read-only share")
	}
	a.root = root
	for _, v := range []string{"{broken", "null"} {
		if e := os.WriteFile(a.cfg+".shares.json", []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
		if e := a.loadValidatedShares(); e == nil {
			t.Fatal("malformed config accepted")
		}
	}
}

func TestRC29TLSAndInternalRootPolicy(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	tlsDir := filepath.Join(base, "tls")
	hidden := filepath.Join(base, ".ifb-trash", "item")
	stage := filepath.Join(base, ".ifb-upload-stage", "item")
	for _, p := range []string{root, tlsDir, hidden, stage} {
		if e := os.MkdirAll(p, 0700); e != nil {
			t.Fatal(e)
		}
	}
	key := filepath.Join(tlsDir, "private.pem")
	if e := os.WriteFile(key, []byte("synthetic key fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	protected, e := canonicalTLSPaths(key)
	if e != nil {
		t.Fatal(e)
	}
	a := &app{root: root, protectedTLSPaths: protected, shares: map[string]share{}}
	if e = a.validateSharedRoot(root); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{base, tlsDir, hidden, stage} {
		if e = a.validateSharedRoot(p); e == nil {
			t.Fatal("unsafe root accepted", p)
		}
	}
	for _, p := range []string{hidden, stage} {
		if _, e := resolve(p, ""); e == nil {
			t.Fatal("internal root resolved", p)
		}
	}
	for _, p := range []string{tlsDir, hidden, stage} {
		b, _ := json.Marshal(share{"test", p, false})
		r := httptest.NewRequest("POST", "/api/shares?op=register", strings.NewReader(string(b)))
		r.RemoteAddr = "127.0.0.1:1234"
		w := httptest.NewRecorder()
		a.sharesAPI(w, r)
		if w.Code != 400 {
			t.Fatal("registration accepted", p, w.Code)
		}
		b, _ = json.Marshal(map[string]string{"root": p})
		r = httptest.NewRequest("POST", "/api/root", strings.NewReader(string(b)))
		r.RemoteAddr = "127.0.0.1:1234"
		w = httptest.NewRecorder()
		a.setRoot(w, r)
		if w.Code != 400 || a.root != root {
			t.Fatal("root changed", p, w.Code)
		}
	}
	if got, e := os.ReadFile(key); e != nil || string(got) != "synthetic key fixture" {
		t.Fatal("key changed", e)
	}
}

func TestRC29MissingRoleDenied(t *testing.T) {
	a := &app{root: t.TempDir(), requireApproval: true, sessions: map[string]time.Time{"token": time.Now().Add(time.Hour)}, sessionDetails: map[string]sessionDetail{"token": {}}, hosts: map[string]bool{"localhost": true}}
	for _, ip := range []string{"127.0.0.1:1234", "192.168.1.2:1234"} {
		r := httptest.NewRequest("GET", "http://localhost/api/list", nil)
		r.RemoteAddr = ip
		r.AddCookie(&http.Cookie{Name: cookieName, Value: "token"})
		w := httptest.NewRecorder()
		a.serve(w, r)
		if w.Code != 403 {
			t.Fatal(ip, w.Code)
		}
	}
}

func TestRC29DownloadRegularOnly(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "keep.txt")
	if e := os.WriteFile(file, []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	f, e := openRegularDownload(file)
	if e != nil {
		t.Fatal(e)
	}
	f.Close()
	if f, e = openRegularDownload(root); e == nil {
		f.Close()
		t.Fatal("directory opened")
	}
	outside := filepath.Join(t.TempDir(), "secret.txt")
	if e = os.WriteFile(outside, []byte("outside"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.Symlink(outside, filepath.Join(root, "alias.txt")); e != nil {
		t.Skip("symlink unavailable", e)
	}
	if f, e = openRegularDownload(filepath.Join(root, "alias.txt")); e == nil {
		f.Close()
		t.Fatal("link opened")
	}
	if _, e = resolve(root, "alias.txt"); e == nil {
		t.Fatal("outside link resolved")
	}
}
