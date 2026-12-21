package winutil

import (
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	modShell32               = syscall.NewLazyDLL("shell32.dll")
	modOle32                 = syscall.NewLazyDLL("ole32.dll")
	procShellExecuteW        = modShell32.NewProc("ShellExecuteW")
	procSHBrowseForFolderW   = modShell32.NewProc("SHBrowseForFolderW")
	procSHGetPathFromIDListW = modShell32.NewProc("SHGetPathFromIDListW")
	procCoTaskMemFree        = modOle32.NewProc("CoTaskMemFree")
	maxPath                  = 260
	swShowNormal             = 1
)

type browseInfo struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

// ShellOpen opens a file, folder or URL with the user's default handler.
//
// It goes through "cmd /c start" rather than ShellExecuteW: ShellExecute pumps
// messages, and a caller inside a UI event would re-enter its own paint loop.
func ShellOpen(target string) error {
	cmd := exec.Command("cmd", "/c", "start", "", target)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}

// PickFolder shows the shell's folder picker and returns the chosen path.
func PickFolder(title string) string {
	buf := make([]uint16, maxPath)
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	bi := browseInfo{
		pszDisplayName: &buf[0],
		lpszTitle:      titlePtr,
		ulFlags:        0x00000041, // BIF_RETURNONLYFSDIRS | BIF_NEWDIALOGSTYLE
	}
	pidl, _, _ := procSHBrowseForFolderW.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return ""
	}
	defer procCoTaskMemFree.Call(pidl)

	path := make([]uint16, maxPath)
	ok, _, _ := procSHGetPathFromIDListW.Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	if ok == 0 {
		return ""
	}
	return syscall.UTF16ToString(path)
}

// PickFile shows the shell's file picker filtered by pattern ("*.docx") and
// returns the chosen path.
func PickFile(title, pattern string) string {
	// OPENFILENAME via comdlg32; kept small and dependency free.
	return pickFile(title, pattern)
}

// RevealInExplorer opens Explorer with the given file or folder selected.
func RevealInExplorer(path string) error {
	verb, _ := syscall.UTF16PtrFromString("open")
	exe, _ := syscall.UTF16PtrFromString("explorer.exe")
	params, err := syscall.UTF16PtrFromString(`/select,"` + path + `"`)
	if err != nil {
		return err
	}
	r, _, e := procShellExecuteW.Call(0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(exe)),
		uintptr(unsafe.Pointer(params)),
		0, uintptr(swShowNormal))
	if r <= 32 {
		return e
	}
	return nil
}
