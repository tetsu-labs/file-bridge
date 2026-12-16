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

func TestRC23cGuardBlocksAcrossRestart(t *testing.T) {
	root := t.TempDir()
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte("hello")))
	key := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", "x.txt", 5, digest)))
	stage := filepath.Join(root, fmt.Sprintf(".ifb-upload-resume-%x", key))
	guard := stage + ".guard"
	if err := createResumeGuard(guard); err != nil {
		t.Fatal(err)
	}
	// Simulate a crash after a complete but uncommitted write; even a correct
	// digest must not permit publication until explicit discard.
	if err := os.WriteFile(stage, []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	call := func(op, extra, body string, want int) {
		a := &app{root: root}
		r := httptest.NewRequest("POST", "/api/resume?name=x.txt&size=5&sha256="+digest+"&op="+op+extra, strings.NewReader(body))
		w := httptest.NewRecorder()
		a.resumable(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d %s", op, w.Code, w.Body.String())
		}
	}
	call("status", "", "", 409)
	call("chunk", "&offset=0&chunkHash="+digest, "hello", 409)
	call("finish", "", "", 409)
	if _, err := os.Stat(filepath.Join(root, "x.txt")); !os.IsNotExist(err) {
		t.Fatal("published uncertain stage")
	}
	call("discard", "", "", 200)
	call("status", "", "", 200)
	call("chunk", "&offset=0&chunkHash="+digest, "hello", 200)
	if _, err := os.Stat(guard); !os.IsNotExist(err) {
		t.Fatal("guard not cleared")
	}
	call("finish", "", "", 200)
	b, err := os.ReadFile(filepath.Join(root, "x.txt"))
	if err != nil || string(b) != "hello" {
		t.Fatal("bad output", err)
	}
}
func TestRC23cGuardExclusive(t *testing.T) {
	p := filepath.Join(t.TempDir(), "guard")
	if err := createResumeGuard(p); err != nil {
		t.Fatal(err)
	}
	if err := createResumeGuard(p); err == nil {
		t.Fatal("guard overwritten")
	}
	if err := clearResumeGuard(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
	if err := clearResumeGuard(p); err == nil {
		t.Fatal("removed foreign directory")
	}
}
