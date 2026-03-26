package storage

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func LoadInputFiles() ([]string, error) {
	return LoadInputFilesFromDir(filepath.Join("storage", "INPUT"))
}

func LoadInputFilesFromDir(inputDir string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(inputDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".svg") {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

func MoveToProcessed(originalPath string) error {
	return MoveToProcessedDir(originalPath, filepath.Join("storage", "PROCESSED"))
}

func MoveToProcessedDir(originalPath, processedDir string) error {
	base := filepath.Base(originalPath)
	name := base[:len(base)-len(filepath.Ext(base))]
	newName := name + "_P.svg"

	if err := os.MkdirAll(processedDir, 0o755); err != nil {
		return err
	}

	newPath := filepath.Join(processedDir, newName)
	return os.Rename(originalPath, newPath)
}

func SaveOutput(name string, data string) error {
	return SaveOutputToDir(filepath.Join("storage", "OUTPUT"), name, data)
}

func SaveOutputToDir(outputDir, name string, data string) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(outputDir, name+".html")
	return os.WriteFile(path, []byte(data), 0o644)
}
