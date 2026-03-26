package engine

import (
	"fmt"
	"path/filepath"
	"strings"

	"figma-engine/engine/normalize"
	"figma-engine/engine/parser"
	"figma-engine/engine/renderer"
	"figma-engine/storage"
)

type Options struct {
	InputDir     string
	OutputDir    string
	ProcessedDir string
	DryRun       bool
}

func DefaultOptions() Options {
	return Options{
		InputDir:     filepath.Join("storage", "INPUT"),
		OutputDir:    filepath.Join("storage", "OUTPUT"),
		ProcessedDir: filepath.Join("storage", "PROCESSED"),
		DryRun:       false,
	}
}

func Run() error {
	return RunWithOptions(DefaultOptions())
}

func RunWithOptions(options Options) error {
	files, err := storage.LoadInputFilesFromDir(options.InputDir)
	if err != nil {
		return err
	}

	for _, file := range files {
		if err := ProcessFile(file, options); err != nil {
			return err
		}
	}

	return nil
}

func ProcessFile(path string, options Options) error {
	fmt.Println("Processing:", filepath.Base(path))

	svg, err := parser.ParseSVG(path)
	if err != nil {
		return err
	}

	normalize.NormalizeSVG(svg)
	html := renderer.RenderHTML(svg)

	outputName := outputBaseName(path)
	if err := storage.SaveOutputToDir(options.OutputDir, outputName, html); err != nil {
		return err
	}

	if options.DryRun {
		fmt.Println("Dry run complete:", filepath.Base(path))
		return nil
	}

	if err := storage.MoveToProcessedDir(path, options.ProcessedDir); err != nil {
		return err
	}

	fmt.Println("Done:", filepath.Base(path))
	return nil
}

func outputBaseName(path string) string {
	name := filepath.Base(path)
	base := name[:len(name)-len(filepath.Ext(name))]
	return strings.TrimSuffix(base, "_P")
}
