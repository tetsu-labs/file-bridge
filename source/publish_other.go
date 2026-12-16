//go:build !windows

package main

import (
	"errors"
	"os"
	"syscall"
)

// Atomic no-clobber publication; unsupported filesystems fail closed.
func publishFile(src, dst string) error {
	if e := os.Link(src, dst); e != nil {
		return e
	}
	return os.Remove(src)
}
func crossDevice(err error) bool { return errors.Is(err, syscall.EXDEV) }
