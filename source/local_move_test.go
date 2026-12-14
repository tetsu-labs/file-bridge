package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRC10LocalMove(t *testing.T) {
	root := t.TempDir()
	transfer := filepath.Join(root, "transfer")
	os.Mkdir(transfer, 0700)
	os.Mkdir(filepath.Join(root, "dest"), 0700)
	a := &app{root: transfer, shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	call := func(op, src, dst, name string, want int) {
		st, e := os.Lstat(filepath.Join(root, src))
		if e != nil {
			t.Fatal(e)
		}
		body, _ := json.Marshal(map[string]any{"source": localLocation{Drive: root, Path: src}, "destination": localLocation{Drive: root, Path: dst}, "name": name, "expected": entry{st.Name(), st.IsDir(), st.Size(), st.ModTime()}})
		req := httptest.NewRequest("POST", "/api/local-files?op="+op, bytes.NewReader(body))
		w := httptest.NewRecorder()
		a.localFiles(w, req, drives)
		if w.Code != want {
			t.Fatalf("%s %s: %d %s", op, src, w.Code, w.Body.String())
		}
	}
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("source"), 0600)
	os.WriteFile(filepath.Join(root, "dest", "a.txt"), []byte("existing"), 0600)
	call("move", "a.txt", "dest", "", 409)
	if b, _ := os.ReadFile(filepath.Join(root, "a.txt")); string(b) != "source" {
		t.Fatal("source changed")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "dest", "a.txt")); string(b) != "existing" {
		t.Fatal("destination changed")
	}
	os.Remove(filepath.Join(root, "dest", "a.txt"))
	call("move", "a.txt", "dest", "", 200)
	if _, e := os.Stat(filepath.Join(root, "a.txt")); !os.IsNotExist(e) {
		t.Fatal("source remains")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "dest", "a.txt")); string(b) != "source" {
		t.Fatal("wrong content")
	}
	call("move", "dest/a.txt", "dest", "", 409)
	call("rename", "transfer", "", "renamed", 403)
	os.MkdirAll(filepath.Join(root, "tree", "sub"), 0700)
	call("move", "tree", "tree/sub", "", 409)
	if runtime.GOOS == "windows" {
		call("rename", "tree", "", "renamed", 200)
		call("move", "renamed", "dest", "", 200)
		if s, e := os.Stat(filepath.Join(root, "dest", "renamed", "sub")); e != nil || !s.IsDir() {
			t.Fatal("directory lost")
		}
	} else {
		call("rename", "tree", "", "renamed", 409)
	}
}
