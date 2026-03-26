package normalize

import (
	"testing"

	"figma-engine/model"
)

func TestNormalizeSVGSanitizesIDsAndRemovesEmptyGroups(t *testing.T) {
	svg := &model.SVG{
		Groups: []model.Group{
			{
				ID: "Hero Head",
				Texts: []model.Text{
					{Tspans: []model.Tspan{{Value: "  Hello World  "}}},
				},
				Groups: []model.Group{
					{ID: "Empty Child"},
					{ID: "CTA Group", Texts: []model.Text{{Tspans: []model.Tspan{{Value: "  Click  "}}}}},
				},
			},
		},
	}

	NormalizeSVG(svg)

	if got := svg.Groups[0].ID; got != "hero-head" {
		t.Fatalf("expected sanitized root id, got %q", got)
	}

	if got := svg.Groups[0].Texts[0].Tspans[0].Value; got != "Hello World" {
		t.Fatalf("expected trimmed text, got %q", got)
	}

	if len(svg.Groups[0].Groups) != 1 {
		t.Fatalf("expected empty child group to be removed, got %d child groups", len(svg.Groups[0].Groups))
	}

	if got := svg.Groups[0].Groups[0].ID; got != "cta-group" {
		t.Fatalf("expected sanitized child id, got %q", got)
	}
}
