package main

import (
	"archive/zip"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDirectoryArchiveOperations(t *testing.T) {
	root := t.TempDir()
	ext := t.TempDir()
	a := &app{root: root, shares: map[string]share{"ext": {Root: ext}}}
	os.MkdirAll(filepath.Join(root, "folder", "empty"), 0700)
	os.WriteFile(filepath.Join(root, "folder", "a.txt"), []byte("original"), 0600)
	call := func(handler func(w http.ResponseWriter, r *http.Request), method, url, body string, want int) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		handler(w, httptest.NewRequest(method, url, strings.NewReader(body)))
		if w.Code != want {
			t.Fatalf("%s %d %s", url, w.Code, w.Body.String())
		}
		return w
	}
	_ = call
	call(a.sharesAPI, "POST", "/api/shares?op=copy&path=folder", `{"dest":"ext","path":""}`, 200)
	b, e := os.ReadFile(filepath.Join(ext, "folder", "a.txt"))
	if e != nil || string(b) != "original" {
		t.Fatal("copy mismatch")
	}
	if st, e := os.Stat(filepath.Join(ext, "folder", "empty")); e != nil || !st.IsDir() {
		t.Fatal("empty folder lost")
	}
	call(a.sharesAPI, "POST", "/api/shares?op=copy&path=folder", `{"dest":"","path":"folder"}`, 400)
	call(a.sharesAPI, "POST", "/api/shares?op=move&path=folder", `{"dest":"ext","path":""}`, 200)
	if _, e := os.Stat(filepath.Join(root, "folder")); !os.IsNotExist(e) {
		t.Fatal("source remains")
	}
	call(a.sharesAPI, "POST", "/api/shares?op=delete&share=ext&path=folder", `{}`, 200)
	w := call(a.trashAPI, "GET", "/api/trash?share=ext", "", 200)
	var rows []trashItem
	json.Unmarshal(w.Body.Bytes(), &rows)
	if len(rows) != 1 {
		t.Fatal(w.Body.String())
	}
	call(a.trashAPI, "POST", "/api/trash?share=ext", `{"id":"`+rows[0].ID+`"}`, 200)
	makeZip := func(name string, entries map[string]string) {
		f, e := os.Create(filepath.Join(root, name))
		if e != nil {
			t.Fatal(e)
		}
		z := zip.NewWriter(f)
		for n, v := range entries {
			w, e := z.Create(n)
			if e != nil {
				t.Fatal(e)
			}
			w.Write([]byte(v))
		}
		if e = z.Close(); e != nil {
			t.Fatal(e)
		}
		f.Close()
	}
	makeZip("test.zip", map[string]string{"sub/a.txt": "one", "b.txt": "two"})
	makeZip("bad.zip", map[string]string{"../escape": "bad"})
	w = call(a.archiveAPI, "GET", "/api/archive?path=test.zip", "", 200)
	var j struct {
		Version string `json:"version"`
	}
	json.Unmarshal(w.Body.Bytes(), &j)
	call(a.archiveAPI, "POST", "/api/archive?path=test.zip", `{"names":["sub/a.txt"],"version":"`+j.Version+`"}`, 200)
	b, e = os.ReadFile(filepath.Join(root, "test_selected", "sub", "a.txt"))
	if e != nil || string(b) != "one" {
		t.Fatal("extract mismatch")
	}
	if _, e = os.Stat(filepath.Join(root, "test_selected", "b.txt")); !os.IsNotExist(e) {
		t.Fatal("unselected extracted")
	}
	call(a.archiveAPI, "GET", "/api/archive?path=bad.zip", "", 400)
}
