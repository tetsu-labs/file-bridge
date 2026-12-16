package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestRC16ThumbnailCache(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(t.TempDir(), "folder.txt")
	p := filepath.Join(root, "test.jpg")
	write := func(c color.RGBA) {
		t.Helper()
		im := image.NewRGBA(image.Rect(0, 0, 1200, 600))
		for y := 0; y < 600; y++ {
			for x := 0; x < 1200; x++ {
				im.SetRGBA(x, y, c)
			}
		}
		f, e := os.Create(p)
		if e != nil {
			t.Fatal(e)
		}
		if e = jpeg.Encode(f, im, nil); e != nil {
			t.Fatal(e)
		}
		f.Close()
	}
	write(color.RGBA{255, 0, 0, 255})
	a := &app{root: root, cfg: cfg}
	get := func(a *app, edge string) []byte {
		t.Helper()
		w := httptest.NewRecorder()
		a.media(w, httptest.NewRequest("GET", "/api/thumbnail?path=test.jpg&edge="+edge, nil), true)
		if w.Code != 200 {
			t.Fatal(w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	t0 := time.Now()
	b := get(a, "256")
	cold := time.Since(t0)
	st, _ := os.Stat(p)
	cp := a.thumbPath(p, st, 256)
	if !bytes.Equal(cachedThumb(cp), b) {
		t.Fatal("cache absent")
	}
	t0 = time.Now()
	b2 := get(&app{root: root, cfg: cfg}, "256")
	warm := time.Since(t0)
	if !bytes.Equal(b, b2) {
		t.Fatal("cache mismatch")
	}
	t.Logf("cold=%v warm=%v JPEG=%d bytes", cold, warm, len(b))
	for _, edge := range []string{"256", "512"} {
		b := get(a, edge)
		c, e := jpeg.DecodeConfig(bytes.NewReader(b))
		if e != nil || edge == "256" && (c.Width != 256 || c.Height != 128) || edge == "512" && (c.Width != 512 || c.Height != 256) {
			t.Fatalf("%s: %+v %v", edge, c, e)
		}
	}
	write(color.RGBA{0, 0, 255, 255})
	now := time.Now().Add(time.Second)
	os.Chtimes(p, now, now)
	if bytes.Equal(b, get(a, "256")) {
		t.Fatal("stale thumbnail")
	}
	os.Remove(p)
	w := httptest.NewRecorder()
	a.media(w, httptest.NewRequest("GET", "/api/thumbnail?path=test.jpg", nil), true)
	if w.Code != 404 {
		t.Fatal("deleted file cache exposed", w.Code)
	}
}
func TestRC16VideoThumbnail(t *testing.T) {
	ff, e := exec.LookPath("ffmpeg")
	if e != nil {
		t.Skip("ffmpeg not installed")
	}
	root := t.TempDir()
	p := filepath.Join(root, "video.mp4")
	c := exec.Command(ff, "-v", "error", "-f", "lavfi", "-i", "color=c=blue:s=320x180:d=1", "-c:v", "libx264", "-threads", "1", "-movflags", "+faststart", p)
	if b, e := c.CombinedOutput(); e != nil {
		t.Fatalf("fixture: %v %s", e, b)
	}
	a := &app{root: root, cfg: filepath.Join(t.TempDir(), "folder.txt")}
	w := httptest.NewRecorder()
	a.media(w, httptest.NewRequest("GET", "/api/thumbnail?path=video.mp4", nil), true)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	im, e := jpeg.DecodeConfig(w.Body)
	if e != nil || im.Width != 256 || im.Height != 144 {
		t.Fatalf("%+v %v", im, e)
	}
	r := httptest.NewRequest("GET", "/api/preview?path=video.mp4", nil)
	r.Header.Set("Range", "bytes=0-99")
	w = httptest.NewRecorder()
	a.media(w, r, false)
	if w.Code != 206 || w.Body.Len() != 100 {
		t.Fatal("range", w.Code, w.Body.Len())
	}
}
func TestRC16CacheExpiry(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "old.jpg")
	var b bytes.Buffer
	jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil)
	storeThumb(p, b.Bytes())
	old := time.Now().Add(-8 * 24 * time.Hour)
	os.Chtimes(p, old, old)
	if cachedThumb(p) != nil {
		t.Fatal("expired")
	}
	storeThumb(filepath.Join(dir, "new.jpg"), b.Bytes())
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("expired cache not removed", e)
	}
}
