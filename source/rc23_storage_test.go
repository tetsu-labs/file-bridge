package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRC23InsufficientSpace(t *testing.T) {
	base := os.Getenv("IFB_SMALL_FS")
	if base == "" {
		t.Skip("set IFB_SMALL_FS to an isolated small filesystem")
	}
	root, e := os.MkdirTemp(base, "ifb-rc23-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(root)
	free, ok := availableBytes(root)
	if !ok || free >= uint64(maxUpload) {
		t.Skip("requires known free space below upload limit")
	}
	original := []byte("existing file must survive")
	if e = os.WriteFile(filepath.Join(root, "keep.bin"), original, 0600); e != nil {
		t.Fatal(e)
	}
	a := &app{root: root}
	w := httptest.NewRecorder()
	a.resumable(w, httptest.NewRequest("POST", fmt.Sprintf("/api/resume?name=keep.bin&op=status&size=%d&sha256=%x", free+1, sha256.Sum256(nil)), nil))
	if w.Code != 507 {
		t.Fatalf("expected 507, got %d: %s", w.Code, w.Body.String())
	}
	got, e := os.ReadFile(filepath.Join(root, "keep.bin"))
	if e != nil || !bytes.Equal(got, original) {
		t.Fatalf("existing file changed: %v", e)
	}
	entries, e := os.ReadDir(root)
	if e != nil || len(entries) != 1 {
		t.Fatalf("unexpected staged data: %v %v", entries, e)
	}
}
func TestRC23CorruptedResumeNeverPublished(t *testing.T) {
	root := t.TempDir()
	a := &app{root: root}
	data := []byte("original payload")
	digest := sha256.Sum256(data)
	base := fmt.Sprintf("/api/resume?name=payload.bin&size=%d&sha256=%x", len(data), digest)
	call := func(op string, body []byte, code int) {
		t.Helper()
		w := httptest.NewRecorder()
		a.resumable(w, httptest.NewRequest("POST", base+"&op="+op, bytes.NewReader(body)))
		if w.Code != code {
			t.Fatalf("%s: %d %s", op, w.Code, w.Body.String())
		}
	}
	call(fmt.Sprintf("chunk&offset=0&chunkHash=%x", digest), data, 200)
	entries, e := os.ReadDir(root)
	if e != nil || len(entries) != 1 {
		t.Fatalf("staging: %v %v", entries, e)
	}
	bad := append([]byte(nil), data...)
	bad[0] ^= 1
	if e = os.WriteFile(filepath.Join(root, entries[0].Name()), bad, 0600); e != nil {
		t.Fatal(e)
	}
	a = &app{root: root}
	call("finish", nil, 422)
	if _, e = os.Stat(filepath.Join(root, "payload.bin")); !os.IsNotExist(e) {
		t.Fatalf("corrupt file published: %v", e)
	}
	call("discard", nil, 200)
	call(fmt.Sprintf("chunk&offset=0&chunkHash=%x", digest), data, 200)
	call("finish", nil, 200)
	got, e := os.ReadFile(filepath.Join(root, "payload.bin"))
	if e != nil || !bytes.Equal(got, data) {
		t.Fatalf("retry failed: %v", e)
	}
}
