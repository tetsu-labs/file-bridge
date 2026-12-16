package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUsage(t *testing.T) {
	root := t.TempDir()
	os.Mkdir(filepath.Join(root, "sub"), 0700)
	os.WriteFile(filepath.Join(root, "sub", "a.jpg"), []byte("1234"), 0600)
	os.WriteFile(filepath.Join(root, "b.mp4"), []byte("123456"), 0600)
	other := t.TempDir()
	os.WriteFile(filepath.Join(other, "private"), []byte("secret"), 0600)
	os.Symlink(other, filepath.Join(root, "link"))
	a := &app{root: root, shares: map[string]share{"ro": {Root: other, ReadOnly: true}}}
	call := func(q string, status int) usageResult {
		w := httptest.NewRecorder()
		a.usageAPI(w, httptest.NewRequest("GET", "/api/usage?"+q, nil))
		if w.Code != status {
			t.Fatalf("%s: %d %s", q, w.Code, w.Body.String())
		}
		var v usageResult
		if status == 200 {
			if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
				t.Fatal(e)
			}
		}
		return v
	}
	v := call("", 200)
	if v.Bytes != 10 || v.Files != 2 || len(v.Children) != 2 || v.Largest[0].Path != "b.mp4" || v.Types["画像"] != 4 || v.Types["動画"] != 6 {
		t.Fatalf("%+v", v)
	}
	if call("path=sub", 200).Bytes != 4 || call("share=ro", 200).Bytes != 6 {
		t.Fatal("scope")
	}
	call("path=../", 404)
	call("share=missing", 404)
	call("path=b.mp4", 400)
}
