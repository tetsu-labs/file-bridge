package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRC2ConcurrentChunk(t *testing.T) {
	root := t.TempDir()
	a := &app{root: root}
	data := "hello"
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(data)))
	url := "/api/resume?name=test.txt&size=5&sha256=" + hash + "&op=chunk&offset=0&chunkHash=" + hash
	var wg sync.WaitGroup
	codes := make(chan int, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			a.resumable(w, httptest.NewRequest("POST", url, strings.NewReader(data)))
			codes <- w.Code
		}()
	}
	wg.Wait()
	close(codes)
	ok := 0
	for c := range codes {
		if c == 200 {
			ok++
		} else if c != 409 {
			t.Fatal(c)
		}
	}
	if ok != 1 {
		t.Fatal(ok)
	}
	w := httptest.NewRecorder()
	a.resumable(w, httptest.NewRequest("POST", "/api/resume?name=test.txt&size=5&sha256="+hash+"&op=finish", nil))
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	b, e := os.ReadFile(filepath.Join(root, "test.txt"))
	if e != nil || string(b) != data {
		t.Fatal(e, string(b))
	}
	a.chunkRequests.Store(4)
	w = httptest.NewRecorder()
	a.resumable(w, httptest.NewRequest("POST", url, strings.NewReader(data)))
	if w.Code != 429 || a.chunkRequests.Load() != 4 {
		t.Fatal(w.Code)
	}
}
func TestRC2UsageSingleResponse(t *testing.T) {
	a := &app{root: t.TempDir(), hosts: map[string]bool{"localhost": true}, sessions: map[string]time.Time{"test": time.Now().Add(time.Hour)}}
	r := httptest.NewRequest("GET", "http://localhost/api/usage", nil)
	r.RemoteAddr = "127.0.0.1:1234"
	r.Header.Set("Cookie", cookieName+"=test")
	w := httptest.NewRecorder()
	a.serve(w, r)
	if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
		t.Fatal(w.Code, w.Body.String())
	}
}
