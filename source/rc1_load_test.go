package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Explicit opt-in: creates 100,000 temporary files, never touches user files.
func TestRC1LargeTree(t *testing.T) {
	if os.Getenv("IFB_LOAD_TEST") != "1" {
		t.Skip("set IFB_LOAD_TEST=1")
	}
	root := t.TempDir()
	// 100 directories + 99,900 files = 100,000 entries.
	for d := 0; d < 100; d++ {
		dir := filepath.Join(root, fmt.Sprintf("dir%03d", d))
		if e := os.Mkdir(dir, 0700); e != nil {
			t.Fatal(e)
		}
		for i := 0; i < 999; i++ {
			if e := os.WriteFile(filepath.Join(dir, fmt.Sprintf("file%03d.txt", i)), []byte("test"), 0600); e != nil {
				t.Fatal(e)
			}
		}
	}
	a := &app{root: root}
	w := httptest.NewRecorder()
	start := time.Now()
	a.searchAPI(w, httptest.NewRequest("GET", "/api/search?name=nonexistent", nil))
	elapsed := time.Since(start)
	var s searchResult
	if e := json.Unmarshal(w.Body.Bytes(), &s); e != nil || w.Code != 200 || s.Scanned != 100000 || len(s.Hits) != 0 || s.Limited || s.Skipped != 0 {
		t.Fatalf("search: %d %+v %v", w.Code, s, e)
	}
	t.Logf("search: %d entries in %s", s.Scanned, elapsed)
	w = httptest.NewRecorder()
	start = time.Now()
	a.searchAPI(w, httptest.NewRequest("GET", "/api/search?name=also-nonexistent", nil))
	elapsed = time.Since(start)
	if e := json.Unmarshal(w.Body.Bytes(), &s); e != nil || w.Code != 200 || !s.Cached || s.Scanned != 100000 || len(s.Hits) != 0 || s.Limited {
		t.Fatalf("cached search: %d %+v %v", w.Code, s, e)
	}
	t.Logf("cached search: %d entries in %s", s.Scanned, elapsed)

	w = httptest.NewRecorder()
	start = time.Now()
	a.usageAPI(w, httptest.NewRequest("GET", "/api/usage", nil))
	elapsed = time.Since(start)
	var u usageResult
	if e := json.Unmarshal(w.Body.Bytes(), &u); e != nil || w.Code != 200 || u.Scanned != 100000 || u.Files != 99900 || u.Bytes != 399600 || u.Limited || u.Skipped != 0 {
		t.Fatalf("usage: %d scanned=%d files=%d bytes=%d limited=%v skipped=%d err=%v", w.Code, u.Scanned, u.Files, u.Bytes, u.Limited, u.Skipped, e)
	}
	t.Logf("usage: %d entries in %s", u.Scanned, elapsed)
}
