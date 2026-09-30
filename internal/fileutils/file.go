package fileutils

import (
	"os"
	"path/filepath"
)

func WriteFile(path, contents string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(filepath.Clean(path), []byte(contents), 0o600)
}
