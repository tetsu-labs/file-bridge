package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDualPaneOperations(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	ext := filepath.Join(base, "ext")
	ro := filepath.Join(base, "ro")
	for _, p := range []string{root, ext, ro} {
		if e := os.Mkdir(p, 0700); e != nil {
			t.Fatal(e)
		}
	}
	a := &app{root: root, shares: map[string]share{"ext": {Name: "ext", Root: ext}, "ro": {Name: "ro", Root: ro, ReadOnly: true}}}
	call := func(method, url, body string, want int) {
		r := httptest.NewRequest(method, url, strings.NewReader(body))
		w := httptest.NewRecorder()
		a.sharesAPI(w, r)
		if w.Code != want {
			t.Fatalf("%s got %d %s", url, w.Code, w.Body.String())
		}
	}
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("test"), 0600)
	call("GET", "/api/shares?op=list", "", 200)
	call("POST", "/api/shares?op=mkdir", `{"name":"sub"}`, 200)
	call("POST", "/api/shares?op=copy&path=a.txt", `{"dest":"ext","path":""}`, 200)
	call("POST", "/api/shares?op=move&share=ext&path=a.txt", `{"dest":"","path":"sub"}`, 200)
	call("POST", "/api/shares?op=rename&path=sub/a.txt", `{"name":"b.txt"}`, 200)
	b, e := os.ReadFile(filepath.Join(root, "sub", "b.txt"))
	if e != nil || string(b) != "test" {
		t.Fatal("data mismatch")
	}
	call("POST", "/api/shares?op=copy&path=a.txt", `{"dest":"ro","path":""}`, 403)
	call("POST", "/api/shares?op=mkdir&share=ro", `{"name":"no"}`, 403)
	call("POST", "/api/shares?op=rename&path=sub/b.txt", `{"name":"../bad"}`, 400)
	call("POST", "/api/shares?op=delete&path=sub/b.txt", `{}`, 200)
}
