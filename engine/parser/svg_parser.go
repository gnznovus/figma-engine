package parser

import (
	"encoding/xml"
	"figma-engine/model"
	"os"
)

func ParseSVG(path string) (*model.SVG, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var svg model.SVG

	err = xml.Unmarshal(data, &svg)
	if err != nil {
		return nil, err
	}

	return &svg, nil
}
