package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

type pauseCopyContext struct {
	context.Context
	calls  int
	marker string
}

func (c *pauseCopyContext) Err() error {
	c.calls++
	if c.calls == 2 {
		if e := os.WriteFile(c.marker, []byte("paused"), 0600); e != nil {
			panic(e)
		}
		for {
			time.Sleep(time.Second)
		}
	}
	return c.Context.Err()
}
func TestRC4CrashDuringCopy(t *testing.T) {
	if root := os.Getenv("IFB_RC4_CRASH_HELPER"); root != "" {
		ctx := &pauseCopyContext{Context: context.Background(), marker: filepath.Join(root, "paused")}
		if e := protectedCopy(ctx, filepath.Join(root, "source.bin"), filepath.Join(root, "dest.bin")); e != nil {
			t.Fatal(e)
		}
		t.Fatal("copy unexpectedly completed")
	}
	root := t.TempDir()
	data := bytes.Repeat([]byte("source data"), 100000)
	if e := os.WriteFile(filepath.Join(root, "source.bin"), data, 0600); e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRC4CrashDuringCopy$")
	cmd.Env = append(os.Environ(), "IFB_RC4_CRASH_HELPER="+root)
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, e := os.Stat(filepath.Join(root, "paused")); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("copy pause timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if e := cmd.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	_ = cmd.Wait()
	if _, e := os.Stat(filepath.Join(root, "dest.bin")); !os.IsNotExist(e) {
		t.Fatalf("destination exposed: %v", e)
	}
	b, e := os.ReadFile(filepath.Join(root, "source.bin"))
	if e != nil || !bytes.Equal(b, data) {
		t.Fatal("source changed", e)
	}
	r := inspectRecovery(context.Background(), root)
	if len(r.Candidates) != 1 || r.Candidates[0].Bytes <= 0 {
		t.Fatalf("%+v", r)
	}
}
