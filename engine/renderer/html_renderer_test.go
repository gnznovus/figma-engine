package renderer

import (
	"strings"
	"testing"

	"figma-engine/model"
)

func TestRenderHTMLIncludesEscapedTextAndRectangles(t *testing.T) {
	svg := &model.SVG{
		ViewBox: "0 0 1920 1080",
		Groups: []model.Group{
			{
				ID: "frame-1",
				Texts: []model.Text{
					{
						Fill:       "#ffffff",
						FontFamily: "Poppins",
						FontSize:   "16",
						FontWeight: "500",
						Tspans: []model.Tspan{
							{X: "10", Y: "20", Value: "Hello <World>"},
							{X: "10", Y: "40", Value: "Second Line"},
						},
					},
				},
				Rects: []model.Rect{
					{X: "1", Y: "2", Width: "3", Height: "4", Fill: "#111111", Stroke: "#ffffff", StrokeWidth: "1", RX: "8"},
				},
				Paths: []model.Path{
					{D: "M1 1L2 2Z", Fill: "#cccccc", FillRule: "evenodd", ClipRule: "evenodd"},
				},
			},
		},
	}

	html := RenderHTML(svg)

	assertContains(t, html, "<!DOCTYPE html>")
	assertContains(t, html, ".figma-page {")
	assertContains(t, html, `.figma-group {`)
	assertContains(t, html, `.figma-path {`)
	assertContains(t, html, `id="figma-root"`)
	assertContains(t, html, `class="figma-root"`)
	assertContains(t, html, "width:1920px")
	assertContains(t, html, "height:1080px")
	assertContains(t, html, `id="frame-1"`)
	assertContains(t, html, `class="figma-group"`)
	assertContains(t, html, "Hello &lt;World&gt;")
	assertContains(t, html, "Second Line")
	assertContains(t, html, "font-family:Poppins")
	assertContains(t, html, "line-height:20.000px")
	assertContains(t, html, `width:3px; height:4px;`)
	assertContains(t, html, "border-radius:8px")
	assertContains(t, html, `d="M1 1L2 2Z"`)
	assertContains(t, html, `fill-rule="evenodd"`)
	assertNotContains(t, html, `style=""`)
}

func assertContains(t *testing.T, output, expected string) {
	t.Helper()
	if !strings.Contains(output, expected) {
		t.Fatalf("expected output to contain %q\noutput:\n%s", expected, output)
	}
}

func assertNotContains(t *testing.T, output, expected string) {
	t.Helper()
	if strings.Contains(output, expected) {
		t.Fatalf("expected output not to contain %q\noutput:\n%s", expected, output)
	}
}
