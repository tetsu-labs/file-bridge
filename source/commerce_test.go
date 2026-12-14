package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestCommerceSquare(t *testing.T) {
	p := filepath.Join(t.TempDir(), "input.png")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	im := image.NewRGBA(image.Rect(0, 0, 320, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 320; x++ {
			im.Set(x, y, color.RGBA{200, 0, 0, 255})
		}
	}
	if e = png.Encode(f, im); e != nil {
		t.Fatal(e)
	}
	f.Close()
	orig, _ := os.ReadFile(p)
	var b bytes.Buffer
	if e = squareJPEG(p, &b, 256, 95); e != nil {
		t.Fatal(e)
	}
	out, e := jpeg.Decode(&b)
	if e != nil || out.Bounds().Dx() != 256 || out.Bounds().Dy() != 256 {
		t.Fatal("size", e)
	}
	r, g, bl, _ := out.At(0, 0).RGBA()
	if r < 65000 || g < 65000 || bl < 65000 {
		t.Fatal("not white")
	}
	r, g, _, _ = out.At(128, 128).RGBA()
	if r < 40000 || g > 2000 {
		t.Fatal("center")
	}
	after, _ := os.ReadFile(p)
	if !bytes.Equal(orig, after) {
		t.Fatal("original changed")
	}
}
func TestReceiptCandidates(t *testing.T) {
	d, a := receiptCandidates("2026年12月9日\n小計 1000\n合計 ￥1,100円")
	if d != "2026-12-09" || a != "1100" {
		t.Fatal(d, a)
	}
	d, a = receiptCandidates("2026/2/30\n合計 100\n合計 200")
	if d != "" || a != "" {
		t.Fatal(d, a)
	}
	if csvSafe("=1+1") != "'=1+1" || ocrStem("../店名: ABC") != "OCR_店名_ABC" {
		t.Fatal("sanitizing")
	}
}
