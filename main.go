package main

import (
	"flag"
	"fmt"
	"os"

	"figma-engine/engine"
)

func main() {
	fmt.Println("Figma Engine Prototype Start")

	options := engine.DefaultOptions()

	flag.StringVar(&options.InputDir, "input-dir", options.InputDir, "Directory containing SVG files to process")
	flag.StringVar(&options.OutputDir, "output-dir", options.OutputDir, "Directory where rendered HTML files are written")
	flag.StringVar(&options.ProcessedDir, "processed-dir", options.ProcessedDir, "Directory where processed SVG files are moved")
	flag.BoolVar(&options.DryRun, "dry-run", false, "Render HTML output without moving source SVG files")
	flag.Parse()

	if err := engine.RunWithOptions(options); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
