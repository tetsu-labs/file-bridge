package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSearchSnapshot(t *testing.T) {
	root := t.TempDir()
	other := t.TempDir()
	put := func(dir, n string) {
		t.Helper()
		if e := os.WriteFile(filepath.Join(dir, n), []byte("123"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	put(root, "a.txt")
	put(root, "b.jpg")
	put(other, "secret.txt")
	a := &app{root: root, shares: map[string]share{"other": {Root: other}}}
	call := func(q string) searchResult {
		t.Helper()
		w := httptest.NewRecorder()
		a.searchAPI(w, httptest.NewRequest("GET", "/api/search?"+q, nil))
		var r searchResult
		if e := json.Unmarshal(w.Body.Bytes(), &r); e != nil || w.Code != 200 {
			t.Fatalf("%d %s %v", w.Code, w.Body.String(), e)
		}
		return r
	}
	if r := call("ext=txt"); r.Cached || len(r.Hits) != 1 {
		t.Fatal(r)
	}
	if r := call("ext=jpg"); !r.Cached || len(r.Hits) != 1 {
		t.Fatal(r)
	}
	if e := os.Remove(filepath.Join(root, "a.txt")); e != nil {
		t.Fatal(e)
	}
	put(root, "new.txt")
	if r := call("ext=txt"); !r.Cached || len(r.Hits) != 0 {
		t.Fatal(r)
	}
	if r := call("ext=txt&fresh=1"); r.Cached || len(r.Hits) != 1 || r.Hits[0].Name != "new.txt" {
		t.Fatal(r)
	}
	if e := os.WriteFile(filepath.Join(root, "new.txt"), []byte("longer"), 0600); e != nil {
		t.Fatal(e)
	}
	if r := call("ext=txt"); !r.Cached || len(r.Hits) != 1 || r.Hits[0].Size != 6 {
		t.Fatal(r)
	}
	a.searchMu.Lock()
	a.searchCache.created = time.Now().Add(-searchTTL)
	a.searchMu.Unlock()
	if r := call("ext=txt"); r.Cached || len(r.Hits) != 1 {
		t.Fatal(r)
	}
	if r := call("share=other&ext=txt"); r.Cached || len(r.Hits) != 1 || r.Hits[0].Name != "secret.txt" {
		t.Fatal(r)
	}
	if r := call("ext=txt"); r.Cached || len(r.Hits) != 1 || r.Hits[0].Name != "new.txt" {
		t.Fatal(r)
	}
}
