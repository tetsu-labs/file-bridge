package main

import (
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStorageLocalOnly(t *testing.T) {
	a := &app{}
	for _, path := range []string{"/api/storage", "/api/storage?op=browse&drive=C%3A%5C", "/api/storage?op=browse&drive=C%3A%5C&path=Users"} {
		r := httptest.NewRequest("GET", path, nil)
		r.RemoteAddr = "192.168.1.3:1234"
		r.Header.Set("X-Forwarded-For", "127.0.0.1")
		w := httptest.NewRecorder()
		a.storageAPI(w, r)
		if w.Code != 403 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
	r := httptest.NewRequest("POST", "/api/storage", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	w := httptest.NewRecorder()
	a.storageAPI(w, r)
	if w.Code != 405 {
		t.Fatal(w.Code)
	}
}

func TestStorageBrowse(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, "private")
	dir := filepath.Join(root, "Documents")
	for _, p := range []string{cfg, dir, filepath.Join(dir, "sub")} {
		if e := os.Mkdir(p, 0700); e != nil {
			t.Fatal(e)
		}
	}
	os.WriteFile(filepath.Join(root, "secret.txt"), []byte("private"), 0600)
	a := &app{cfg: filepath.Join(cfg, "config.json")}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	call := func(drive, rel string, status int) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/api/storage?"+url.Values{"op": {"browse"}, "drive": {drive}, "path": {rel}}.Encode(), nil)
		w := httptest.NewRecorder()
		a.storageBrowse(w, r, drives)
		if w.Code != status {
			t.Fatalf("%s: %d %s", rel, w.Code, w.Body.String())
		}
		return w
	}
	w := call(root, "", 200)
	var data struct{ Folders []string }
	if e := json.Unmarshal(w.Body.Bytes(), &data); e != nil || len(data.Folders) != 1 || data.Folders[0] != "Documents" {
		t.Fatalf("bad list: %s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), "secret.txt") || strings.Contains(w.Body.String(), "private") {
		t.Fatal("protected item leaked")
	}
	call(root, "Documents/sub", 200)
	call(root, "../outside", 404)
	call(root, "private", 403)
	call(root, "secret.txt", 403)
	call(filepath.Join(root, "fake"), "", 404)
}
