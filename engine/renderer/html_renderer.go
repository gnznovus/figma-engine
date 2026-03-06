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

func walkGroup(builder *strings.Builder, g model.Group, depth int) {

	tag := mapper.GetTag("group")

	indent := strings.Repeat("  ", depth)

	builder.WriteString(fmt.Sprintf("%s<%s id=\"%s\">\n", indent, tag, g.ID))

	for _, t := range g.Texts {

		textTag := mapper.GetTag("text")

		text := strings.TrimSpace(t.Tspan.Value)

		builder.WriteString(
			fmt.Sprintf("%s  <%s>%s</%s>\n", indent, textTag, text, textTag),
		)

	}

	for _, child := range g.Groups {
		walkGroup(builder, child, depth+1)
	}

	builder.WriteString(fmt.Sprintf("%s</%s>\n", indent, tag))
}
