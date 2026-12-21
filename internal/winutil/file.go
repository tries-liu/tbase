package winutil

import (
	"syscall"
	"unsafe"
)

var (
	modComdlg32   = syscall.NewLazyDLL("comdlg32.dll")
	procGetOpenFN = modComdlg32.NewProc("GetOpenFileNameW")
)

type openFileName struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

const (
	ofnFileMustExist = 0x00001000
	ofnPathMustExist = 0x00000800
	ofnNoChangeDir   = 0x00000008
	ofnExplorer      = 0x00080000
)

func pickFile(title, pattern string) string {
	buf := make([]uint16, 4096)
	// The filter is a sequence of double-null terminated pairs.
	filter := "所有相关文件 (" + pattern + ")\x00" + pattern + "\x00所有文件 (*.*)\x00*.*\x00\x00"
	filterPtr, _ := syscall.UTF16PtrFromString(filter)
	titlePtr, _ := syscall.UTF16PtrFromString(title)

	ofn := openFileName{
		hwndOwner:   0,
		lpstrFilter: filterPtr,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  titlePtr,
		flags:       ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir | ofnExplorer,
	}
	ofn.lStructSize = uint32(unsafe.Sizeof(ofn))
	ok, _, _ := procGetOpenFN.Call(uintptr(unsafe.Pointer(&ofn)))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
