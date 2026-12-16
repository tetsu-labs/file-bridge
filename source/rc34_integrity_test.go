package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestRC34TrashContentMismatch(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "note.txt")
	rc30Write(t, p, "original")
	if err := trashPut(root, p); err != nil {
		t.Fatal(err)
	}
	m, data := rc30Item(t, root)
	st, err := os.Stat(data)
	if err != nil {
		t.Fatal(err)
	}
	rc30Write(t, data, "modified")
	if err := os.Chtimes(data, st.ModTime(), st.ModTime()); err != nil {
		t.Fatal(err)
	}
	a := &app{root: root}
	if got := rc30Restore(a, m.ID); got != 409 {
		t.Fatalf("corrupt file restored: %d", got)
	}
	rc30Read(t, data, "modified")
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Fatal("unexpected published file", err)
	}
	rc30Write(t, data, "original")
	if got := rc30Restore(a, m.ID); got != 200 {
		t.Fatal("retry failed", got)
	}
	rc30Read(t, p, "original")
}

func TestRC34TrashTreeMismatch(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "tree")
	if err := os.MkdirAll(filepath.Join(p, "empty"), 0700); err != nil {
		t.Fatal(err)
	}
	rc30Write(t, filepath.Join(p, "note.txt"), "original")
	if err := trashPut(root, p); err != nil {
		t.Fatal(err)
	}
	m, data := rc30Item(t, root)
	a := &app{root: root}
	if err := os.Remove(filepath.Join(data, "empty")); err != nil {
		t.Fatal(err)
	}
	if got := rc30Restore(a, m.ID); got != 409 {
		t.Fatalf("incomplete tree restored: %d", got)
	}
	rc30Read(t, filepath.Join(data, "note.txt"), "original")
	if err := os.Mkdir(filepath.Join(data, "empty"), 0700); err != nil {
		t.Fatal(err)
	}
	if got := rc30Restore(a, m.ID); got != 200 {
		t.Fatal("retry failed", got)
	}
	rc30Read(t, filepath.Join(p, "note.txt"), "original")
}

func TestRC34LocalTrashContentMismatch(t *testing.T) {
	root := t.TempDir()
	transfer := filepath.Join(root, "transfer")
	if err := os.Mkdir(transfer, 0700); err != nil {
		t.Fatal(err)
	}
	a := &app{root: transfer, shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	p := filepath.Join(root, "note.txt")
	rc30Write(t, p, "original")
	st, err := os.Lstat(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.localTrashPut(context.Background(), root, p, st); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, localTrashDir)
	ds, err := os.ReadDir(base)
	if err != nil || len(ds) != 1 {
		t.Fatal(ds, err)
	}
	id := ds[0].Name()
	data := filepath.Join(base, id, "data")
	rc30Write(t, data, "modified")
	body := map[string]any{"source": localLocation{Drive: root}, "id": id}
	rc11Call(t, a, drives, "POST", "trash-restore", root, body, 409)
	rc30Read(t, data, "modified")
	rc30Write(t, data, "original")
	rc11Call(t, a, drives, "POST", "trash-restore", root, body, 200)
	rc30Read(t, p, "original")
}

func TestRC34LegacyTrash(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "legacy.txt")
	rc30Write(t, p, "legacy")
	if err := trashPut(root, p); err != nil {
		t.Fatal(err)
	}
	m, data := rc30Item(t, root)
	meta := filepath.Join(filepath.Dir(data), "meta.json")
	a := &app{root: root}
	m.Integrity = "bad-digest"
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	rc30Write(t, meta, string(raw))
	if got := rc30Restore(a, m.ID); got != 409 {
		t.Fatal("malformed digest accepted", got)
	}
	rc30Read(t, data, "legacy")
	m.Integrity = ""
	m.Version = 0 // Simulate metadata actually written before RC34.
	raw, err = json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	rc30Write(t, meta, string(raw))
	if got := rc30Restore(a, m.ID); got != 200 {
		t.Fatal("legacy restore failed", got)
	}
	rc30Read(t, p, "legacy")
}

func TestRC34DigestCancellation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data")
	rc30Write(t, p, "original")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := trashDigest(ctx, p); err == nil {
		t.Fatal("cancelled digest succeeded")
	}
	rc30Read(t, p, "original")
}
