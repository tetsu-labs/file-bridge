package main

import (
	"errors"
	"runtime"
	"syscall"
	"unsafe"
)

// Linux renameat2(RENAME_NOREPLACE). Fail closed on unsupported architectures
// or filesystems instead of falling back to an overwriting rename.
func renameNoReplace(src, dst string) error {
	var nr uintptr
	switch runtime.GOARCH {
	case "amd64":
		nr = 316
	case "arm64", "riscv64", "loong64":
		nr = 276
	default:
		return errors.New("atomic no-replace rename unsupported on this architecture")
	}
	a, err := syscall.BytePtrFromString(src)
	if err != nil {
		return err
	}
	b, err := syscall.BytePtrFromString(dst)
	if err != nil {
		return err
	}
	atFDCWD := ^uintptr(99)
	_, _, errno := syscall.Syscall6(nr, atFDCWD, uintptr(unsafe.Pointer(a)), atFDCWD, uintptr(unsafe.Pointer(b)), 1, 0)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	if errno != 0 {
		return errno
	}
	return nil
}
