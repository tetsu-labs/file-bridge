package main

import (
	"crypto/tls"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLSTLSRoundTrip(t *testing.T) {
	cert, fp, e := lsCertificate()
	if e != nil {
		t.Fatal(e)
	}
	a := &lsReceiver{root: t.TempDir(), pin: "123456", slots: make(chan struct{}, 2)}
	s := httptest.NewUnstartedServer(a)
	s.TLS = &tls.Config{MinVersion: tls.VersionTLS12, Certificates: []tls.Certificate{cert}}
	s.StartTLS()
	defer s.Close()
	target := strings.TrimPrefix(s.URL, "https://")
	p := filepath.Join(t.TempDir(), "test.txt")
	if e = os.WriteFile(p, []byte("TLS test"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []string{"", strings.Repeat("0", 64)} {
		if e = lsSendMode(target, "123456", []string{p}, false, bad); e == nil {
			t.Fatal("accepted invalid pin")
		}
	}
	if _, e = os.Stat(filepath.Join(a.root, "test.txt")); !os.IsNotExist(e) {
		t.Fatal("unexpected file before authenticated send")
	}
	if e = lsSendMode(target, "123456", []string{p}, false, fp); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(a.root, "test.txt"))
	if e != nil || string(b) != "TLS test" {
		t.Fatal(e, string(b))
	}
}
func TestLSNoDowngrade(t *testing.T) {
	a := &lsReceiver{root: t.TempDir(), pin: "123456", slots: make(chan struct{}, 2)}
	s := httptest.NewServer(a)
	defer s.Close()
	p := filepath.Join(t.TempDir(), "test.txt")
	os.WriteFile(p, []byte("test"), 0600)
	if e := lsSendMode(strings.TrimPrefix(s.URL, "http://"), "123456", []string{p}, false, strings.Repeat("0", 64)); e == nil {
		t.Fatal("downgraded")
	}
}
