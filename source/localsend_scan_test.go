package main

import (
	"net"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLSScanCandidates(t *testing.T) {
	s := &lsScanSet{peers: map[string]lsCandidate{}, self: "self"}
	v := lsInfo{Alias: "phone", Version: "2.2", Port: 53317, Protocol: "https", Fingerprint: strings.Repeat("a", 64)}
	if !s.add(net.ParseIP("192.168.1.2"), v) || !s.add(net.ParseIP("192.168.1.2"), v) || len(s.peers) != 1 {
		t.Fatal("dedup")
	}
	if s.add(net.ParseIP("8.8.8.8"), v) {
		t.Fatal("public IP")
	}
	v.Fingerprint = "bad"
	if s.add(net.ParseIP("192.168.1.2"), v) {
		t.Fatal("invalid pin")
	}
}
func TestLSScanRegister(t *testing.T) {
	s := &lsScanSet{peers: map[string]lsCandidate{}}
	h := lsScanHandler(s, lsInfo{})
	r := httptest.NewRequest("POST", "/api/localsend/v2/register", strings.NewReader(`{"alias":"test","version":"2.2","port":53317,"protocol":"http","fingerprint":"peer"}`))
	r.RemoteAddr = "192.168.1.9:5555"
	w := httptest.NewRecorder()
	h(w, r)
	if w.Code != 200 || len(s.peers) != 1 {
		t.Fatal(w.Code)
	}
	r = httptest.NewRequest("POST", "/api/localsend/v2/upload", nil)
	w = httptest.NewRecorder()
	h(w, r)
	if w.Code != 404 {
		t.Fatal(w.Code)
	}
}
