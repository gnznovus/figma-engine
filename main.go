package main

import (
	"fmt"
	"os"
	"path/filepath"

	engine "figma-engine/engine/normalize"
	"figma-engine/engine/parser"
	"figma-engine/engine/renderer"
	"figma-engine/storage"
)

func main() {

	fmt.Println("Figma Engine Prototype Start")

	inputDir := "storage/INPUT"

	files, err := os.ReadDir(inputDir)
	if err != nil {
		panic(err)
	}

	for _, file := range files {

		if filepath.Ext(file.Name()) != ".svg" {
			continue
		}

		fullPath := filepath.Join(inputDir, file.Name())

		fmt.Println("Processing:", file.Name())

		svg, err := parser.ParseSVG(fullPath)
		if err != nil {
			panic(err)
		}

		engine.NormalizeSVG(svg)

		html := renderer.RenderHTML(svg)

		name := file.Name()
		outputName := name[:len(name)-len(filepath.Ext(name))]

		err = storage.SaveOutput(outputName, html)
		if err != nil {
			panic(err)
		}

		err = storage.MoveToProcessed(fullPath)
		if err != nil {
			panic(err)
		}

		fmt.Println("Done:", file.Name())
	}
}
