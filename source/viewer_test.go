package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestViewer(t *testing.T) {
	root := t.TempDir()
	shareRoot := t.TempDir()
	a := &app{root: root, shares: map[string]share{"test": {Root: shareRoot, ReadOnly: true}}}
	os.WriteFile(filepath.Join(shareRoot, "test.html"), []byte("<script>alert(1)</script> 日本語"), 0600)
	os.WriteFile(filepath.Join(root, "bad.txt"), []byte{0, 255}, 0600)
	os.WriteFile(filepath.Join(root, "music.wav"), []byte("RIFF1234WAVEdata"), 0600)
	os.WriteFile(filepath.Join(root, "bad.mp3"), []byte("<html>"), 0600)
	req := func(q string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		a.viewerAPI(w, httptest.NewRequest("GET", "/api/viewer?"+q, nil))
		return w
	}
	w := req("share=test&path=test.html")
	var j map[string]any
	json.Unmarshal(w.Body.Bytes(), &j)
	if w.Code != 200 || !strings.Contains(fmt.Sprint(j["text"]), "<script>") || !strings.Contains(w.Header().Get("Content-Type"), "json") {
		t.Fatal(w.Code, w.Body.String())
	}
	for _, q := range []string{"path=bad.txt", "path=bad.mp3", "path=../test.html", "share=missing&path=test.html"} {
		if req(q).Code < 400 {
			t.Fatal(q)
		}
	}
	w = req("path=music.wav")
	if w.Code != 200 || w.Header().Get("Content-Type") != "audio/wav" {
		t.Fatal(w.Code)
	}
	w = req("share=test&path=test.html&op=info")
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	os.WriteFile(filepath.Join(root, "long.txt"), bytes.Repeat([]byte("a"), textViewLimit+1), 0600)
	w = req("path=long.txt")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"truncated":true`) {
		t.Fatal("limit")
	}
}
func TestPDFViewer(t *testing.T) {
	if _, e := exec.LookPath("pdftoppm"); e != nil {
		t.Skip("Poppler absent")
	}
	root := t.TempDir()
	a := &app{root: root}
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Contents 4 0 R >>", "<< /Length 0 >>\nstream\n\nendstream"}
	offsets := []int{0}
	for i, o := range objects {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 5\n0000000000 65535 f \n")
	for _, o := range offsets[1:] {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", x)
	os.WriteFile(filepath.Join(root, "doc.pdf"), b.Bytes(), 0600)
	w := httptest.NewRecorder()
	a.viewerAPI(w, httptest.NewRequest("GET", "/api/viewer?path=doc.pdf&page=1", nil))
	if w.Code != 200 || !bytes.HasPrefix(w.Body.Bytes(), []byte("\x89PNG")) {
		t.Fatal(w.Code, w.Body.String())
	}
}
