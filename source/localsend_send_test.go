package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLSSendRoundTrip(t *testing.T) {
	a := &lsReceiver{root: t.TempDir(), pin: "123456", slots: make(chan struct{}, 2)}
	s := httptest.NewServer(a)
	defer s.Close()
	dest := strings.TrimPrefix(s.URL, "http://")
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	q := filepath.Join(dir, "empty.txt")
	os.WriteFile(p, []byte("hello"), 0600)
	os.WriteFile(q, nil, 0600)
	if e := lsSend(dest, "123456", []string{p, q}); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(a.root, "a.txt"))
	if e != nil || string(b) != "hello" {
		t.Fatal(e, string(b))
	}
	st, e := os.Stat(filepath.Join(a.root, "empty.txt"))
	if e != nil || st.Size() != 0 {
		t.Fatal(e)
	}
	if e := lsSend(dest, "000000", []string{p}); e == nil {
		t.Fatal("bad pin accepted")
	}
	if e := lsSend("8.8.8.8:53317", "", []string{p}); e == nil {
		t.Fatal("public destination accepted")
	}
}
