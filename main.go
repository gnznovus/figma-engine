package main

import (
	"encoding/xml"
	"figma-engine/mapper"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type SVG struct {
	XMLName xml.Name `xml:"svg"`
	Groups  []Group  `xml:"g"`
}

type Group struct {
	ID     string  `xml:"id,attr"`
	Texts  []Text  `xml:"text"`
	Rects  []Rect  `xml:"rect"`
	Groups []Group `xml:"g"`
}

type Text struct {
	ID    string `xml:"id,attr"`
	Tspan Tspan  `xml:"tspan"`
}

type Tspan struct {
	Value string `xml:",chardata"`
}

type Rect struct {
	Width  string `xml:"width,attr"`
	Height string `xml:"height,attr"`
}

func main() {

	fmt.Println("Figma Engine Prototype Start")

	inputDir := "INPUT"

	files, err := os.ReadDir(inputDir)
	if err != nil {
		panic(err)
	}

	for _, file := range files {

		if file.IsDir() {
			continue
		}

		if filepath.Ext(file.Name()) == ".svg" {

			fullPath := filepath.Join(inputDir, file.Name())

			fmt.Println("Found SVG:", fullPath)

			loadSVG(fullPath)

		}
	}
}

func walkGroup(g Group, depth int) {

	tag := mapper.GetTag("group")

	indent := strings.Repeat("  ", depth)

	fmt.Printf("%s<%s id=\"%s\">\n", indent, tag, g.ID)

	for _, t := range g.Texts {

		textTag := mapper.GetTag("text")

		text := strings.TrimSpace(t.Tspan.Value)

		fmt.Printf("%s  <%s>%s</%s>\n", indent, textTag, text, textTag)

	}

	for _, child := range g.Groups {
		walkGroup(child, depth+1)
	}

	fmt.Printf("%s</%s>\n", indent, tag)
}

func loadSVG(path string) {

	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}

	var svg SVG

	err = xml.Unmarshal(data, &svg)
	if err != nil {
		panic(err)
	}

	fmt.Println("Parsed SVG")

	fmt.Println("<!DOCTYPE html>")
	fmt.Println("<html>")
	fmt.Println("<body>")
	fmt.Println()

	for _, g := range svg.Groups {
		walkGroup(g, 0)
	}

	fmt.Println()
	fmt.Println("</body>")
	fmt.Println("</html>")

}
