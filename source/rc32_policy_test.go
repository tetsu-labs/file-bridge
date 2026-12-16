package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A local drive path must not bypass the policy enforced by the share selector.
func TestRC32LocalDriveReadOnlyShare(t *testing.T) {
	base := t.TempDir()
	ro := filepath.Join(base, "readonly")
	rw := filepath.Join(base, "writable")
	for _, p := range []string{ro, rw} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	original := filepath.Join(ro, "keep.txt")
	if err := os.WriteFile(original, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(original)
	if err != nil {
		t.Fatal(err)
	}
	expected := entry{st.Name(), false, st.Size(), st.ModTime()}
	a := &app{root: t.TempDir(), shares: map[string]share{"ro": {Name: "ro", Root: ro, ReadOnly: true}}}
	drives := []storageDrive{{Root: base, Kind: "fixed"}}
	for _, tc := range []struct {
		name, op string
		body     any
	}{
		{"mkdir", "mkdir", map[string]any{"destination": localLocation{Drive: base, Path: "readonly"}, "name": "injected"}},
		{"copy into share", "copy", map[string]any{"destination": localLocation{Drive: base, Path: "readonly"}, "source": localLocation{Drive: base, Path: "readonly/keep.txt"}, "expected": expected}},
		{"move out of share", "move", map[string]any{"destination": localLocation{Drive: base, Path: "writable"}, "source": localLocation{Drive: base, Path: "readonly/keep.txt"}, "expected": expected}},
		{"rename", "rename", map[string]any{"source": localLocation{Drive: base, Path: "readonly/keep.txt"}, "name": "changed.txt", "expected": expected}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(original, []byte("original"), 0600); err != nil {
				t.Fatal(err)
			}
			st, err := os.Stat(original)
			if err != nil {
				t.Fatal(err)
			}
			tc.body.(map[string]any)["expected"] = entry{st.Name(), false, st.Size(), st.ModTime()}
			b, err := json.Marshal(tc.body)
			if err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest("POST", "/api/local-files?op="+tc.op, bytes.NewReader(b))
			w := httptest.NewRecorder()
			a.localFiles(w, r, drives)
			if w.Code != 403 {
				t.Fatalf("policy bypass: got %d, want 403: %s", w.Code, w.Body.String())
			}
			b, err = os.ReadFile(original)
			if err != nil || string(b) != "original" {
				t.Fatalf("original changed: %q %v", b, err)
			}
		})
	}
	// Reading and copying OUT remain supported, and unrelated writes remain available.
	if _, err := a.localResolve(localLocation{Drive: base, Path: "readonly/keep.txt"}, drives, false); err != nil {
		t.Fatal(err)
	}
	if _, err := a.localResolve(localLocation{Share: "ro", Path: "keep.txt"}, drives, true); err == nil {
		t.Fatal("writable share selector accepted")
	}
	if _, err := a.localResolve(localLocation{Drive: base, Path: "writable"}, drives, true); err != nil {
		t.Fatal(err)
	}
	st, err = os.Stat(original)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{
		"source":      localLocation{Drive: base, Path: "readonly/keep.txt"},
		"destination": localLocation{Drive: base, Path: "writable"},
		"expected":    entry{st.Name(), false, st.Size(), st.ModTime()},
	})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	a.localFiles(w, httptest.NewRequest("POST", "/api/local-files?op=copy", bytes.NewReader(body)), drives)
	if w.Code != 200 {
		t.Fatalf("copy out blocked: %d %s", w.Code, w.Body.String())
	}
	for _, path := range []string{original, filepath.Join(rw, "keep.txt")} {
		b, err := os.ReadFile(path)
		if err != nil || string(b) != "original" {
			t.Fatalf("copy changed data: %q %v", b, err)
		}
	}
}

// Exercise policy at the public dispatcher, before filesystem handlers run.
func TestRC32RequestBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name, role, addr, method, path, origin, host, fetch, marker string
		expired                                                     bool
		want                                                        int
	}{
		{name: "expired", role: "write", expired: true, want: 401},
		{name: "pending", role: "pending", want: 403},
		{name: "missing role", want: 403},
		{name: "unknown role", role: "administrator", want: 403},
		{name: "local cookie on LAN", role: "local", want: 403},
		{name: "remote cookie on localhost", role: "write", addr: "127.0.0.1:1234", want: 403},
		{name: "untrusted host", role: "write", host: "evil.example", want: 403},
		{name: "cross origin", role: "write", origin: "https://evil.example", want: 403},
		{name: "cross-site fetch", role: "write", fetch: "cross-site", want: 403},
		{name: "missing CSRF marker", role: "write", method: "POST", path: "/api/mkdir", want: 403},
		{name: "read-only mutation", role: "read", method: "POST", path: "/api/mkdir", marker: "1", want: 403},
		{name: "read-only unknown operation", role: "read", path: "/api/shares?op=unknown", want: 403},
		{name: "LAN admin route", role: "write", path: "/api/sessions", want: 403},
		{name: "read list", role: "read", want: 200},
		{name: "write list", role: "write", want: 200},
		{name: "local list", role: "local", addr: "127.0.0.1:1234", want: 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expiry := time.Now().Add(time.Hour)
			if tc.expired {
				expiry = time.Now().Add(-time.Second)
			}
			a := &app{root: t.TempDir(), requireApproval: true, hosts: map[string]bool{"localhost": true}, sessions: map[string]time.Time{"test-token": expiry}, sessionDetails: map[string]sessionDetail{"test-token": {Role: tc.role}}}
			method, path, host, addr := tc.method, tc.path, tc.host, tc.addr
			if method == "" {
				method = "GET"
			}
			if path == "" {
				path = "/api/list"
			}
			if host == "" {
				host = "localhost"
			}
			if addr == "" {
				addr = "192.168.1.2:1234"
			}
			r := httptest.NewRequest(method, "http://"+host+path, strings.NewReader(`{"name":"forbidden"}`))
			r.RemoteAddr = addr
			r.AddCookie(&http.Cookie{Name: cookieName, Value: "test-token"})
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("Sec-Fetch-Site", tc.fetch)
			r.Header.Set("X-IFB-Request", tc.marker)
			// Forwarded headers must not grant localhost privileges.
			r.Header.Set("X-Forwarded-For", "127.0.0.1")
			w := httptest.NewRecorder()
			a.serve(w, r)
			if w.Code != tc.want {
				t.Fatalf("got %d want %d: %s", w.Code, tc.want, w.Body.String())
			}
			if _, err := os.Stat(filepath.Join(a.root, "forbidden")); !os.IsNotExist(err) {
				t.Fatal("denied request changed filesystem", err)
			}
		})
	}
}

func TestRC32PathContainment(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("private fixture"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{"../secret.txt", "/secret.txt", "..\\secret.txt", ".ifb-trash", ".IFB-UPLOAD-operation-journal", "CON", "NUL.txt", "COM¹.txt", "name.", "name ", "file:stream"} {
		t.Run(rel, func(t *testing.T) {
			if _, err := resolve(root, rel); err == nil {
				t.Fatalf("unsafe path accepted: %q", rel)
			}
		})
	}
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Skip("symlink fixture unavailable:", err)
	}
	if _, err := resolve(root, "linked/secret.txt"); err == nil {
		t.Fatal("symlink escaped root")
	}
	b, err := os.ReadFile(secret)
	if err != nil || string(b) != "private fixture" {
		t.Fatal("outside file changed", err)
	}
}
