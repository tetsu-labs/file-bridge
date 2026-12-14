package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

func TestRC33InvalidUTF8Name(t *testing.T) {
	for _, name := range []string{string([]byte{0xff}) + ".txt", "a\xc0\xaf.txt", "\xed\xa0\x80.txt"} {
		if validName(name) {
			t.Errorf("accepted invalid UTF-8: %q", name)
		}
	}
	if !validName("日本語-😀.txt") {
		t.Fatal("valid Unicode rejected")
	}
}

func FuzzRC33ValidName(f *testing.F) {
	for _, s := range []string{"a.txt", "日本語-😀.txt", "..", "CON.txt", "LPT¹", "a/b", "a\\b", ".ifb-upload-x", "a\x00b", "a\xff", "a.", "a ", ""} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if !validName(s) {
			return
		}
		if !utf8.ValidString(s) || len(s) > 240 || s == "" || s == "." || s == ".." || strings.ContainsAny(s, `/\:<>"|?*`) || strings.HasSuffix(s, ".") || strings.HasSuffix(s, " ") || strings.HasPrefix(strings.ToLower(s), ".ifb-upload-") || filepath.Base(s) != s || filepath.IsAbs(s) {
			t.Fatalf("unsafe accepted name: %q", s)
		}
	})
}

func TestRC33ConcurrentResume(t *testing.T) {
	root := t.TempDir()
	a := &app{root: root}
	original := []byte("original must survive")
	if err := os.WriteFile(filepath.Join(root, "same.bin"), original, 0600); err != nil {
		t.Fatal(err)
	}
	payloads := [][]byte{[]byte("first payload"), []byte("second payload")}
	call := func(data []byte, op string) *httptest.ResponseRecorder {
		h := fmt.Sprintf("%x", sha256.Sum256(data))
		q := url.Values{"name": {"same.bin"}, "size": {fmt.Sprint(len(data))}, "sha256": {h}, "op": {op}}
		var body []byte
		if op == "chunk" {
			q.Set("offset", "0")
			q.Set("chunkHash", h)
			body = data
		}
		w := httptest.NewRecorder()
		a.resumable(w, httptest.NewRequest("POST", "/api/resume?"+q.Encode(), bytes.NewReader(body)))
		return w
	}
	// Two duplicate chunk requests for each of two different transfers. Exactly
	// one of each pair may advance the offset; neither may overwrite the original.
	var wg sync.WaitGroup
	start := make(chan struct{})
	var results [2][2]*httptest.ResponseRecorder
	for i := range payloads {
		for j := 0; j < 2; j++ {
			wg.Add(1)
			go func(i, j int) { defer wg.Done(); <-start; results[i][j] = call(payloads[i], "chunk") }(i, j)
		}
	}
	close(start)
	wg.Wait()
	for i, pair := range results {
		ok, conflict := 0, 0
		for _, w := range pair {
			switch w.Code {
			case 200:
				ok++
			case 409:
				conflict++
			default:
				t.Fatalf("chunk %d: %d %s", i, w.Code, w.Body.String())
			}
		}
		if ok != 1 || conflict != 1 {
			t.Fatalf("chunk %d: %d success %d conflict", i, ok, conflict)
		}
	}
	var finishes [2]*httptest.ResponseRecorder
	start = make(chan struct{})
	for i := range payloads {
		wg.Add(1)
		go func(i int) { defer wg.Done(); <-start; finishes[i] = call(payloads[i], "finish") }(i)
	}
	close(start)
	wg.Wait()
	names := map[string]bool{"same.bin": true}
	for i, w := range finishes {
		if w.Code != 200 {
			t.Fatalf("finish %d: %d %s", i, w.Code, w.Body.String())
		}
		var result struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if !validName(result.Name) || names[result.Name] {
			t.Fatalf("duplicate or invalid publication: %q", result.Name)
		}
		names[result.Name] = true
		got, err := os.ReadFile(filepath.Join(root, result.Name))
		if err != nil || !bytes.Equal(got, payloads[i]) {
			t.Fatalf("payload %d mismatch: %v", i, err)
		}
	}
	got, err := os.ReadFile(filepath.Join(root, "same.bin"))
	if err != nil || !bytes.Equal(got, original) {
		t.Fatalf("original changed: %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 3 {
		t.Fatalf("unexpected entries: %v %v", entries, err)
	}
}
