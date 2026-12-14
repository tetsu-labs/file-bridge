package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVerifiedRange(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "file.txt")
	os.WriteFile(p, []byte("abcdef"), 0600)
	a := &app{root: root}
	r := httptest.NewRequest("HEAD", "/api/download?path=file.txt&verify=1", nil)
	w := httptest.NewRecorder()
	a.download(w, r)
	tag := w.Header().Get("ETag")
	if w.Code != 200 || w.Header().Get("X-IFB-SHA256") != fmt.Sprintf("%x", sha256.Sum256([]byte("abcdef"))) || tag == "" {
		t.Fatal(w.Code, w.Header())
	}
	r = httptest.NewRequest("GET", "/api/download?path=file.txt", nil)
	r.Header.Set("Range", "bytes=3-")
	r.Header.Set("If-Range", tag)
	w = httptest.NewRecorder()
	a.download(w, r)
	if w.Code != 206 || w.Body.String() != "def" {
		t.Fatal(w.Code, w.Body.String())
	}
	os.WriteFile(p, []byte("uvwxyz"), 0600)
	w = httptest.NewRecorder()
	a.download(w, r)
	if w.Code != 200 || w.Body.String() != "uvwxyz" {
		t.Fatal(w.Code, w.Body.String())
	}
}
func TestShareTrash(t *testing.T) {
	root := t.TempDir()
	s := t.TempDir()
	p := filepath.Join(s, "test.txt")
	os.WriteFile(p, []byte("data"), 0600)
	a := &app{root: root, shares: map[string]share{"x": {Name: "x", Root: s}}}
	call := func(method, url, body string, trash bool) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		if trash {
			a.trashAPI(w, r)
		} else {
			a.sharesAPI(w, r)
		}
		return w
	}
	if w := call("POST", "/api/shares?share=x&op=delete&path=test.txt", "{}", false); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var rows []trashItem
	w := call("GET", "/api/trash?share=x", "", true)
	if json.Unmarshal(w.Body.Bytes(), &rows) != nil || len(rows) != 1 {
		t.Fatal(w.Body.String())
	}
	body := `{"id":"` + rows[0].ID + `"}`
	a.shares["x"] = share{Name: "x", Root: s, ReadOnly: true}
	if call("POST", "/api/trash?share=x", body, true).Code != 403 {
		t.Fatal("read only")
	}
	a.shares["x"] = share{Name: "x", Root: s}
	if call("POST", "/api/trash?share=x", body, true).Code != 200 {
		t.Fatal("restore")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "data" {
		t.Fatal("changed")
	}
}
