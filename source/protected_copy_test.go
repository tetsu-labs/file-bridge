package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRC3ProtectedCopy(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	dst := filepath.Join(root, "dst")
	data := bytes.Repeat([]byte("abc"), 100000)
	if e := os.WriteFile(src, data, 0600); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := protectedCopy(ctx, src, dst); e == nil {
		t.Fatal("cancel accepted")
	}
	if _, e := os.Stat(dst); !os.IsNotExist(e) {
		t.Fatal("partial published")
	}
	if e := os.WriteFile(dst, []byte("existing"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := protectedCopy(context.Background(), src, dst); e == nil {
		t.Fatal("clobber accepted")
	}
	b, _ := os.ReadFile(dst)
	if string(b) != "existing" {
		t.Fatal("destination overwritten")
	}
	os.Remove(dst)
	if e := protectedMove(context.Background(), root, src, dst); e != nil {
		t.Fatal(e)
	}
	b, _ = os.ReadFile(dst)
	if !bytes.Equal(b, data) {
		t.Fatal("bad copy")
	}
	if _, e := os.Stat(src); !os.IsNotExist(e) {
		t.Fatal("source not moved")
	}
	entries, e := os.ReadDir(filepath.Join(root, trashDir))
	if e != nil || len(entries) != 1 {
		t.Fatal("missing recoverable source", e)
	}
	b, _ = os.ReadFile(filepath.Join(root, trashDir, entries[0].Name(), "data"))
	if !bytes.Equal(b, data) {
		t.Fatal("bad trash copy")
	}
}
func TestRC3DirectoryFallback(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "src")
	dst := filepath.Join(t.TempDir(), "dst")
	os.MkdirAll(filepath.Join(src, "empty"), 0700)
	os.WriteFile(filepath.Join(src, "a"), []byte("test"), 0600)
	if e := protectedDirectoryMove(context.Background(), root, src, dst); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dst, "a"))
	if e != nil || string(b) != "test" {
		t.Fatal("bad copy")
	}
	if _, e = os.Stat(filepath.Join(dst, "empty")); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(src); !os.IsNotExist(e) {
		t.Fatal("source not moved")
	}
}
func TestRC3NoSpace(t *testing.T) {
	if _, ok := availableBytes(t.TempDir()); ok {
		if checkSpace(t.TempDir(), int64(^uint64(0)>>1)) == nil {
			t.Fatal("impossible size accepted")
		}
	}
}

func TestRC3ActualCrossVolume(t *testing.T) {
	base := os.Getenv("IFB_TEST_OTHER_FS")
	if base == "" {
		t.Skip("set IFB_TEST_OTHER_FS to a different filesystem")
	}
	root := t.TempDir()
	other, e := os.MkdirTemp(base, "ifb-rc3-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(other)
	src := filepath.Join(root, "folder")
	if e = os.Mkdir(src, 0700); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(src, "a.txt"), []byte("cross-volume"), 0600); e != nil {
		t.Fatal(e)
	}
	probe := filepath.Join(root, "probe")
	os.Mkdir(probe, 0700)
	if e = os.Rename(probe, filepath.Join(other, "probe")); !crossDevice(e) {
		t.Fatalf("expected cross-device error, got %v", e)
	}
	a := &app{root: root, shares: map[string]share{"other": {Root: other}}}
	w := httptest.NewRecorder()
	a.sharesAPI(w, httptest.NewRequest("POST", "/api/shares?op=move&path=folder", strings.NewReader(`{"dest":"other","path":""}`)))
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	b, e := os.ReadFile(filepath.Join(other, "folder", "a.txt"))
	if e != nil || string(b) != "cross-volume" {
		t.Fatal("destination mismatch", e)
	}
	if _, e = os.Stat(src); !os.IsNotExist(e) {
		t.Fatal("source remains")
	}
	items, e := os.ReadDir(filepath.Join(root, trashDir))
	if e != nil || len(items) != 1 {
		t.Fatal("trash missing", e)
	}
	b, e = os.ReadFile(filepath.Join(root, trashDir, items[0].Name(), "data", "a.txt"))
	if e != nil || string(b) != "cross-volume" {
		t.Fatal("recovery mismatch", e)
	}
}
