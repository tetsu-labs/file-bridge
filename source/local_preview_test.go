package main

import (
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRC11PreviewPath(t *testing.T) {
	root := t.TempDir()
	transfer := filepath.Join(root, "transfer")
	os.Mkdir(transfer, 0700)
	os.WriteFile(filepath.Join(root, "note.txt"), []byte("hello"), 0600)
	a := &app{root: transfer, shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	for _, c := range []struct {
		ip, path, share string
		ok              bool
	}{{"127.0.0.1:123", "note.txt", "", true}, {"192.168.1.2:123", "note.txt", "", false}, {"127.0.0.1:123", "../note.txt", "", false}, {"127.0.0.1:123", "note.txt", "x", false}} {
		q := url.Values{"drive": {root}, "path": {c.path}, "share": {c.share}}
		r := httptest.NewRequest("GET", "/api/viewer?"+q.Encode(), nil)
		r.RemoteAddr = c.ip
		p, e := a.previewPath(r, drives)
		if (e == nil) != c.ok || c.ok && p != filepath.Join(root, "note.txt") {
			t.Fatalf("%+v: %s %v", c, p, e)
		}
	}
}

func TestRC11LocalViewerAndMedia(t *testing.T) {
	root := t.TempDir()
	transfer := t.TempDir()
	a := &app{root: transfer, shares: map[string]share{}}
	drives := []storageDrive{{Root: root, Kind: "fixed"}}
	os.WriteFile(filepath.Join(root, "test.html"), []byte("<script>alert(1)</script>"), 0600)
	os.WriteFile(filepath.Join(root, "fake.png"), []byte("<html>"), 0600)
	os.WriteFile(filepath.Join(root, "good.gif"), []byte("GIF89a"), 0600)
	for _, c := range []struct {
		path, ip string
		media    bool
		want     int
	}{{"test.html", "127.0.0.1:12", false, 200}, {"test.html", "192.168.0.1:12", false, 403}, {"fake.png", "127.0.0.1:12", true, 415}, {"good.gif", "127.0.0.1:12", true, 200}, {"good.gif", "192.168.0.1:12", true, 403}} {
		r := httptest.NewRequest("GET", "/api/viewer?"+url.Values{"drive": {root}, "path": {c.path}}.Encode(), nil)
		r.RemoteAddr = c.ip
		w := httptest.NewRecorder()
		if c.media {
			a.mediaWithDrives(w, r, false, drives)
		} else {
			a.viewerWithDrives(w, r, drives)
		}
		if w.Code != c.want {
			t.Fatalf("%+v: %d %s", c, w.Code, w.Body.String())
		}
		if c.path == "test.html" && c.want == 200 && !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Fatal("active HTML exposed")
		}
	}
}
