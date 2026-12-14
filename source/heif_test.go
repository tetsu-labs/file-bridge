package main

import (
	"encoding/binary"
	"testing"
)

func TestHEIFHeader(t *testing.T) {
	b := []byte("\x00\x00\x00\x18ftypmif1\x00\x00\x00\x00heicmif1")
	if !heifHeader(b) {
		t.Fatal("valid HEIF rejected")
	}
	for _, x := range [][]byte{b[:12], []byte("MZfake"), []byte("\x00\x00\x00\x14ftypisom\x00\x00\x00\x00mp41")} {
		if heifHeader(x) {
			t.Fatal("invalid header accepted")
		}
	}
	binary.BigEndian.PutUint32(b, 1000)
	if heifHeader(b) {
		t.Fatal("truncated box accepted")
	}
}
