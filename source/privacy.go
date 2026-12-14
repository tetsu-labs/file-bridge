package main

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type fileCheck struct {
	State    string `json:"state"`
	Detected string `json:"detected"`
	Warning  string `json:"warning,omitempty"`
}

func checkFile(p, name string) fileCheck {
	f, e := os.Open(p)
	if e != nil {
		return fileCheck{"unknown", "", "検査できません"}
	}
	defer f.Close()
	b := make([]byte, 512)
	n, _ := f.Read(b)
	b = b[:n]
	detected := strings.Split(http.DetectContentType(b), ";")[0]
	if bytes.HasPrefix(b, []byte("MZ")) {
		detected = "application/x-msdownload"
	}
	if bytes.HasPrefix(b, []byte{0x7f, 'E', 'L', 'F'}) {
		detected = "application/x-elf"
	}
	if heifHeader(b) {
		detected = "image/heif"
	} else if len(b) >= 12 && string(b[4:8]) == "ftyp" {
		switch string(b[8:12]) {
		case "qt  ":
			detected = "video/quicktime"
		case "isom", "iso2", "mp41", "mp42", "avc1", "M4V ":
			detected = "video/mp4"
		}
	}
	ext := strings.ToLower(filepath.Ext(name))
	expected := map[string]string{".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".png": "image/png", ".gif": "image/gif", ".webp": "image/webp", ".pdf": "application/pdf", ".zip": "application/zip", ".heic": "image/heif", ".heif": "image/heif", ".mp4": "video/mp4", ".m4v": "video/mp4", ".mov": "video/quicktime", ".exe": "application/x-msdownload", ".dll": "application/x-msdownload"}[ext]
	if expected != "" && expected != detected && !(ext == ".mov" && detected == "video/mp4") {
		return fileCheck{"warning", detected, "拡張子とファイルヘッダーが一致しません"}
	}
	if (detected == "application/x-msdownload" || detected == "application/x-elf") && expected != detected {
		return fileCheck{"warning", detected, "実行形式の可能性があります"}
	}
	if expected == "" {
		return fileCheck{"unknown", detected, ""}
	}
	return fileCheck{"match", detected, ""}
}
func (a *app) privacyAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		fail(w, 405, "操作不可")
		return
	}
	var in struct {
		Op    string   `json:"op"`
		Paths []string `json:"paths"`
	}
	if decode(w, r, &in) != nil || len(in.Paths) == 0 || len(in.Paths) > 50 || (in.Op != "strip" && in.Op != "check") {
		fail(w, 400, "入力が不正です（最大50件）")
		return
	}
	a.fsMu.Lock()
	defer a.fsMu.Unlock()
	if a.active > 0 {
		fail(w, 409, "転送中です")
		return
	}
	root := a.rootPath()
	results := []map[string]any{}
	for _, rel := range in.Paths {
		row := map[string]any{"path": rel}
		results = append(results, row)
		p, e := resolve(root, rel)
		if e != nil || rel == "" {
			row["error"] = "対象がありません"
			continue
		}
		st, e := os.Lstat(p)
		if e != nil || !st.Mode().IsRegular() {
			row["error"] = "通常ファイルのみ"
			continue
		}
		c := checkFile(p, st.Name())
		row["check"] = c
		if in.Op == "check" {
			continue
		}
		if c.State != "match" || (c.Detected != "image/jpeg" && c.Detected != "image/png" && c.Detected != "image/heif") {
			row["error"] = "JPEG・PNG・HEIC/HEIFのみ対応"
			continue
		}
		name := strings.TrimSuffix(st.Name(), filepath.Ext(st.Name())) + "_private.jpg"
		if !validName(name) {
			row["error"] = "出力名が不正"
			continue
		}
		name, e = availableName(filepath.Dir(p), name)
		if e == nil {
			e = recipeJPEG(p, filepath.Join(filepath.Dir(p), name), recipeConfig{Edge: 50000000, Quality: 95})
		}
		if e != nil {
			row["error"] = fmt.Sprint(e)
			continue
		}
		row["output"] = name
	}
	reply(w, 200, results)
}
