package parser

import (
	"path/filepath"
	"testing"
)

func TestParseSVGReadsNestedGroupsAndText(t *testing.T) {
	path := filepath.Join("testdata", "sample.svg")

	svg, err := ParseSVG(path)
	if err != nil {
		t.Fatalf("ParseSVG returned error: %v", err)
	}

	if len(svg.Groups) != 1 {
		t.Fatalf("expected 1 top-level group, got %d", len(svg.Groups))
	}

	root := svg.Groups[0]
	if root.ID != "Frame 1" {
		t.Fatalf("expected root id %q, got %q", "Frame 1", root.ID)
	}

	if len(root.Groups) != 1 {
		t.Fatalf("expected nested child group, got %d", len(root.Groups))
	}

	if len(root.Texts) != 1 {
		t.Fatalf("expected one text node, got %d", len(root.Texts))
	}
}
