package renderer

import (
	"fmt"
	"strings"

	"figma-engine/engine/mapper"
	"figma-engine/model"
)

func RenderHTML(svg *model.SVG) string {

	var builder strings.Builder

	builder.WriteString("<!DOCTYPE html>\n")
	builder.WriteString("<html>\n<body>\n\n")

	for _, g := range svg.Groups {
		walkGroup(&builder, g, 0)
	}

	builder.WriteString("\n</body>\n</html>")

	return builder.String()
}

func renderText(builder *strings.Builder, t model.Text, depth int) {

	indent := strings.Repeat("  ", depth)

	text := strings.TrimSpace(t.Tspan.Value)

	builder.WriteString(fmt.Sprintf(
		`%s<p style="position:absolute; left:%spx; top:%spx;">%s</p>`+"\n",
		indent,
		t.Tspan.X,
		t.Tspan.Y,
		text,
	))
}

func renderRect(builder *strings.Builder, r model.Rect, depth int) {

	indent := strings.Repeat("  ", depth)

	rectTag := mapper.GetTag("rect")

	style := fmt.Sprintf(
		"position:absolute; left:%spx; top:%spx; width:%spx; height:%spx;",
		r.X,
		r.Y,
		r.Width,
		r.Height,
	)

	builder.WriteString(
		fmt.Sprintf(
			"%s<%s style=\"%s\"></%s>\n",
			indent,
			rectTag,
			style,
			rectTag,
		),
	)

}

func walkGroup(builder *strings.Builder, g model.Group, depth int) {

	tag := mapper.GetTag("group")

	indent := strings.Repeat("  ", depth)

	style := "position:relative;"

	builder.WriteString(
		fmt.Sprintf("%s<%s id=\"%s\" style=\"%s\">\n",
			indent,
			tag,
			g.ID,
			style,
		),
	)

	for _, t := range g.Texts {
		renderText(builder, t, depth+1)
	}

	for _, r := range g.Rects {
		renderRect(builder, r, depth+1)
	}

	for _, child := range g.Groups {
		walkGroup(builder, child, depth+1)
	}

	builder.WriteString(
		fmt.Sprintf("%s</%s>\n", indent, tag),
	)
}
