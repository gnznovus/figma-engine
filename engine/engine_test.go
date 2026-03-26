package engine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProcessFileDryRunWritesOutputButDoesNotMoveSource(t *testing.T) {
	tempDir := t.TempDir()
	inputDir := filepath.Join(tempDir, "input")
	outputDir := filepath.Join(tempDir, "output")
	processedDir := filepath.Join(tempDir, "processed")

	if err := os.MkdirAll(inputDir, 0o755); err != nil {
		t.Fatalf("failed to create input dir: %v", err)
	}

	source := filepath.Join(inputDir, "frame_P.svg")
	if err := os.WriteFile(source, []byte(sampleSVG), 0o644); err != nil {
		t.Fatalf("failed to write sample svg: %v", err)
	}

	options := Options{
		InputDir:     inputDir,
		OutputDir:    outputDir,
		ProcessedDir: processedDir,
		DryRun:       true,
	}

	if err := ProcessFile(source, options); err != nil {
		t.Fatalf("ProcessFile returned error: %v", err)
	}

	if _, err := os.Stat(source); err != nil {
		t.Fatalf("expected source file to remain in place during dry run: %v", err)
	}

	outputPath := filepath.Join(outputDir, "frame.html")
	if _, err := os.Stat(outputPath); err != nil {
		t.Fatalf("expected output file to be written: %v", err)
	}

	if _, err := os.Stat(processedDir); !os.IsNotExist(err) {
		t.Fatalf("expected processed dir to stay untouched during dry run, stat err: %v", err)
	}
}

const sampleSVG = `<svg xmlns="http://www.w3.org/2000/svg"><g id="Frame 1"><text id="Greeting" fill="white"><tspan x="10" y="20">Hello</tspan></text></g></svg>`
