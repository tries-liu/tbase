package doc

import (
	"os"

	"archive/zip"
)

func openFile(path string) (*os.File, error) { return os.Open(path) }

func zipOpen(path string) (*zip.ReadCloser, error) { return zip.OpenReader(path) }
