# Figma Engine (Prototype)

A Go prototype that parses SVG exports from Figma and converts their structure into simplified HTML.

The goal of this project is to validate a design-to-markup pipeline and produce visually recognizable output, not a production-ready or pixel-perfect Figma-to-HTML engine.

## Overview

This engine takes SVG files from `storage/INPUT`, parses them into a Go model, normalizes the structure, renders HTML with shared CSS plus per-node inline styles, and then moves the original SVG into `storage/PROCESSED`.

```mermaid
flowchart TD
    A[storage/INPUT/*.svg] --> B[SVG Parser]
    B --> C[Normalizer]
    C --> D[Tag Mapper]
    D --> E[HTML Renderer]
    E --> F[storage/OUTPUT/*.html]
    A --> G[Move Original]
    G --> H[storage/PROCESSED/*_P.svg]
```

## Current Capabilities

- parse SVG files exported from Figma
- build a nested group/text/rect/path model
- normalize IDs and trim text content
- remove empty groups from the working tree
- render shared CSS plus per-node inline styles
- preserve basic canvas sizing, text styling, rect fills, and decorative path elements
- support `--dry-run` so the same input file can be rendered repeatedly during development
- move processed source files out of the input queue

The current implementation focuses on structural translation with basic visual fidelity, not full frontend fidelity or responsive behavior.

## Project Structure

```text
figma-engine/
  engine/
    engine.go
    mapper/
    normalize/
    parser/
    renderer/
  model/
  storage/
    INPUT/
    OUTPUT/
    PROCESSED/
  main.go
  go.mod
```

## Run

Requirements:

- Go 1.22+

Run the prototype:

```bash
go run .
```

The engine will process any `.svg` files in `storage/INPUT`.

Useful flags:

```bash
go run . --dry-run
go run . --input-dir storage/INPUT --output-dir storage/OUTPUT --dry-run
```

Flags:

- `--input-dir`
  - directory containing source SVG files
- `--output-dir`
  - directory where rendered HTML files are written
- `--processed-dir`
  - directory where processed SVG files are moved
- `--dry-run`
  - renders HTML output without moving the source SVG files

## Test

```bash
go test ./...
```

## Sample Files

- [Frame 254.svg](storage/INPUT/Frame%20254.svg)
  - sample Figma-exported input used to exercise the prototype
- [Frame 254.html](storage/OUTPUT/Frame%20254.html)
  - current rendered HTML output from the sample input

These files stay in the repo as a concrete before/after example of the pipeline.

## Design Notes

This prototype keeps the pipeline intentionally simple:

- XML parsing is mapped directly into Go structs
- normalization is a separate pass over the parsed tree
- rendering is isolated from parsing logic
- file movement/output is handled outside the renderer

That separation is the main value of the project. The output HTML is intentionally simple and debug-friendly.

## Non-Goals

- pixel-perfect Figma reproduction
- responsive layout generation
- full SVG feature support
- production-ready frontend output
- standalone CSS extraction or component generation

## Status

Prototype stage.

This repo demonstrates the pipeline design and a working end-to-end conversion flow. It produces output that is visually closer to the source design than a bare structural export, but it still stops well short of a production-ready Figma-to-HTML engine.

## License

This project is released under a custom non-commercial attribution license. See [LICENSE](LICENSE).
