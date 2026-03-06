package model

import (
	"encoding/xml"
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
	X     string `xml:"x,attr"`
	Y     string `xml:"y,attr"`
	Value string `xml:",chardata"`
}

type Rect struct {
	X      string `xml:"x,attr"`
	Y      string `xml:"y,attr"`
	Width  string `xml:"width,attr"`
	Height string `xml:"height,attr"`
}
