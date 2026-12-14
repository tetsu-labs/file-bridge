package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLocalSendReceive(t *testing.T) {
	a := &lsReceiver{root: t.TempDir(), pin: "123456", slots: make(chan struct{}, 2)}
	call := func(path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "http://localhost/api/localsend/v2/"+path, strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:1234"
		w := httptest.NewRecorder()
		a.ServeHTTP(w, r)
		return w
	}
	manifest := func(name string) string {
		return fmt.Sprintf(`{"files":{"f":{"id":"f","fileName":%q,"size":3,"sha256":"%x"}}}`, name, sha256.Sum256([]byte("abc")))
	}
	if w := call("prepare-upload", manifest("a.txt")); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := call("prepare-upload?pin=123456", manifest("../a.txt")); w.Code != 400 {
		t.Fatal(w.Code)
	}
	prepare := func() string {
		w := call("prepare-upload?pin=123456", manifest("a.txt"))
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		var v struct {
			Session string            `json:"sessionId"`
			Files   map[string]string `json:"files"`
		}
		if json.Unmarshal(w.Body.Bytes(), &v) != nil {
			t.Fatal("json")
		}
		return "upload?" + url.Values{"sessionId": {v.Session}, "fileId": {"f"}, "token": {v.Files["f"]}}.Encode()
	}
	p := prepare()
	if w := call(p+"x", "abc"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := call(p, "bad"); w.Code != 422 {
		t.Fatal(w.Code)
	}
	if w := call(p, "abc"); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	b, e := os.ReadFile(filepath.Join(a.root, "a.txt"))
	if e != nil || string(b) != "abc" {
		t.Fatal(e, string(b))
	}
	if w := call(p, "abc"); w.Code != 403 {
		t.Fatal(w.Code)
	}
	p = prepare()
	if w := call(p, "abc"); w.Code != 500 {
		t.Fatal(w.Code)
	}
}
