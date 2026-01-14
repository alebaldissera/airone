package utils

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
)

func Unzip(src, dst string) error {
	read, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer read.Close()

	for _, file := range read.File {
		path := filepath.Join(dst, file.Name)
		if file.FileInfo().IsDir() {
			err = os.MkdirAll(path, file.Mode())
			if err != nil {
				return err
			}
		} else {
			fileReader, err := file.Open()
			if err != nil {
				return err
			}
			defer fileReader.Close()

			target, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, file.Mode())
			if err != nil {
				return err
			}
			defer target.Close()

			_, err = io.Copy(target, fileReader)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
