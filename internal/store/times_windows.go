//go:build windows

package store

import (
	"os"
	"syscall"
	"time"
)

func osStat(path string) (os.FileInfo, error) { return os.Stat(path) }

// creationTime reads the Windows creation timestamp of a file.
func creationTime(st os.FileInfo) time.Time {
	if data, ok := st.Sys().(*syscall.Win32FileAttributeData); ok {
		return time.Unix(0, data.CreationTime.Nanoseconds())
	}
	return st.ModTime()
}
