//go:build !windows

package store

import (
	"os"
	"time"
)

func osStat(path string) (os.FileInfo, error) { return os.Stat(path) }

func creationTime(st os.FileInfo) time.Time { return st.ModTime() }
