package storage

import (
	"io/fs"
	"os"
	"path/filepath"
)

func LoadInputFiles() ([]string, error) {

	var files []string

	err := filepath.WalkDir("storage/INPUT", func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			return err
		}

		if !d.IsDir() {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func MoveToProcessed(originalPath string) error {

	base := filepath.Base(originalPath)

	name := base[:len(base)-len(filepath.Ext(base))]

	newName := name + "_P.svg"

	newPath := filepath.Join("storage", "PROCESSED", newName)

	return os.Rename(originalPath, newPath)
}

func SaveOutput(name string, data string) error {

	path := filepath.Join("storage/OUTPUT", name+".html")

	return os.WriteFile(path, []byte(data), 0644)
}
