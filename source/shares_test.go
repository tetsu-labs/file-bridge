package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShares(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	src := filepath.Join(base, "src")
	dst := filepath.Join(base, "dst")
	config := filepath.Join(base, "private-config")
	for _, p := range []string{root, src, dst, config} {
		os.Mkdir(p, 0700)
	}
	os.WriteFile(filepath.Join(src, "x.txt"), []byte("hello"), 0600)
	a := &app{root: root, cfg: filepath.Join(config, "cfg"), shares: map[string]share{}}
	call := func(method, url, body string, remote bool, want int) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		if remote {
			r.RemoteAddr = "192.168.1.2:1234"
		}
		w := httptest.NewRecorder()
		a.sharesAPI(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d %s", url, w.Code, w.Body.String())
		}
		return w
	}
	reg := func(name, p string, ro bool) string { b, _ := json.Marshal(share{name, p, ro}); return string(b) }
	call("POST", "/api/shares?op=register", reg("src", src, true), true, 403)
	call("POST", "/api/shares?op=register", reg("src", src, true), false, 200)
	call("POST", "/api/shares?op=register", reg("dst", dst, false), false, 200)
	call("POST", "/api/shares?op=register", reg("over", base, false), false, 400)
	call("POST", "/api/shares?op=register", reg("private", config, false), false, 400)
	w := call("GET", "/api/shares", "", true, 200)
	if strings.Contains(w.Body.String(), src) {
		t.Fatal("path leak")
	}
	call("GET", "/api/shares?op=list&share=src", "", true, 200)
	call("GET", "/api/shares?op=download&share=src&path=../x.txt", "", true, 404)
	call("POST", "/api/shares?op=upload&share=src&name=y.txt", "test", true, 403)
	call("POST", "/api/shares?op=move&share=src&path=x.txt", `{"dest":"dst","path":""}`, true, 403)
	call("POST", "/api/shares?op=copy&share=src&path=x.txt", `{"dest":"dst","path":""}`, true, 200)
	b, _ := os.ReadFile(filepath.Join(dst, "x.txt"))
	if string(b) != "hello" {
		t.Fatal("copy mismatch")
	}
	call("POST", "/api/shares?op=upload&share=dst&name=y.txt", "test", true, 200)
	call("POST", "/api/shares?op=move&share=dst&path=y.txt", `{"dest":"dst","path":""}`, true, 200)
	if _, e := os.Stat(filepath.Join(dst, "y.txt")); !os.IsNotExist(e) {
		t.Fatal("move failed")
	}
	b, e := os.ReadFile(a.cfg + ".shares.json")
	if e != nil {
		t.Fatal(e)
	}
	var saved map[string]share
	if json.Unmarshal(b, &saved) != nil || !saved["src"].ReadOnly {
		t.Fatal("persistence failed")
	}
}
