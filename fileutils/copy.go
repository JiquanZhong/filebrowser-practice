package fileutils

import (
	"io/fs"
	"os"
	"path"

	"github.com/spf13/afero"
)

func Copy(fs afero.Fs, src, dst string, fileMode, dirMode fs.FileMode) error {
	if src = path.Clean("/" + src); src == "" {
		return os.ErrNotExist
	}

	if dst = path.Clean("/" + dst); dst == "" {
		return os.ErrNotExist
	}

	if src == "/" || dst == "/" {
		return os.ErrInvalid
	}

	if src == dst {
		return os.ErrInvalid
	}

	info, err := fs.Stat(src)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return CopyDir(fs, src, dst, fileMode, dirMode)
	}

	return CopyFile(fs, src, dst, fileMode, dirMode)
}
