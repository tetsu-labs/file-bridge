package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTrashRestore(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "test.txt")
	os.WriteFile(p, []byte("original"), 0600)
	if e := trashPut(root, p); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("still visible")
	}
	if validName(trashDir) || validName(".IFB-TRASH") {
		t.Fatal("reserved path")
	}
	a := &app{root: root}
	w := httptest.NewRecorder()
	a.trashAPI(w, httptest.NewRequest("GET", "/api/trash", nil))
	var rows []trashItem
	if e := json.Unmarshal(w.Body.Bytes(), &rows); e != nil || len(rows) != 1 {
		t.Fatal(w.Body.String())
	}
	restore := func() int {
		w := httptest.NewRecorder()
		a.trashAPI(w, httptest.NewRequest("POST", "/api/trash", strings.NewReader(`{"id":"`+rows[0].ID+`"}`)))
		return w.Code
	}
	os.WriteFile(p, []byte("new"), 0600)
	if restore() != 409 {
		t.Fatal("overwrote collision")
	}
	os.Remove(p)
	if restore() != 200 {
		t.Fatal("restore failed")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "original" {
		t.Fatal("data changed")
	}
}
func TestCleanupOld(t *testing.T) {
	root := t.TempDir()
	old := filepath.Join(root, ".ifb-upload-resume-"+strings.Repeat("a", 64))
	fresh := filepath.Join(root, ".ifb-upload-resume-"+strings.Repeat("b", 64))
	other := filepath.Join(root, "normal.txt")
	for _, p := range []string{old, fresh, other} {
		os.WriteFile(p, []byte("x"), 0600)
	}
	ts := time.Now().Add(-8 * 24 * time.Hour)
	os.Chtimes(old, ts, ts)
	os.Chtimes(other, ts, ts)
	a := &app{root: root}
	run := func(addr string) int {
		r := httptest.NewRequest("POST", "/api/cleanup", strings.NewReader(`{"path":""}`))
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		a.cleanupAPI(w, r)
		return w.Code
	}
	if run("192.168.1.2:1234") != 403 {
		t.Fatal("remote cleanup allowed")
	}
	if run("127.0.0.1:1234") != 200 {
		t.Fatal("cleanup failed")
	}
	if _, e := os.Stat(old); !os.IsNotExist(e) {
		t.Fatal("old not removed")
	}
	for _, p := range []string{fresh, other} {
		if _, e := os.Stat(p); e != nil {
			t.Fatal(e)
		}
	}
}
