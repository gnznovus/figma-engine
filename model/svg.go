package model

import "encoding/xml"

type SVG struct {
	XMLName xml.Name `xml:"svg"`
	Width   string   `xml:"width,attr"`
	Height  string   `xml:"height,attr"`
	ViewBox string   `xml:"viewBox,attr"`
	Fill    string   `xml:"fill,attr"`
	Groups  []Group  `xml:"g"`
}

type Group struct {
	ID       string  `xml:"id,attr"`
	ClipPath string  `xml:"clip-path,attr"`
	Paths    []Path  `xml:"path"`
	Texts    []Text  `xml:"text"`
	Rects    []Rect  `xml:"rect"`
	Groups   []Group `xml:"g"`
}

type Text struct {
	ID            string  `xml:"id,attr"`
	Fill          string  `xml:"fill,attr"`
	FillOpacity   string  `xml:"fill-opacity,attr"`
	FontFamily    string  `xml:"font-family,attr"`
	FontSize      string  `xml:"font-size,attr"`
	FontWeight    string  `xml:"font-weight,attr"`
	LetterSpacing string  `xml:"letter-spacing,attr"`
	Tspans        []Tspan `xml:"tspan"`
}

type Tspan struct {
	X     string `xml:"x,attr"`
	Y     string `xml:"y,attr"`
	Value string `xml:",chardata"`
}

type Rect struct {
	X           string `xml:"x,attr"`
	Y           string `xml:"y,attr"`
	Width       string `xml:"width,attr"`
	Height      string `xml:"height,attr"`
	Fill        string `xml:"fill,attr"`
	FillOpacity string `xml:"fill-opacity,attr"`
	Stroke      string `xml:"stroke,attr"`
	StrokeWidth string `xml:"stroke-width,attr"`
	RX          string `xml:"rx,attr"`
}

type Path struct {
	ID          string `xml:"id,attr"`
	D           string `xml:"d,attr"`
	Fill        string `xml:"fill,attr"`
	FillOpacity string `xml:"fill-opacity,attr"`
	Stroke      string `xml:"stroke,attr"`
	StrokeWidth string `xml:"stroke-width,attr"`
	FillRule    string `xml:"fill-rule,attr"`
	ClipRule    string `xml:"clip-rule,attr"`
}
