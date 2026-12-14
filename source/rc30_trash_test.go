package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rc30Item(t *testing.T, root string) (trashItem, string) {
	t.Helper()
	base := filepath.Join(root, trashDir)
	ds, e := os.ReadDir(base)
	if e != nil || len(ds) != 1 {
		t.Fatalf("trash: %v %v", ds, e)
	}
	m, e := trashRead(base, ds[0].Name())
	if e != nil {
		t.Fatal(e)
	}
	return m, filepath.Join(base, m.ID, "data")
}
func rc30Restore(a *app, id string) int {
	w := httptest.NewRecorder()
	a.trashAPI(w, httptest.NewRequest("POST", "/api/trash", strings.NewReader(`{"id":"`+id+`"}`)))
	return w.Code
}
func rc30Write(t *testing.T, p, s string) {
	t.Helper()
	if e := os.WriteFile(p, []byte(s), 0600); e != nil {
		t.Fatal(e)
	}
}
func rc30Read(t *testing.T, p, s string) {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil || string(b) != s {
		t.Fatalf("%s: %q %v", p, b, e)
	}
}

func TestRC30ModifiedTrashTree(t *testing.T) {
	root := t.TempDir()
	tree := filepath.Join(root, "tree")
	if e := os.Mkdir(tree, 0700); e != nil {
		t.Fatal(e)
	}
	rc30Write(t, filepath.Join(tree, "note.txt"), "original")
	if e := trashPut(root, tree); e != nil {
		t.Fatal(e)
	}
	m, data := rc30Item(t, root)
	a := &app{root: root}
	outside := filepath.Join(t.TempDir(), "outside.txt")
	rc30Write(t, outside, "outside")
	link := filepath.Join(data, "link")
	if e := os.Symlink(outside, link); e != nil {
		t.Skip(e)
	}
	if got := rc30Restore(a, m.ID); got != 409 {
		t.Fatalf("unsafe tree restored: %d", got)
	}
	rc30Read(t, filepath.Join(data, "note.txt"), "original")
	rc30Read(t, outside, "outside")
	if _, e := os.Lstat(tree); !os.IsNotExist(e) {
		t.Fatal("unexpected destination", e)
	}
	if e := os.Remove(link); e != nil {
		t.Fatal(e)
	}
	if got := rc30Restore(a, m.ID); got != 200 {
		t.Fatalf("retry: %d", got)
	}
	rc30Read(t, filepath.Join(tree, "note.txt"), "original")
}
func TestRC30ReservedTrashTree(t *testing.T) {
	root := t.TempDir()
	tree := filepath.Join(root, "tree")
	if e := os.Mkdir(tree, 0700); e != nil {
		t.Fatal(e)
	}
	rc30Write(t, filepath.Join(tree, "original.txt"), "keep")
	if e := trashPut(root, tree); e != nil {
		t.Fatal(e)
	}
	m, data := rc30Item(t, root)
	a := &app{root: root}
	rc30Write(t, filepath.Join(data, ".ifb-upload-reserved"), "internal")
	if got := rc30Restore(a, m.ID); got != 409 {
		t.Fatalf("reserved state restored: %d", got)
	}
	rc30Read(t, filepath.Join(data, "original.txt"), "keep")
	rc30Read(t, filepath.Join(data, ".ifb-upload-reserved"), "internal")
}
func TestRC30MetadataPaths(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "note.txt")
	rc30Write(t, p, "original")
	if e := trashPut(root, p); e != nil {
		t.Fatal(e)
	}
	m, data := rc30Item(t, root)
	a := &app{root: root}
	for _, path := range []string{"../note.txt", "/note.txt", "folder//note.txt", ".ifb-trash/note.txt", "folder\\note.txt", "CON", ""} {
		t.Run(path, func(t *testing.T) {
			bad := m
			bad.Path = path
			raw, _ := json.Marshal(bad)
			rc30Write(t, filepath.Join(filepath.Dir(data), "meta.json"), string(raw))
			if _, e := trashRead(filepath.Join(root, trashDir), m.ID); e == nil {
				t.Fatal("invalid metadata accepted")
			}
			if got := rc30Restore(a, m.ID); got == 200 {
				t.Fatal("invalid path restored")
			}
			rc30Read(t, data, "original")
		})
	}
	raw, _ := json.Marshal(m)
	rc30Write(t, filepath.Join(filepath.Dir(data), "meta.json"), string(raw))
	if got := rc30Restore(a, m.ID); got != 200 {
		t.Fatal(got)
	}
	rc30Read(t, p, "original")
}
func TestRC30MissingParentAndCollision(t *testing.T) {
	root := t.TempDir()
	parent := filepath.Join(root, "folder")
	if e := os.Mkdir(parent, 0700); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(parent, "note.txt")
	rc30Write(t, p, "original")
	if e := trashPut(root, p); e != nil {
		t.Fatal(e)
	}
	m, data := rc30Item(t, root)
	a := &app{root: root}
	if e := os.Remove(parent); e != nil {
		t.Fatal(e)
	}
	if got := rc30Restore(a, m.ID); got != 409 {
		t.Fatal(got)
	}
	rc30Read(t, data, "original")
	if e := os.Mkdir(parent, 0700); e != nil {
		t.Fatal(e)
	}
	rc30Write(t, p, "collision")
	if got := rc30Restore(a, m.ID); got != 409 {
		t.Fatal(got)
	}
	rc30Read(t, p, "collision")
	rc30Read(t, data, "original")
	if e := os.Remove(p); e != nil {
		t.Fatal(e)
	}
	if got := rc30Restore(a, m.ID); got != 200 {
		t.Fatal(got)
	}
	rc30Read(t, p, "original")
}
func TestRC30CancelledValidation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data")
	rc30Write(t, p, "original")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := validateTrashData(ctx, p); e == nil {
		t.Fatal("cancel ignored")
	}
	rc30Read(t, p, "original")
}
