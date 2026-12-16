package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestPrivacyCheck(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "fake.jpg")
	os.WriteFile(p, []byte("MZfake"), 0600)
	if c := checkFile(p, "fake.jpg"); c.State != "warning" {
		t.Fatal(c)
	}
	if c := checkFile(p, "fake.txt"); c.State != "warning" {
		t.Fatal(c)
	}
	os.WriteFile(p, []byte("%PDF-1.7\n"), 0600)
	if c := checkFile(p, "test.pdf"); c.State != "match" {
		t.Fatal(c)
	}
}
func TestPrivacyJPEG(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "in.jpg")
	var b bytes.Buffer
	jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 10, 8)), nil)
	raw := b.Bytes()
	meta := []byte("Exif\x00\x00GPS_SECRET_TEST")
	input := append([]byte{}, raw[:2]...)
	input = append(input, 0xff, 0xe1, 0, byte(len(meta)+2))
	input = append(input, meta...)
	input = append(input, raw[2:]...)
	os.WriteFile(p, input, 0600)
	out := filepath.Join(d, "out.jpg")
	if e := recipeJPEG(p, out, recipeConfig{Edge: 50000000, Quality: 95}); e != nil {
		t.Fatal(e)
	}
	got, _ := os.ReadFile(out)
	if bytes.Contains(got, meta) {
		t.Fatal("metadata retained")
	}
	cfg, e := jpeg.DecodeConfig(bytes.NewReader(got))
	if e != nil || cfg.Width != 10 || cfg.Height != 8 {
		t.Fatal(cfg, e)
	}
	original, _ := os.ReadFile(p)
	if !bytes.Equal(original, input) {
		t.Fatal("original changed")
	}
}
