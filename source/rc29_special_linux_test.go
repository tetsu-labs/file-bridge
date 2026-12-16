//go:build linux

package main

import (
	"net/http/httptest"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestRC29SpecialFileRejectedWithoutBlocking(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "pipe")
	if e := syscall.Mkfifo(p, 0600); e != nil {
		t.Fatal(e)
	}
	a := &app{root: root, shares: map[string]share{"test": {"test", root, true}}}
	for _, path := range []string{"/api/download?path=pipe", "/api/shares?op=download&share=test&path=pipe"} {
		done := make(chan int, 1)
		go func() {
			r := httptest.NewRequest("GET", path, nil)
			w := httptest.NewRecorder()
			if r.URL.Path == "/api/download" {
				a.download(w, r)
			} else {
				a.sharesAPI(w, r)
			}
			done <- w.Code
		}()
		select {
		case code := <-done:
			if code != 404 {
				t.Fatal(path, code)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("special file blocked handler", path)
		}
	}
	if _, e := resolve(root, "pipe"); e == nil {
		t.Fatal("special file resolved")
	}
}
