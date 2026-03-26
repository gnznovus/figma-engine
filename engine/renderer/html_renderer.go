package renderer

import (
	"fmt"
	"html"
	"strconv"
	"strings"

	"figma-engine/engine/mapper"
	"figma-engine/model"
)

func RenderHTML(svg *model.SVG) string {
	var builder strings.Builder

	builder.WriteString("<!DOCTYPE html>\n")
	builder.WriteString("<html>\n<head>\n<style>\n")
	builder.WriteString(defaultCSS())
	builder.WriteString("\n</style>\n</head>\n")
	builder.WriteString("<body class=\"figma-page\">\n")

	rootWidth, rootHeight := rootDimensions(svg)

	rootStyle := joinStyles(
		cssRule("width", px(rootWidth)),
		cssRule("height", px(rootHeight)),
		cssRule("background", colorOrEmpty(svg.Fill)),
	)

	builder.WriteString(elementStart("div", map[string]string{
		"id":    "figma-root",
		"class": "figma-root",
		"style": rootStyle,
	}))
	builder.WriteString("\n\n")

	for _, g := range svg.Groups {
		walkGroup(&builder, g, 0, rootWidth, rootHeight)
	}

	builder.WriteString("\n</div>\n</body>\n</html>")

	return builder.String()
}

func renderText(builder *strings.Builder, t model.Text, depth int) {

	indent := strings.Repeat("  ", depth)
	if len(t.Tspans) == 0 {
		return
	}

	first := t.Tspans[0]
	textLines := make([]string, 0, len(t.Tspans))
	for _, span := range t.Tspans {
		if strings.TrimSpace(span.Value) == "" {
			continue
		}
		textLines = append(textLines, html.EscapeString(strings.TrimSpace(span.Value)))
	}

	textStyle := joinStyles(
		cssRule("left", px(first.X)),
		cssRule("top", baselineTop(first.Y, t.FontSize)),
		cssRule("line-height", textLineHeight(t)),
		cssRule("color", colorOrEmpty(t.Fill)),
		cssRule("opacity", t.FillOpacity),
		cssRule("font-family", quotedIfNeeded(t.FontFamily)),
		cssRule("font-size", px(t.FontSize)),
		cssRule("font-weight", t.FontWeight),
		cssRule("letter-spacing", t.LetterSpacing),
	)

	builder.WriteString(indent)
	builder.WriteString(elementStart("p", map[string]string{
		"class": "figma-text",
		"style": textStyle,
	}))
	builder.WriteString(strings.Join(textLines, "<br>"))
	builder.WriteString("</p>\n")
}

func renderRect(builder *strings.Builder, r model.Rect, depth int) {

	indent := strings.Repeat("  ", depth)

	rectTag := mapper.GetTag("rect")

	style := joinStyles(
		cssRule("left", px(r.X)),
		cssRule("top", px(r.Y)),
		cssRule("width", px(r.Width)),
		cssRule("height", px(r.Height)),
		cssRule("background", colorOrEmpty(r.Fill)),
		cssRule("opacity", r.FillOpacity),
		cssRule("border-color", colorOrEmpty(r.Stroke)),
		cssRule("border-width", px(r.StrokeWidth)),
		cssRule("border-style", borderStyle(r.Stroke, r.StrokeWidth)),
		cssRule("border-radius", px(r.RX)),
	)

	builder.WriteString(indent)
	builder.WriteString(elementStart(rectTag, map[string]string{
		"class": "figma-rect",
		"style": style,
	}))
	builder.WriteString(fmt.Sprintf("</%s>\n", rectTag))

}

func renderPath(builder *strings.Builder, p model.Path, depth int, rootWidth, rootHeight string) {
	indent := strings.Repeat("  ", depth)
	pathAttrs := map[string]string{
		"d":            p.D,
		"fill":         colorOrEmpty(p.Fill),
		"fill-opacity": p.FillOpacity,
		"stroke":       colorOrEmpty(p.Stroke),
		"stroke-width": px(p.StrokeWidth),
		"fill-rule":    p.FillRule,
		"clip-rule":    p.ClipRule,
	}

	builder.WriteString(indent)
	builder.WriteString(elementStart("svg", map[string]string{
		"class":       "figma-path",
		"viewBox":     fmt.Sprintf("0 0 %s %s", rootWidth, rootHeight),
		"aria-hidden": "true",
	}))
	builder.WriteString(elementStart("path", pathAttrs))
	builder.WriteString("</path></svg>\n")
}

func walkGroup(builder *strings.Builder, g model.Group, depth int, rootWidth, rootHeight string) {

	tag := mapper.GetTag("group")

	indent := strings.Repeat("  ", depth)

	style := joinStyles(
		cssRule("clip-path", g.ClipPath),
	)

	builder.WriteString(indent)
	builder.WriteString(elementStart(tag, map[string]string{
		"id":    g.ID,
		"class": "figma-group",
		"style": style,
	}))
	builder.WriteString("\n")

	for _, p := range g.Paths {
		renderPath(builder, p, depth+1, rootWidth, rootHeight)
	}

	for _, r := range g.Rects {
		renderRect(builder, r, depth+1)
	}

	for _, t := range g.Texts {
		renderText(builder, t, depth+1)
	}

	for _, child := range g.Groups {
		walkGroup(builder, child, depth+1, rootWidth, rootHeight)
	}

	builder.WriteString(
		fmt.Sprintf("%s</%s>\n", indent, tag),
	)
}

func px(value string) string {
	if value == "" {
		return ""
	}
	if strings.HasSuffix(value, "px") {
		return value
	}
	return value + "px"
}

func colorOrEmpty(value string) string {
	if value == "" || value == "none" {
		return ""
	}
	return value
}

func quotedIfNeeded(value string) string {
	if value == "" {
		return ""
	}
	if strings.ContainsRune(value, ' ') {
		return fmt.Sprintf("'%s'", value)
	}
	return value
}

func borderStyle(stroke, strokeWidth string) string {
	if colorOrEmpty(stroke) == "" || strokeWidth == "" {
		return ""
	}
	return "solid"
}

func cssRule(name, value string) string {
	if value == "" {
		return ""
	}
	return fmt.Sprintf("%s:%s", name, value)
}

func joinStyles(parts ...string) string {
	filtered := make([]string, 0, len(parts))
	for _, part := range parts {
		if part == "" {
			continue
		}
		filtered = append(filtered, part)
	}
	return strings.Join(filtered, "; ")
}

func elementStart(tag string, attrs map[string]string) string {
	parts := []string{tag}
	for key, value := range attrs {
		if value == "" {
			continue
		}
		parts = append(parts, fmt.Sprintf(`%s="%s"`, key, html.EscapeString(value)))
	}
	return "<" + strings.Join(parts, " ") + ">"
}

func defaultCSS() string {
	return strings.Join([]string{
		".figma-page {",
		"  margin: 0;",
		"  min-height: 100vh;",
		"  display: flex;",
		"  justify-content: center;",
		"  align-items: flex-start;",
		"  background: #111111;",
		"}",
		".figma-root {",
		"  position: relative;",
		"  overflow: hidden;",
		"}",
		".figma-group {",
		"  position: absolute;",
		"  inset: 0;",
		"}",
		".figma-text {",
		"  position: absolute;",
		"  margin: 0;",
		"  white-space: pre-line;",
		"}",
		".figma-rect {",
		"  position: absolute;",
		"  box-sizing: border-box;",
		"}",
		".figma-path {",
		"  position: absolute;",
		"  inset: 0;",
		"  width: 100%;",
		"  height: 100%;",
		"  overflow: visible;",
		"  pointer-events: none;",
		"}",
	}, "\n")
}

func rootDimensions(svg *model.SVG) (string, string) {
	if svg.Width != "" && svg.Height != "" {
		return svg.Width, svg.Height
	}

	parts := strings.Fields(svg.ViewBox)
	if len(parts) == 4 {
		return parts[2], parts[3]
	}

	return svg.Width, svg.Height
}

func baselineTop(y, fontSize string) string {
	if y == "" {
		return ""
	}

	size, ok := parseFloat(fontSize)
	if !ok {
		return px(y)
	}

	yValue, ok := parseFloat(y)
	if !ok {
		return px(y)
	}

	return fmt.Sprintf("calc(%.3fpx - %.3fpx)", yValue, size*0.8)
}

func textLineHeight(t model.Text) string {
	if len(t.Tspans) < 2 {
		return "1.2"
	}

	firstY, ok := parseFloat(t.Tspans[0].Y)
	if !ok {
		return "1.2"
	}

	for i := 1; i < len(t.Tspans); i++ {
		nextY, ok := parseFloat(t.Tspans[i].Y)
		if !ok {
			continue
		}

		delta := nextY - firstY
		if delta > 0 {
			return fmt.Sprintf("%.3fpx", delta)
		}
	}

	return "1.2"
}

func parseFloat(value string) (float64, bool) {
	value = strings.TrimSpace(strings.TrimSuffix(value, "px"))
	if value == "" {
		return 0, false
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}
