package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadInputFilesFromDirFiltersSVGFiles(t *testing.T) {
	tempDir := t.TempDir()
	mustWriteFile(t, filepath.Join(tempDir, "one.svg"), "<svg />")
	mustWriteFile(t, filepath.Join(tempDir, "two.txt"), "ignore")

	files, err := LoadInputFilesFromDir(tempDir)
	if err != nil {
		t.Fatalf("LoadInputFilesFromDir returned error: %v", err)
	}

	if len(files) != 1 {
		t.Fatalf("expected 1 svg file, got %d", len(files))
	}

	if filepath.Ext(files[0]) != ".svg" {
		t.Fatalf("expected svg file, got %q", files[0])
	}
}

func TestSaveOutputToDirAndMoveToProcessedDir(t *testing.T) {
	outputDir := filepath.Join(t.TempDir(), "output")
	if err := SaveOutputToDir(outputDir, "frame-1", "<html></html>"); err != nil {
		t.Fatalf("SaveOutputToDir returned error: %v", err)
	}

	outputPath := filepath.Join(outputDir, "frame-1.html")
	if _, err := os.Stat(outputPath); err != nil {
		t.Fatalf("expected output file to exist: %v", err)
	}

	inputDir := t.TempDir()
	source := filepath.Join(inputDir, "frame.svg")
	mustWriteFile(t, source, "<svg />")

	processedDir := filepath.Join(t.TempDir(), "processed")
	if err := MoveToProcessedDir(source, processedDir); err != nil {
		t.Fatalf("MoveToProcessedDir returned error: %v", err)
	}

	processedPath := filepath.Join(processedDir, "frame_P.svg")
	if _, err := os.Stat(processedPath); err != nil {
		t.Fatalf("expected processed file to exist: %v", err)
	}

	if _, err := os.Stat(source); !os.IsNotExist(err) {
		t.Fatalf("expected source file to be moved, stat err: %v", err)
	}
}

func mustWriteFile(t *testing.T, path string, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("failed to create parent dir: %v", err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("failed to write file: %v", err)
	}
}
