package main

import (
	"crypto/sha256"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Pause inside the real chunk-write helper after writing only half the bytes.
// The parent kills this subprocess, rather than simulating a crash by returning an error.
type crashChunkFile struct {
	*os.File
	ready string
}

func (f *crashChunkFile) WriteAt(b []byte, off int64) (int, error) {
	n, e := f.File.WriteAt(b[:len(b)/2], off)
	if e != nil {
		return n, e
	}
	if e = f.File.Sync(); e != nil {
		return n, e
	}
	if e = os.WriteFile(f.ready, []byte("partial write"), 0600); e != nil {
		return n, e
	}
	for {
		time.Sleep(time.Second)
	}
}
func TestRC23dKillDuringChunkWrite(t *testing.T) {
	const payload = "prefixabcdefgh"
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(payload)))
	key := sha256.Sum256([]byte(fmt.Sprintf("%s\x00%d\x00%s", "x.txt", len(payload), digest)))
	stageName := fmt.Sprintf(".ifb-upload-resume-%x", key)
	if root := os.Getenv("IFB_RC23D_CRASH_CHILD"); root != "" {
		stage := filepath.Join(root, stageName)
		if e := createResumeGuard(stage + ".guard"); e != nil {
			t.Fatal(e)
		}
		f, e := os.OpenFile(stage, os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		e, rb := writeResumeChunk(&crashChunkFile{f, filepath.Join(root, "paused")}, []byte("abcdefgh"), 6)
		t.Fatalf("unexpected return: %v / %v", e, rb)
	}
	root := t.TempDir()
	stage := filepath.Join(root, stageName)
	if e := os.WriteFile(stage, []byte("prefix"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(root, "existing.txt"), []byte("keep"), 0600); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRC23dKillDuringChunkWrite$")
	cmd.Env = append(os.Environ(), "IFB_RC23D_CRASH_CHILD="+root)
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, e := os.Stat(filepath.Join(root, "paused")); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not reach partial write")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e := cmd.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	if e := cmd.Wait(); e == nil {
		t.Fatal("child exited normally")
	}
	b, e := os.ReadFile(stage)
	if e != nil || string(b) != "prefixabcd" {
		t.Fatalf("partial stage: %q %v", b, e)
	}
	if _, e = os.Stat(stage + ".guard"); e != nil {
		t.Fatal("guard missing", e)
	}
	a := &app{root: root}
	call := func(op, extra, body string, want int) {
		t.Helper()
		r := httptest.NewRequest("POST", fmt.Sprintf("/api/resume?name=x.txt&size=%d&sha256=%s&op=%s%s", len(payload), digest, op, extra), strings.NewReader(body))
		w := httptest.NewRecorder()
		a.resumable(w, r)
		if w.Code != want {
			t.Fatalf("%s: %d %s", op, w.Code, w.Body.String())
		}
	}
	call("status", "", "", 409)
	call("chunk", "&offset=0&chunkHash="+digest, payload, 409)
	call("finish", "", "", 409)
	if _, e = os.Stat(filepath.Join(root, "x.txt")); !os.IsNotExist(e) {
		t.Fatal("partial output exposed", e)
	}
	call("discard", "", "", 200)
	call("status", "", "", 200)
	call("chunk", "&offset=0&chunkHash="+digest, payload, 200)
	call("finish", "", "", 200)
	b, e = os.ReadFile(filepath.Join(root, "x.txt"))
	if e != nil || string(b) != payload {
		t.Fatalf("retry output %q %v", b, e)
	}
	b, e = os.ReadFile(filepath.Join(root, "existing.txt"))
	if e != nil || string(b) != "keep" {
		t.Fatal("existing file changed", e)
	}
}
