package main

import (
	"strings"
	"syscall"
	"unsafe"
)

var getDiskFreeSpaceEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")

func availableBytes(dir string) (uint64, bool) {
	p, e := syscall.UTF16PtrFromString(strings.TrimRight(dir, `\/`) + `\`)
	if e != nil {
		return 0, false
	}
	var free uint64
	r, _, _ := getDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&free)), 0, 0)
	return free, r != 0
}
