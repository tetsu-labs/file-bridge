package main

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func rc11Call(t *testing.T, a *app, drives []storageDrive, method, op, drive string, body any, want int) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	r := httptest.NewRequest(method, "/api/local-files?"+url.Values{"op": {op}, "drive": {drive}}.Encode(), bytes.NewReader(b))
	w := httptest.NewRecorder()
	a.localFiles(w, r, drives)
	if w.Code != want {
		t.Fatalf("%s got %d want %d: %s", op, w.Code, want, w.Body.String())
	}
	return w
}
func rc11Entry(t *testing.T, p string) entry {
	t.Helper()
	s, e := os.Lstat(p)
	if e != nil {
		t.Fatal(e)
	}
	return entry{s.Name(), s.IsDir(), s.Size(), s.ModTime()}
}
func TestRC11LocalTrash(t *testing.T) {
	root := t.TempDir()
	transfer := filepath.Join(root, "transfer")
	os.Mkdir(transfer, 0700)
	a := &app{root: transfer, shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	src := filepath.Join(root, "note.txt")
	os.WriteFile(src, []byte("original"), 0600)
	body := map[string]any{"source": localLocation{Drive: root, Path: "note.txt"}, "expected": rc11Entry(t, src)}
	rc11Call(t, a, drives, "POST", "trash-put", root, body, 200)
	if _, e := os.Stat(src); !os.IsNotExist(e) {
		t.Fatal("source not recycled")
	}
	w := rc11Call(t, a, drives, "GET", "trash-list", root, nil, 200)
	var items []trashItem
	if e := json.Unmarshal(w.Body.Bytes(), &items); e != nil || len(items) != 1 {
		t.Fatal(w.Body.String())
	}
	item := filepath.Join(root, localTrashDir, items[0].ID, "data")
	if b, e := os.ReadFile(item); e != nil || string(b) != "original" {
		t.Fatal("original missing")
	}
	restore := map[string]any{"source": localLocation{Drive: root}, "id": items[0].ID}
	os.WriteFile(src, []byte("collision"), 0600)
	rc11Call(t, a, drives, "POST", "trash-restore", root, restore, 409)
	if b, _ := os.ReadFile(src); string(b) != "collision" {
		t.Fatal("overwritten")
	}
	if b, _ := os.ReadFile(item); string(b) != "original" {
		t.Fatal("trash changed")
	}
	os.Remove(src)
	rc11Call(t, a, drives, "POST", "trash-restore", root, restore, 200)
	if b, _ := os.ReadFile(src); string(b) != "original" {
		t.Fatal("restore mismatch")
	}
	w = rc11Call(t, a, drives, "GET", "trash-list", root, nil, 200)
	if w.Body.String() != "[]\n" && w.Body.String() != "[]" {
		t.Fatal(w.Body.String())
	}
	if _, e := resolve(root, localTrashDir); e == nil {
		t.Fatal("trash directory exposed")
	}
	if _, e := resolve(filepath.Join(root, localTrashDir), ""); e == nil {
		t.Fatal("trash root exposed")
	}
	os.WriteFile(src, []byte("changed size"), 0600)
	rc11Call(t, a, drives, "POST", "trash-put", root, body, 409)
	body = map[string]any{"source": localLocation{Drive: root, Path: "transfer"}, "expected": rc11Entry(t, transfer)}
	rc11Call(t, a, drives, "POST", "trash-put", root, body, 403)
	r := httptest.NewRequest("GET", "/api/local-files?op=trash-list", nil)
	r.RemoteAddr = "192.168.1.2:1234"
	r.Header.Set("X-Forwarded-For", "127.0.0.1")
	w = httptest.NewRecorder()
	a.localFilesAPI(w, r)
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}
func TestRC11CrossVolume(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux cross-filesystem fixture")
	}
	root := t.TempDir()
	dst, e := os.MkdirTemp("/dev/shm", "ifb-rc11-")
	if e != nil {
		t.Skip(e)
	}
	defer os.RemoveAll(dst)
	transfer := filepath.Join(root, "transfer")
	os.Mkdir(transfer, 0700)
	a := &app{root: transfer, shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}, {Root: dst, Kind: "fixed"}}
	src := filepath.Join(root, "move.txt")
	os.WriteFile(src, []byte("verified original"), 0600)
	// Prove distinct filesystems before testing the fallback.
	probe := filepath.Join(dst, "probe")
	e = os.Link(src, probe)
	if e == nil {
		os.Remove(probe)
		t.Skip("same filesystem")
	}
	if !crossDevice(e) {
		t.Skip(e)
	}
	body := map[string]any{"source": localLocation{Drive: root, Path: "move.txt"}, "destination": localLocation{Drive: dst}, "expected": rc11Entry(t, src)}
	rc11Call(t, a, drives, "POST", "move", root, body, 409)
	if b, _ := os.ReadFile(src); string(b) != "verified original" {
		t.Fatal("source lost")
	}
	body["allowCrossVolume"] = true
	rc11Call(t, a, drives, "POST", "move", root, body, 200)
	if b, _ := os.ReadFile(filepath.Join(dst, "move.txt")); string(b) != "verified original" {
		t.Fatal("destination mismatch")
	}
	w := rc11Call(t, a, drives, "GET", "trash-list", root, nil, 200)
	var items []trashItem
	json.Unmarshal(w.Body.Bytes(), &items)
	if len(items) != 1 {
		t.Fatal(w.Body.String())
	}
	if b, _ := os.ReadFile(filepath.Join(root, localTrashDir, items[0].ID, "data")); string(b) != "verified original" {
		t.Fatal("original not preserved")
	}
	rc11Call(t, a, drives, "POST", "trash-restore", root, map[string]any{"source": localLocation{Drive: root}, "id": items[0].ID}, 200)
	if b, _ := os.ReadFile(src); string(b) != "verified original" {
		t.Fatal("restoration failed")
	}
}

func TestRC11WindowsDirectoryTrash(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows directory rename implementation")
	}
	root := t.TempDir()
	transfer := filepath.Join(root, "transfer")
	os.Mkdir(transfer, 0700)
	a := &app{root: transfer, shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	tree := filepath.Join(root, "tree")
	os.MkdirAll(filepath.Join(tree, "empty"), 0700)
	os.WriteFile(filepath.Join(tree, "file.txt"), []byte("keep"), 0600)
	rc11Call(t, a, drives, "POST", "trash-put", root, map[string]any{"source": localLocation{Drive: root, Path: "tree"}, "expected": rc11Entry(t, tree)}, 200)
	w := rc11Call(t, a, drives, "GET", "trash-list", root, nil, 200)
	var items []trashItem
	json.Unmarshal(w.Body.Bytes(), &items)
	if len(items) != 1 {
		t.Fatal(w.Body.String())
	}
	rc11Call(t, a, drives, "POST", "trash-restore", root, map[string]any{"source": localLocation{Drive: root}, "id": items[0].ID}, 200)
	if b, _ := os.ReadFile(filepath.Join(tree, "file.txt")); string(b) != "keep" {
		t.Fatal("directory content lost")
	}
	if st, e := os.Stat(filepath.Join(tree, "empty")); e != nil || !st.IsDir() {
		t.Fatal("empty directory lost")
	}
}
