package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRC38ShareConfigLimits(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(t.TempDir(), "config")
	path := cfg + ".shares.json"
	a := &app{root: root, cfg: cfg}
	rc30Write(t, path, strings.Repeat(" ", (4<<20)+1))
	if err := a.loadValidatedShares(); err == nil {
		t.Fatal("oversized config accepted")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err := a.loadValidatedShares(); err == nil {
		t.Fatal("directory accepted as config")
	}
	if err := writeShareConfig(path, []byte("{}")); err == nil {
		t.Fatal("directory replaced")
	}
}

func TestRC38ShareConfigReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shares.json")
	rc30Write(t, path, "old")
	if err := writeShareConfig(path, []byte("{}")); err != nil {
		t.Fatal(err)
	}
	rc30Read(t, path, "{}")
}

func TestRC38ShareConfigSymlink(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(t.TempDir(), "config")
	target := filepath.Join(t.TempDir(), "keep")
	rc30Write(t, target, "{}")
	path := cfg + ".shares.json"
	if err := os.Symlink(target, path); err != nil {
		t.Skip(err)
	}
	a := &app{root: root, cfg: cfg}
	if err := a.loadValidatedShares(); err == nil {
		t.Fatal("symlink accepted")
	}
	if err := writeShareConfig(path, []byte("changed")); err == nil {
		t.Fatal("symlink replaced")
	}
	rc30Read(t, target, "{}")
}
