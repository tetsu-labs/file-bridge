package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalFilesIsolationAndCopy(t *testing.T) {
	root := t.TempDir()
	transfer := t.TempDir()
	cfg := filepath.Join(root, "config")
	os.Mkdir(cfg, 0700)
	os.WriteFile(filepath.Join(cfg, "secret"), []byte("hidden"), 0600)
	os.WriteFile(filepath.Join(root, "test.txt"), []byte("original"), 0600)
	a := &app{root: transfer, cfg: filepath.Join(cfg, "settings"), shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	call := func(method, op, path string, body any, want int) *httptest.ResponseRecorder {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest(method, "/api/local-files?"+url.Values{"op": {op}, "drive": {root}, "path": {path}}.Encode(), bytes.NewReader(b))
		w := httptest.NewRecorder()
		a.localFiles(w, r, drives)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", op, path, w.Code, w.Body.String())
		}
		return w
	}
	for _, method := range []string{"GET", "POST"} {
		r := httptest.NewRequest(method, "/api/local-files?op=list", nil)
		r.RemoteAddr = "192.168.1.2:1234"
		r.Header.Set("X-Forwarded-For", "127.0.0.1")
		w := httptest.NewRecorder()
		a.localFilesAPI(w, r)
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
	}
	w := call("GET", "list", "", nil, 200)
	var entries []entry
	if json.Unmarshal(w.Body.Bytes(), &entries) != nil || len(entries) != 1 || entries[0].Name != "test.txt" {
		t.Fatal(w.Body.String())
	}
	call("GET", "list", "config", nil, 403)
	call("GET", "download", "config/secret", nil, 403)
	call("GET", "download", "../outside", nil, 403)
	if w := call("GET", "download", "test.txt", nil, 200); w.Body.String() != "original" {
		t.Fatal(w.Body.String())
	}
	body := map[string]any{"source": localLocation{Drive: root, Path: "test.txt"}, "destination": localLocation{}, "expected": entries[0]}
	call("POST", "copy", "", body, 200)
	call("POST", "copy", "", body, 409)
	if b, _ := os.ReadFile(filepath.Join(transfer, "test.txt")); string(b) != "original" {
		t.Fatal(string(b))
	}
	call("POST", "mkdir", "", map[string]any{"destination": localLocation{Drive: root}, "name": "new"}, 200)
	call("POST", "copy", "", map[string]any{"source": localLocation{Path: "test.txt"}, "destination": localLocation{Drive: root, Path: "new"}, "expected": func() entry {
		st, _ := os.Stat(filepath.Join(transfer, "test.txt"))
		return entry{st.Name(), false, st.Size(), st.ModTime()}
	}()}, 200)
	os.WriteFile(filepath.Join(root, "test.txt"), []byte("changed content"), 0600)
	body["destination"] = localLocation{Drive: root, Path: "new"}
	call("POST", "copy", "", body, 409)
	if len(a.shares) != 0 {
		t.Fatal("local copy created a share")
	}
	call("POST", "mkdir", "", map[string]any{"destination": localLocation{Drive: root, Path: "config"}, "name": "bad"}, 403)
}

func TestRC9LocalRenameAndTree(t *testing.T) {
	root, dst := t.TempDir(), t.TempDir()
	a := &app{root: dst, shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	call := func(op string, body any, want int) {
		b, _ := json.Marshal(body)
		r := httptest.NewRequest("POST", "/api/local-files?op="+op, bytes.NewReader(b))
		w := httptest.NewRecorder()
		a.localFiles(w, r, drives)
		if w.Code != want {
			t.Fatalf("%s: %d %s", op, w.Code, w.Body.String())
		}
	}
	expected := func(path string) entry {
		s, e := os.Stat(filepath.Join(root, path))
		if e != nil {
			t.Fatal(e)
		}
		return entry{s.Name(), s.IsDir(), s.Size(), s.ModTime()}
	}
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("original"), 0600)
	os.WriteFile(filepath.Join(root, "exists.txt"), []byte("keep"), 0600)
	body := map[string]any{"source": localLocation{Drive: root, Path: "a.txt"}, "expected": expected("a.txt"), "name": "exists.txt"}
	call("rename", body, 409)
	body["name"] = "../bad"
	call("rename", body, 400)
	body["name"] = "b.txt"
	call("rename", body, 200)
	if b, _ := os.ReadFile(filepath.Join(root, "b.txt")); string(b) != "original" {
		t.Fatal(string(b))
	}
	if _, e := os.Stat(filepath.Join(root, "a.txt")); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	os.MkdirAll(filepath.Join(root, "tree", "empty"), 0700)
	os.WriteFile(filepath.Join(root, "tree", "nested.txt"), []byte("nested"), 0600)
	body = map[string]any{"source": localLocation{Drive: root, Path: "tree"}, "expected": expected("tree"), "destination": localLocation{}}
	call("copy", body, 200)
	call("copy", body, 409)
	if b, _ := os.ReadFile(filepath.Join(dst, "tree", "nested.txt")); string(b) != "nested" {
		t.Fatal(string(b))
	}
	if s, e := os.Stat(filepath.Join(dst, "tree", "empty")); e != nil || !s.IsDir() {
		t.Fatal(e)
	}
	body["destination"] = localLocation{Drive: root, Path: "tree"}
	call("copy", body, 409)
}
