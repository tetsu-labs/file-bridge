package main

import (
	"syscall"
	"unsafe"
)

var localMoveProc = syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")

func localRenameNoReplace(src, dst string) error {
	a, e := syscall.UTF16PtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(dst)
	if e != nil {
		return e
	}
	ok, _, err := localMoveProc.Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), 0)
	if ok == 0 {
		return err
	}
	return nil
}
