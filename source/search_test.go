package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRecursiveSearch(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "sub"), 0700)
	os.WriteFile(filepath.Join(root, "sub", "A.JPG"), []byte("1234"), 0600)
	os.WriteFile(filepath.Join(root, "x.txt"), []byte("x"), 0600)
	other := t.TempDir()
	os.WriteFile(filepath.Join(other, "secret.jpg"), []byte("secret"), 0600)
	os.Symlink(other, filepath.Join(root, "link"))
	a := &app{root: root, shares: map[string]share{"ro": {Root: other, ReadOnly: true}}}
	call := func(q string, want int) searchResult {
		w := httptest.NewRecorder()
		a.searchAPI(w, httptest.NewRequest("GET", "/api/search?"+q, nil))
		if w.Code != want {
			t.Fatalf("%s %d %s", q, w.Code, w.Body.String())
		}
		var out searchResult
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	r := call("ext=jpg&min=4&max=4", 200)
	if len(r.Hits) != 1 || r.Hits[0].Path != "sub/A.JPG" {
		t.Fatalf("%+v", r)
	}
	if len(call("kind=dir", 200).Hits) != 1 {
		t.Fatal("dir")
	}
	if len(call("share=ro&ext=jpg", 200).Hits) != 1 {
		t.Fatal("share")
	}
	if len(call("after=2099-01-01T00:00:00Z", 200).Hits) != 0 {
		t.Fatal("date")
	}
	call("path=../", 404)
	call("share=missing", 404)
	call("min=5&max=2", 400)
}
