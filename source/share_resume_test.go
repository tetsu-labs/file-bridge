package main

import (
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShareResume(t *testing.T) {
	root := t.TempDir()
	shared := t.TempDir()
	a := &app{root: root, shares: map[string]share{"rw": {"rw", shared, false}, "ro": {"ro", shared, true}}}
	h := fmt.Sprintf("%x", sha256.Sum256([]byte("hello")))
	base := "/api/resume?name=x.txt&size=5&sha256=" + h
	call := func(s, op, extra, body string, want int) {
		r := httptest.NewRequest("POST", base+"&share="+s+"&op="+op+extra, strings.NewReader(body))
		w := httptest.NewRecorder()
		a.resumable(w, r)
		if w.Code != want {
			t.Fatalf("%s %d %s", op, w.Code, w.Body.String())
		}
	}
	call("ro", "status", "", "", 403)
	call("rw", "chunk", "&offset=0&chunkHash="+fmt.Sprintf("%x", sha256.Sum256([]byte("he"))), "he", 200)
	call("rw", "status", "", "", 200)
	call("rw", "chunk", "&offset=2&chunkHash="+fmt.Sprintf("%x", sha256.Sum256([]byte("llo"))), "llo", 200)
	call("rw", "finish", "", "", 200)
	b, e := os.ReadFile(filepath.Join(shared, "x.txt"))
	if e != nil || string(b) != "hello" || len(a.history) != 1 || a.history[0].SHA256 != h {
		t.Fatal("verification failed")
	}
	if _, e = os.Stat(filepath.Join(root, "x.txt")); !os.IsNotExist(e) {
		t.Fatal("wrong destination")
	}
}
