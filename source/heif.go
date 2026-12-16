package main

import (
	"context"
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func isHEIF(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	return ext == ".heic" || ext == ".heif"
}

// Require a complete ftyp box with a recognized HEIF brand (major or compatible).
func heifHeader(b []byte) bool {
	if len(b) < 16 || string(b[4:8]) != "ftyp" {
		return false
	}
	n := int(binary.BigEndian.Uint32(b[:4]))
	if n < 16 || n > len(b) || n%4 != 0 {
		return false
	}
	for i := 8; i+4 <= n; i += 4 {
		if i == 12 {
			continue
		}
		switch string(b[i : i+4]) {
		case "heic", "heix", "hevc", "hevx", "mif1", "msf1", "heim", "heis", "hevm", "hevs":
			return true
		}
	}
	return false
}
func heifEngine() string {
	for _, n := range []string{"heif-dec", "heif-convert"} {
		if _, e := engine(n); e == nil {
			return n
		}
	}
	return ""
}

// Caller owns a decoding slot. Stage bytes under a fixed filename, never pass a
// client-controlled path or flags to the decoder. Keep libheif security limits on.
func decodeHEIF(ctx context.Context, f *os.File) (image.Image, error) {
	name := heifEngine()
	if name == "" {
		return nil, fmt.Errorf("HEICデコーダー未導入 (heif-dec / heif-convert)")
	}
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > maxThumbBytes {
		return nil, fmt.Errorf("画像容量上限超過")
	}
	b := make([]byte, 512)
	n, _ := f.ReadAt(b, 0)
	if !heifHeader(b[:n]) {
		return nil, fmt.Errorf("HEIFヘッダーが不正です")
	}
	tmp, e := os.MkdirTemp("", "ifb-heif-")
	if e != nil {
		return nil, e
	}
	defer os.RemoveAll(tmp)
	in, e := os.OpenFile(filepath.Join(tmp, "input.heic"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return nil, e
	}
	n64, e := io.Copy(in, io.NewSectionReader(f, 0, maxThumbBytes+1))
	ce := in.Close()
	if e != nil {
		return nil, e
	}
	if ce != nil {
		return nil, ce
	}
	if n64 != st.Size() || n64 > maxThumbBytes {
		return nil, fmt.Errorf("画像容量が変化しました")
	}
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	if e = runEngine(ctx, tmp, name, "input.heic", "output.png"); e != nil {
		return nil, e
	}
	// Refuse image collections rather than accidentally selecting an auxiliary frame.
	files, e := os.ReadDir(tmp)
	if e != nil || len(files) != 2 {
		return nil, fmt.Errorf("複数画像を含むHEIFは非対応です")
	}
	p := filepath.Join(tmp, "output.png")
	st, e = os.Lstat(p)
	if e != nil || !st.Mode().IsRegular() || st.Size() > 256<<20 {
		return nil, fmt.Errorf("デコード結果が不正または容量上限超過")
	}
	out, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer out.Close()
	cfg, format, e := image.DecodeConfig(out)
	if e != nil || format != "png" || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxPixels/cfg.Height {
		return nil, fmt.Errorf("画像の画素数上限超過または不正な出力")
	}
	if _, e = out.Seek(0, io.SeekStart); e != nil {
		return nil, e
	}
	im, _, e := image.Decode(out)
	return im, e
}
