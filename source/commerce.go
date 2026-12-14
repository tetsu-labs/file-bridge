package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

func squareJPEG(src string, out io.Writer, edge, quality int) error {
	f, e := os.Open(src)
	if e != nil {
		return e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > maxThumbBytes {
		return fmt.Errorf("画像容量上限超過")
	}
	cfg, _, e := image.DecodeConfig(f)
	if e != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxPixels/cfg.Height {
		return fmt.Errorf("非対応画像または画素数上限超過")
	}
	if _, e = f.Seek(0, 0); e != nil {
		return e
	}
	im, _, e := image.Decode(f)
	if e != nil {
		return e
	}
	b := im.Bounds()
	w, h := b.Dx(), b.Dy()
	limit := edge * 9 / 10
	dw, dh := w, h
	if max(w, h) > limit {
		if w >= h {
			dw = limit
			dh = max(1, h*limit/w)
		} else {
			dh = limit
			dw = max(1, w*limit/h)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, edge, edge))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			r, g, bl, a := im.At(b.Min.X+x*w/dw, b.Min.Y+y*h/dh).RGBA()
			dst.SetRGBA((edge-dw)/2+x, (edge-dh)/2+y, color.RGBA{uint8((r + 65535 - a) >> 8), uint8((g + 65535 - a) >> 8), uint8((bl + 65535 - a) >> 8), 255})
		}
	}
	return jpeg.Encode(out, dst, &jpeg.Options{Quality: quality})
}

var dateRE = regexp.MustCompile(`(20[0-9]{2})[年/.-]([0-9]{1,2})[月/.-]([0-9]{1,2})日?`)
var totalRE = regexp.MustCompile(`(?i)(?:合計|お買上計|総額|grand\s*total|^\s*total)\s*[:：]?\s*[¥￥]?\s*([0-9][0-9,]*)\s*(?:円|$)`)

func receiptCandidates(s string) (string, string) {
	s = strings.Map(func(r rune) rune {
		if r >= '０' && r <= '９' {
			return r - '０' + '0'
		}
		return r
	}, s)
	dates := map[string]bool{}
	amounts := map[string]bool{}
	for _, m := range dateRE.FindAllStringSubmatch(s, -1) {
		v := strings.Join(m[1:], "-")
		if t, e := time.Parse("2006-1-2", v); e == nil {
			dates[t.Format("2006-01-02")] = true
		}
	}
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, "小計") || strings.Contains(strings.ToLower(l), "subtotal") {
			continue
		}
		for _, m := range totalRE.FindAllStringSubmatch(l, -1) {
			amounts[strings.ReplaceAll(m[1], ",", "")] = true
		}
	}
	one := func(m map[string]bool) string {
		if len(m) != 1 {
			return ""
		}
		for k := range m {
			return k
		}
		return ""
	}
	return one(dates), one(amounts)
}
func ocrStem(s string) string {
	for _, l := range strings.Split(s, "\n") {
		var b strings.Builder
		for _, r := range strings.TrimSpace(l) {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
				if b.Len()+len(string(r)) > 72 {
					break
				}
				b.WriteRune(r)
			} else if r == ' ' && b.Len() > 0 {
				b.WriteByte('_')
			}
		}
		if b.Len() > 0 {
			return "OCR_" + b.String()
		}
	}
	return ""
}
func csvSafe(s string) string {
	if strings.HasPrefix(strings.TrimSpace(s), "=") || strings.HasPrefix(strings.TrimSpace(s), "+") || strings.HasPrefix(strings.TrimSpace(s), "-") || strings.HasPrefix(strings.TrimSpace(s), "@") || strings.HasPrefix(s, "\t") || strings.HasPrefix(s, "\r") {
		return "'" + s
	}
	return s
}
func publishCommerce(dir, name string, fn func(io.Writer) error) (string, error) {
	n, e := availableName(dir, name)
	if e != nil {
		return "", e
	}
	f, e := os.OpenFile(filepath.Join(dir, n), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return "", e
	}
	e = fn(f)
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e != nil {
		os.Remove(filepath.Join(dir, n))
		return "", e
	}
	return n, nil
}
func (a *app) commerceAPI(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Op      string   `json:"op"`
		Paths   []string `json:"paths"`
		Edge    int      `json:"edge"`
		Quality int      `json:"quality"`
		Lang    string   `json:"lang"`
	}
	if r.Method != "POST" || decode(w, r, &in) != nil || len(in.Paths) < 1 || len(in.Paths) > 50 {
		fail(w, 400, "1〜50件を指定")
		return
	}
	if in.Op != "square" && in.Op != "receipt" && in.Op != "ocr-name" {
		fail(w, 400, "非対応操作")
		return
	}
	if in.Op == "square" && (in.Edge < 256 || in.Edge > 2048 || in.Quality < 1 || in.Quality > 100) {
		fail(w, 400, "画像設定が不正")
		return
	}
	if in.Op != "square" && in.Lang != "eng" && in.Lang != "jpn" && in.Lang != "jpn+eng" {
		fail(w, 400, "言語が不正")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中")
		return
	}
	root := a.rootPath()
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	rows := []map[string]any{}
	records := [][]string{{"source", "date_candidate", "amount_candidate", "status"}}
	reportDir := ""
	for _, rel := range in.Paths {
		if ctx.Err() != nil {
			break
		}
		row := map[string]any{"path": rel}
		rows = append(rows, row)
		p, e := resolve(root, rel)
		if e != nil || rel == "" {
			row["error"] = "無効パス"
			continue
		}
		st, e := os.Lstat(p)
		if e != nil || !st.Mode().IsRegular() || st.Size() > maxThumbBytes {
			row["error"] = "通常画像・64MiB以下のみ"
			continue
		}
		c := checkFile(p, st.Name())
		if c.State != "match" || (c.Detected != "image/jpeg" && c.Detected != "image/png") {
			row["error"] = "JPEG・PNGのみ"
			continue
		}
		dir := filepath.Dir(p)
		base := strings.TrimSuffix(st.Name(), filepath.Ext(p))
		var n string
		if in.Op == "square" {
			n, e = publishCommerce(dir, base+"_EC.jpg", func(out io.Writer) error { return squareJPEG(p, out, in.Edge, in.Quality) })
		} else {
			tmp, err := os.MkdirTemp(dir, ".ifb-upload-")
			if err != nil {
				row["error"] = err.Error()
				continue
			}
			err = runEngine(ctx, tmp, "tesseract", p, "ocr", "-l", in.Lang)
			var text []byte
			if err == nil {
				text, err = os.ReadFile(filepath.Join(tmp, "ocr.txt"))
			}
			os.RemoveAll(tmp)
			if err != nil {
				row["error"] = err.Error()
				continue
			}
			if in.Op == "receipt" {
				d, v := receiptCandidates(string(text))
				records = append(records, []string{csvSafe(rel), d, v, "要確認"})
				if reportDir == "" {
					reportDir = dir
				}
				row["date"] = d
				row["amount"] = v
				continue
			}
			stem := ocrStem(string(text))
			if stem == "" {
				row["error"] = "文字候補なし"
				continue
			}
			n, e = publishCommerce(dir, stem+filepath.Ext(p), func(out io.Writer) error {
				f, e := os.Open(p)
				if e != nil {
					return e
				}
				defer f.Close()
				_, e = io.Copy(out, f)
				return e
			})
		}
		if e != nil {
			row["error"] = e.Error()
			continue
		}
		row["output"] = n
		if s, e := os.Stat(filepath.Join(dir, n)); e == nil {
			row["before"] = st.Size()
			row["after"] = s.Size()
		}
	}
	result := map[string]any{"rows": rows}
	if reportDir != "" {
		n, e := publishCommerce(reportDir, "receipts_review.csv", func(out io.Writer) error {
			if _, e := io.WriteString(out, "\ufeff"); e != nil {
				return e
			}
			cw := csv.NewWriter(out)
			cw.WriteAll(records)
			return cw.Error()
		})
		if e != nil {
			result["report_error"] = e.Error()
		} else {
			result["report"] = n
		}
	}
	reply(w, 200, result)
}
