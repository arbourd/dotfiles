package apply

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// touch creates path and its parents. A trailing slash makes path a directory.
// An existing path keeps its contents and gets mode unless it is a symlink.
// Unlike Unix touch, this function does not update the modification time.
func touch(path string, mode fs.FileMode) error {
	clean := filepath.Clean(path)
	if err := os.MkdirAll(filepath.Dir(clean), 0o755); err != nil {
		return err
	}
	// Create with mode, so a private path is never briefly readable by others.
	if strings.HasSuffix(path, "/") {
		if err := os.Mkdir(clean, mode); err != nil && !errors.Is(err, fs.ErrExist) {
			return err
		}
	} else {
		f, err := os.OpenFile(clean, os.O_CREATE|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	fi, err := os.Lstat(clean)
	if err != nil {
		return err
	}
	if fi.Mode()&fs.ModeSymlink != 0 {
		return nil
	}
	return os.Chmod(clean, mode)
}

func writeFile(dst string, data []byte, mode, parentMode fs.FileMode) error {
	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, parentMode); err != nil {
		return err
	}
	// Stage the file in the destination directory so the rename is atomic.
	f, err := os.CreateTemp(dir, ".dot-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) //nolint:errcheck // the rename usually moved it
	_, err = f.Write(data)
	if err := errors.Join(err, f.Chmod(mode), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), dst)
}
