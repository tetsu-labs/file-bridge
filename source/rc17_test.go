package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRC17NegotiatedResume(t *testing.T) {
	root := t.TempDir()
	data := bytes.Repeat([]byte{42}, maxChunkSize+123)
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	base := "/api/resume?name=large.bin&size=" + fmt.Sprint(len(data)) + "&sha256=" + digest
	a := &app{root: root}
	call := func(op string, b []byte, code int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		a.resumable(w, httptest.NewRequest("POST", base+"&op="+op, bytes.NewReader(b)))
		if w.Code != code {
			t.Fatalf("%d: %s", w.Code, w.Body.String())
		}
		var v map[string]any
		if e := json.Unmarshal(w.Body.Bytes(), &v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	if call("status", nil, 200)["maxChunkBytes"] != float64(maxChunkSize) {
		t.Fatal("negotiation")
	}
	chunk := func(offset int, b []byte, code int) {
		call(fmt.Sprintf("chunk&offset=%d&chunkHash=%x", offset, sha256.Sum256(b)), b, code)
	}
	chunk(0, data[:maxChunkSize+1], 400)
	chunk(0, data[:maxChunkSize], 200)
	a = &app{root: root}
	if call("status", nil, 200)["offset"] != float64(maxChunkSize) {
		t.Fatal("resume")
	}
	chunk(0, data[:maxChunkSize], 409)
	chunk(maxChunkSize, data[maxChunkSize:], 200)
	call("finish", nil, 200)
	got, e := os.ReadFile(filepath.Join(root, "large.bin"))
	if e != nil || !bytes.Equal(data, got) {
		t.Fatal("integrity", e)
	}
	if call("status&skip=1", nil, 200)["skipped"] != true {
		t.Fatal("dedup")
	}
}
