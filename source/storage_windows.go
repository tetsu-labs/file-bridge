package main

import (
	"syscall"
	"unsafe"
)

var storageKernel = syscall.NewLazyDLL("kernel32.dll")
var storageMask = storageKernel.NewProc("GetLogicalDrives")
var storageType = storageKernel.NewProc("GetDriveTypeW")

var storageVolume = storageKernel.NewProc("GetVolumeInformationW")

func storageDrives() []storageDrive {
	out := []storageDrive{}
	mask, _, _ := storageMask.Call()
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		p, _ := syscall.UTF16PtrFromString(root)
		kind, _, _ := storageType.Call(uintptr(unsafe.Pointer(p)))
		label := "other"
		switch kind {
		case 2:
			label = "removable"
		case 3:
			label = "fixed"
		case 4:
			label = "network"
		case 5:
			label = "optical"
		case 6:
			label = "ram"
		}
		d := storageDrive{Root: root, Kind: label}
		if kind == 2 || kind == 3 || kind == 6 {
			v, _, _ := getDiskFreeSpaceEx.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&d.Free)), uintptr(unsafe.Pointer(&d.Total)), 0)
			d.Known = v != 0
			var name [261]uint16
			if ok, _, _ := storageVolume.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), 0, 0, 0, 0, 0); ok != 0 {
				d.Label = syscall.UTF16ToString(name[:])
			}
		}
		out = append(out, d)
	}
	return out
}
