package main

import (
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"time"
)

// QR Model 2 version 3, error correction M, byte mode, mask 0.
// 44 data and 26 Reed-Solomon codewords; sufficient for IPv4 pairing URLs.
func qrPNG(w io.Writer, payload string) error {
	if len(payload) > 42 {
		return errors.New("QR payload too long")
	}
	bits := make([]bool, 0, 352)
	add := func(v, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, v>>i&1 != 0)
		}
	}
	add(4, 4)
	add(len(payload), 8)
	for _, b := range []byte(payload) {
		add(int(b), 8)
	}
	for i := 0; i < 4 && len(bits) < 352; i++ {
		bits = append(bits, false)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	data := make([]byte, 0, 70)
	for i := 0; i < len(bits); i += 8 {
		var b byte
		for j := 0; j < 8; j++ {
			b <<= 1
			if bits[i+j] {
				b |= 1
			}
		}
		data = append(data, b)
	}
	for i := 0; len(data) < 44; i++ {
		if i%2 == 0 {
			data = append(data, 0xec)
		} else {
			data = append(data, 0x11)
		}
	}
	// Polynomial arithmetic in GF(256), primitive polynomial 0x11d.
	mul := func(a, b byte) byte {
		var p byte
		for b != 0 {
			if b&1 != 0 {
				p ^= a
			}
			hi := a & 0x80
			a <<= 1
			if hi != 0 {
				a ^= 0x1d
			}
			b >>= 1
		}
		return p
	}
	gen := []byte{1}
	root := byte(1)
	for i := 0; i < 26; i++ {
		next := make([]byte, len(gen)+1)
		for j, v := range gen {
			next[j] ^= v
			next[j+1] ^= mul(v, root)
		}
		gen = next
		root = mul(root, 2)
	}
	work := append(append([]byte{}, data...), make([]byte, 26)...)
	for i := 0; i < 44; i++ {
		f := work[i]
		for j, g := range gen {
			work[i+j] ^= mul(f, g)
		}
	}
	data = append(data, work[44:]...)
	const n = 29
	var m [n][n]int8 // 0 unset, 1 white, 2 black
	put := func(r, c int, d bool) {
		if r >= 0 && r < n && c >= 0 && c < n {
			m[r][c] = 1
			if d {
				m[r][c] = 2
			}
		}
	}
	for _, p := range [][2]int{{0, 0}, {0, n - 7}, {n - 7, 0}} {
		for r := -1; r <= 7; r++ {
			for c := -1; c <= 7; c++ {
				dark := (r >= 0 && r <= 6 && (c == 0 || c == 6)) || (c >= 0 && c <= 6 && (r == 0 || r == 6)) || (r >= 2 && r <= 4 && c >= 2 && c <= 4)
				put(p[0]+r, p[1]+c, dark)
			}
		}
	}
	for r := -2; r <= 2; r++ {
		for c := -2; c <= 2; c++ {
			put(22+r, 22+c, r == -2 || r == 2 || c == -2 || c == 2 || (r == 0 && c == 0))
		}
	}
	for i := 8; i < n-8; i++ {
		if m[i][6] == 0 {
			put(i, 6, i%2 == 0)
		}
		if m[6][i] == 0 {
			put(6, i, i%2 == 0)
		}
	}
	// Format bits for M/mask 0 = BCH(0) XOR 0x5412.
	for i := 0; i < 15; i++ {
		d := 0x5412>>i&1 != 0
		switch {
		case i < 6:
			put(i, 8, d)
		case i < 8:
			put(i+1, 8, d)
		default:
			put(n-15+i, 8, d)
		}
		switch {
		case i < 8:
			put(8, n-1-i, d)
		case i == 8:
			put(8, 7, d)
		default:
			put(8, 14-i, d)
		}
	}
	put(n-8, 8, true)
	k := 0
	up := true
	for c := n - 1; c > 0; c -= 2 {
		if c == 6 {
			c--
		}
		for i := 0; i < n; i++ {
			r := i
			if up {
				r = n - 1 - i
			}
			for j := c; j >= c-1; j-- {
				if m[r][j] != 0 {
					continue
				}
				d := k < len(data)*8 && (data[k/8]>>(7-k%8)&1 != 0)
				if (r+j)%2 == 0 {
					d = !d
				}
				put(r, j, d)
				k++
			}
		}
		up = !up
	}
	const scale = 8
	const border = 4
	side := (n + 2*border) * scale
	img := image.NewGray(image.Rect(0, 0, side, side))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if m[r][c] == 2 {
				for y := (r + border) * scale; y < (r+border+1)*scale; y++ {
					for x := (c + border) * scale; x < (c+border+1)*scale; x++ {
						img.SetGray(x, y, color.Gray{Y: 0})
					}
				}
			}
		}
	}
	return png.Encode(w, img)
}

func (a *app) pairingQR(w http.ResponseWriter, r *http.Request) {
	if !ipOf(r).IsLoopback() {
		fail(w, 403, "QRコードはWindows側でのみ表示できます")
		return
	}
	u := r.URL.Query().Get("url")
	// Only approved IPv4 LAN addresses, never arbitrary data or loopback.
	ok := false
	for h := range a.hostSnapshot() {
		if u == a.baseScheme()+"://"+h && h != "127.0.0.1:"+a.port && h != "localhost:"+a.port {
			ok = true
			break
		}
	}
	if !ok {
		fail(w, 400, "接続先が不正です")
		return
	}
	a.mu.RLock()
	code, expiry := a.code, a.codeExpires
	a.mu.RUnlock()
	if !expiry.IsZero() && !time.Now().Before(expiry) {
		fail(w, 410, "接続コードの期限切れです")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	if err := qrPNG(w, u+"#"+code); err != nil {
		return
	}
}
