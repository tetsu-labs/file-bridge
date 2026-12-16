package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

type faultChunkFile struct {
	*os.File
	writeErr, truncateErr, syncErr, closeErr error
	short                                    bool
	syncCalls                                int
}

func (f *faultChunkFile) WriteAt(b []byte, off int64) (int, error) {
	if f.writeErr != nil || f.short {
		n, e := f.File.WriteAt(b[:len(b)/2], off)
		if e != nil {
			return n, e
		}
		return n, f.writeErr
	}
	return f.File.WriteAt(b, off)
}
func (f *faultChunkFile) Sync() error {
	f.syncCalls++
	if f.syncCalls == 1 && f.syncErr != nil {
		return f.syncErr
	}
	return f.File.Sync()
}
func (f *faultChunkFile) Truncate(n int64) error {
	if f.truncateErr != nil {
		return f.truncateErr
	}
	return f.File.Truncate(n)
}
func (f *faultChunkFile) Close() error { return errors.Join(f.File.Close(), f.closeErr) }
func TestRC23bChunkFaults(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		write, truncate, sync, close error
		short, uncertain             bool
		want                         error
	}{
		{name: "ENOSPC", write: syscall.ENOSPC, want: syscall.ENOSPC}, {name: "short", short: true, want: io.ErrShortWrite}, {name: "sync", sync: io.ErrUnexpectedEOF, want: io.ErrUnexpectedEOF}, {name: "truncate", write: syscall.ENOSPC, truncate: io.ErrClosedPipe, uncertain: true, want: syscall.ENOSPC}, {name: "close", close: io.ErrClosedPipe, uncertain: true, want: io.ErrClosedPipe}} {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "stage")
			if e := os.WriteFile(p, []byte("prefix"), 0600); e != nil {
				t.Fatal(e)
			}
			f, e := os.OpenFile(p, os.O_WRONLY, 0600)
			if e != nil {
				t.Fatal(e)
			}
			err, rb := writeResumeChunk(&faultChunkFile{File: f, writeErr: tc.write, truncateErr: tc.truncate, syncErr: tc.sync, closeErr: tc.close, short: tc.short}, []byte("abcdefgh"), 6)
			if !errors.Is(err, tc.want) || (rb != nil) != tc.uncertain {
				t.Fatalf("err=%v rollback=%v", err, rb)
			}
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			if !tc.uncertain && string(b) != "prefix" {
				t.Fatalf("prefix not restored: %q", b)
			}
			if len(b) < 6 || string(b[:6]) != "prefix" {
				t.Fatal("prefix damaged")
			}
		})
	}
}
