package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFolderDedup(t *testing.T) {
	root := t.TempDir()
	shared := t.TempDir()
	a := &app{root: root, shares: map[string]share{"rw": {"rw", shared, false}, "ro": {"ro", shared, true}}}
	base := url.Values{"name": {"資料.txt"}, "size": {"5"}, "sha256": {fmt.Sprintf("%x", sha256.Sum256([]byte("hello")))}, "subdir": {"写真/2026/12"}, "skip": {"1"}}
	call := func(op, body string, want int, extra map[string]string) map[string]any {
		t.Helper()
		q := url.Values{}
		for k, v := range base {
			q[k] = v
		}
		q.Set("op", op)
		for k, v := range extra {
			q.Set(k, v)
		}
		w := httptest.NewRecorder()
		a.resumable(w, httptest.NewRequest("POST", "/api/resume?"+q.Encode(), strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s: %d %s", op, w.Code, w.Body.String())
		}
		m := map[string]any{}
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	chunk := func(body string, offset string) {
		call("chunk", body, 200, map[string]string{"offset": offset, "chunkHash": fmt.Sprintf("%x", sha256.Sum256([]byte(body)))})
	}
	dest := filepath.Join(root, "写真", "2026", "12", "資料.txt")
	call("status", "", 200, nil)
	chunk("he", "0")
	if v := call("status", "", 200, nil); v["offset"] != float64(2) {
		t.Fatal(v)
	}
	chunk("llo", "2")
	call("finish", "", 200, nil)
	if b, e := os.ReadFile(dest); e != nil || string(b) != "hello" {
		t.Fatal(e, string(b))
	}
	if v := call("status", "", 200, nil); v["skipped"] != true || v["offset"] != float64(5) {
		t.Fatal(v)
	}
	if len(a.history) != 1 || a.history[0].Path != "写真/2026/12" {
		t.Fatal(a.history)
	}
	// Same size but different content must not skip and must not overwrite.
	if err := os.WriteFile(dest, []byte("world"), 0600); err != nil {
		t.Fatal(err)
	}
	if v := call("status", "", 200, nil); v["skipped"] == true {
		t.Fatal(v)
	}
	chunk("hello", "0")
	v := call("finish", "", 200, nil)
	if v["name"] != "資料 (1).txt" {
		t.Fatal(v)
	}
	if b, _ := os.ReadFile(dest); string(b) != "world" {
		t.Fatal("overwritten")
	}
	// A matching file appears between status and finish: avoid duplicate at commit.
	call("status", "", 200, nil)
	chunk("hello", "0")
	if err := os.WriteFile(dest, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	if v := call("finish", "", 200, nil); v["skipped"] != true {
		t.Fatal(v)
	}
	// Invalid path components are rejected before any directory creation.
	for _, sub := range []string{"new/../escape", "/absolute", "new/CON", "new/a\\b", "new/.ifb-upload-x", "new//a"} {
		call("status", "", 400, map[string]string{"subdir": sub})
	}
	if _, e := os.Stat(filepath.Join(root, "new")); !os.IsNotExist(e) {
		t.Fatal("invalid path created directories")
	}
	call("status", "", 403, map[string]string{"share": "ro"})
	if _, e := os.Stat(filepath.Join(shared, "写真")); !os.IsNotExist(e) {
		t.Fatal("readonly modified")
	}
	call("status", "", 200, map[string]string{"share": "rw"})
	if _, e := os.Stat(filepath.Join(shared, "写真", "2026", "12")); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(shared, filepath.Join(root, "link")); e == nil {
		call("status", "", 400, map[string]string{"subdir": "link/escape"})
	}
}
