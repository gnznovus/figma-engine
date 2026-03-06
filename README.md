# Figma Engine (Prototype)

A prototype engine that parses SVG exports from Figma and converts them into a basic HTML structure.

The goal of this prototype is to explore a structured pipeline for transforming design assets into renderable web markup using Go.

This project focuses on the **core parsing and rendering pipeline**, not visual fidelity.

---

# Overview

The engine reads an SVG file exported from Figma, parses its structure, and generates a simplified HTML representation.

Current pipeline:

```
INPUT
  ↓
SVG Parser
  ↓
Tag Mapper
  ↓
HTML Renderer
  ↓
OUTPUT
  ↓
Move SVG → PROCESSED
```

This prototype validates the feasibility of building a modular design-to-markup transformation engine.

---

# Current Capabilities

* Parse SVG files exported from Figma
* Extract hierarchical structure
* Map SVG nodes to internal representation
* Render simplified HTML output
* Maintain a modular pipeline architecture

The current implementation focuses on **structural translation**, not style accuracy.

---

## Project Structure

```
figma-engine/

INPUT/
OUTPUT/
PROCESSED/

parser/
  svg_parser.go

mapper/
  tag_mapper.go

renderer/
  html_renderer.go

main.go
go.mod
```

### INPUT

Directory for incoming SVG files to be processed by the engine.

### OUTPUT

Generated HTML files produced by the rendering pipeline.

### PROCESSED

Stores SVG files that have already been processed to avoid duplicate runs.

### parser

Responsible for reading SVG data and constructing the internal node representation.

### mapper

Handles mapping logic between SVG elements and internal tag definitions.

### renderer

Transforms the mapped structure into HTML output.

### main.go

Entry point that orchestrates the full pipeline from input parsing to HTML rendering.

---

# Running the Prototype

Requirements:

* Go 1.20+

Run the engine:

```
go run main.go
```

The program will read the sample SVG from the INPUT directory and generate HTML output based on the parsed structure.

---

# Design Goals

This prototype was built to validate several architectural ideas:

* Modular parsing pipeline
* Separation between parsing and rendering
* Extensible mapping layer
* Simple transformation engine written in Go

The current focus is **pipeline correctness**, not production-ready rendering.

---

# Status

Prototype stage.

The project currently validates the end-to-end pipeline from SVG input to HTML generation.

Further work may expand the rendering accuracy, layout handling, and style translation.
