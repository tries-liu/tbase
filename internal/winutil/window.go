package winutil

import (
	"syscall"
	"unsafe"
)

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	procFindWindow = user32.NewProc("FindWindowW")
	procGetRect    = user32.NewProc("GetWindowRect")
	procMoveWindow = user32.NewProc("MoveWindow")
)

type winRect struct{ Left, Top, Right, Bottom int32 }

// ResizeAppWindow resizes the top-level window with this title, keeping its
// top-left corner. It is how the start page grows into the workspace view:
// Viva's single-window Run does not hand the window back to the caller.
func ResizeAppWindow(title string, width, height int) error {
	name, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return err
	}
	hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(name)))
	if hwnd == 0 {
		return syscall.EINVAL
	}
	var r winRect
	if ret, _, err := procGetRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ret == 0 {
		return err
	}
	ret, _, err := procMoveWindow.Call(hwnd,
		uintptr(r.Left), uintptr(r.Top), uintptr(width), uintptr(height), 1)
	if ret == 0 {
		return err
	}
	return nil
}
