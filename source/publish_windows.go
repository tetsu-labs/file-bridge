package main

import (
	"errors"
	"syscall"
)

func publishFile(src, dst string) error {
	a, e := syscall.UTF16PtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(dst)
	if e != nil {
		return e
	}
	return syscall.MoveFile(a, b)
}
func crossDevice(err error) bool { return errors.Is(err, syscall.Errno(17)) }
