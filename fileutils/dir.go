package fileutils

import (
	"errors"
	"io/fs"

	"github.com/spf13/afero"
)

func CopyDir(fs afero.Fs, source, dest string, fileMode, dirMode fs.FileMode) error {
	srcinfo, err := fs.Stat(source)
	if err != nil {
		return err
	}

	err = fs.MkdirAll(dest, srcinfo.Mode())
	if err != nil {
		return err
	}

	dir, _ := fs.Open(source)
	obs, err := dir.Readdir(-1)
	if err != nil {
		return err
	}

	var errs []error
	for _, ob := range obs {
		fsource := source + "/" + ob.Name()
		fdest := dest + "/" + ob.Name()

		if ob.IsDir() {
			err = CopyDir(fs, fsource, fdest, fileMode, dirMode)
			if err != nil {
				errs = append(errs, err)
			}
		} else {
			err = CopyFile(fs, fsource, fdest, fileMode, dirMode)
			if err != nil {
				errs = append(errs, err)
			}
			
		}

	}

	var errString string
	for _, err := range errs {
		errString += err.Error() + "\n"
	}

	if errString != "" {
		return errors.New(errString)
	}

	return nil
}
