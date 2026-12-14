package main

import (
	"net"
	"net/http/httptest"
	"reflect"
	"sync"
	"testing"
)

func TestConnectionDiscovery(t *testing.T) {
	a := &app{port: "8765", hosts: lanHosts("8765", []net.IP{net.ParseIP("192.168.1.5"), net.ParseIP("169.254.2.3"), net.ParseIP("8.8.8.8"), net.ParseIP("127.0.0.2"), net.ParseIP("fd00::1")})}
	want := []string{"http://192.168.1.5:8765", "http://169.254.2.3:8765"}
	if !reflect.DeepEqual(a.connectionURLs(), want) {
		t.Fatal(a.connectionURLs())
	}
	old := a.hostSnapshot()
	a.hostsMu.Lock()
	a.hosts = lanHosts(a.port, []net.IP{net.ParseIP("192.168.1.6")})
	a.hostsMu.Unlock()
	if !old["192.168.1.5:8765"] || a.hostSnapshot()["192.168.1.5:8765"] {
		t.Fatal("stale map")
	}
	r := httptest.NewRequest("GET", "http://192.168.1.5:8765/", nil)
	r.RemoteAddr = "192.168.1.9:1234"
	if a.guard(httptest.NewRecorder(), r) {
		t.Fatal("stale host accepted")
	}
	r.Host = "192.168.1.6:8765"
	if !a.guard(httptest.NewRecorder(), r) {
		t.Fatal("new host rejected")
	}
	r.Host = "attacker.local:8765"
	if a.guard(httptest.NewRecorder(), r) {
		t.Fatal("untrusted host accepted")
	}
}
func TestConnectionConcurrentSnapshots(t *testing.T) {
	a := &app{port: "8765", hosts: lanHosts("8765", nil)}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				a.connectionURLs()
			}
		}()
	}
	for i := 0; i < 100; i++ {
		a.hostsMu.Lock()
		a.hosts = lanHosts(a.port, nil)
		a.hostsMu.Unlock()
	}
	wg.Wait()
}
