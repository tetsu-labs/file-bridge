package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var eraseKernel = syscall.NewLazyDLL("kernel32.dll")
var eraseFinal = eraseKernel.NewProc("GetFinalPathNameByHandleW")
var eraseDisposition = eraseKernel.NewProc("SetFileInformationByHandle")
var eraseDriveType = eraseKernel.NewProc("GetDriveTypeW")
var eraseFindStream = eraseKernel.NewProc("FindFirstStreamW")
var eraseNextStream = eraseKernel.NewProc("FindNextStreamW")
var eraseFindClose = eraseKernel.NewProc("FindClose")

type streamData struct {
	Size int64
	Name [296]uint16
}

func eraseOpen(p string) (*os.File, syscall.ByHandleFileInformation, error) {
	var info syscall.ByHandleFileInformation
	vol := filepath.VolumeName(p)
	if len(vol) != 2 || vol[1] != ':' {
		return nil, info, errors.New("ローカル固定ドライブのみ対応")
	}
	vp, _ := syscall.UTF16PtrFromString(vol + `\`)
	typ, _, _ := eraseDriveType.Call(uintptr(unsafe.Pointer(vp)))
	if typ != 3 {
		return nil, info, errors.New("ローカル固定ドライブのみ対応")
	}
	ptr, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return nil, info, e
	}
	// Exclusive access; no following the final reparse point; request DELETE access.
	h, e := syscall.CreateFile(ptr, syscall.GENERIC_READ|syscall.GENERIC_WRITE|0x10000, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OPEN_REPARSE_POINT|0x80000000, 0)
	if e != nil {
		return nil, info, errors.New("対象を排他取得できません（使用中または権限不足）")
	}
	f := os.NewFile(uintptr(h), p)
	ok := false
	defer func() {
		if !ok {
			f.Close()
		}
	}()
	if e = syscall.GetFileInformationByHandle(h, &info); e != nil {
		return nil, info, e
	}
	// Directory, reparse, sparse, compressed, encrypted, offline, recall-on-access, read-only.
	if info.NumberOfLinks != 1 || info.FileAttributes&(0x10|0x400|0x200|0x800|0x4000|0x1000|0x40000|0x400000|1) != 0 {
		return nil, info, errors.New("リンク・特殊属性・複数ハードリンクのファイルは拒否")
	}
	var buf [32768]uint16
	n, _, _ := eraseFinal.Call(uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 0)
	if n == 0 || n >= uintptr(len(buf)) || !strings.EqualFold(filepath.Clean(strings.TrimPrefix(syscall.UTF16ToString(buf[:n]), `\\?\`)), filepath.Clean(p)) {
		return nil, info, errors.New("対象パスが変更されました")
	}
	// Refuse alternate data streams rather than claim they were overwritten.
	var sd streamData
	sh, _, se := eraseFindStream.Call(uintptr(unsafe.Pointer(ptr)), 0, uintptr(unsafe.Pointer(&sd)), 0)
	if sh == uintptr(syscall.InvalidHandle) {
		return nil, info, fmt.Errorf("データストリームを検査できません: %v", se)
	}
	defer eraseFindClose.Call(sh)
	if syscall.UTF16ToString(sd.Name[:]) != "::$DATA" {
		return nil, info, errors.New("追加データストリームは非対応")
	}
	next, _, ne := eraseNextStream.Call(sh, uintptr(unsafe.Pointer(&sd)))
	if next != 0 || ne != syscall.Errno(38) {
		return nil, info, errors.New("追加ストリームまたは検査失敗")
	}
	ok = true
	return f, info, nil
}
func eraseID(i syscall.ByHandleFileInformation) string {
	return fmt.Sprintf("%08x-%08x%08x-%08x%08x", i.VolumeSerialNumber, i.FileIndexHigh, i.FileIndexLow, i.CreationTime.HighDateTime, i.CreationTime.LowDateTime)
}
func eraseIdentity(p string) (string, error) {
	f, i, e := eraseOpen(p)
	if e != nil {
		return "", e
	}
	defer f.Close()
	return eraseID(i), nil
}
func erasePlatform(p, id string, n int64, modified time.Time) error {
	f, i, e := eraseOpen(p)
	if e != nil {
		return e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || eraseID(i) != id || st.Size() != n || !st.ModTime().Equal(modified) {
		return errors.New("対象が変更されました。消去していません")
	}
	if e = overwriteVerified(f, n); e != nil {
		return fmt.Errorf("上書きまたは検証に失敗。ファイルは部分的に破壊された可能性があります: %w", e)
	}
	// Delete the exact opened object, never a subsequently resolved pathname.
	var del uint32 = 1
	ret, _, er := eraseDisposition.Call(f.Fd(), 4, uintptr(unsafe.Pointer(&del)), 4)
	if ret == 0 {
		return fmt.Errorf("上書き検証済みですが削除に失敗: %v", er)
	}
	if e = f.Close(); e != nil {
		return fmt.Errorf("削除確定を確認できません: %w", e)
	}
	return nil
}
