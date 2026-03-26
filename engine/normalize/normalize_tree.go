package normalize

import (
	"figma-engine/model"
	"strings"
)

func NormalizeGroup(g *model.Group) {

	g.ID = sanitizeID(g.ID)

	for i := range g.Texts {
		for j := range g.Texts[i].Tspans {
			g.Texts[i].Tspans[j].Value = strings.TrimSpace(g.Texts[i].Tspans[j].Value)
		}
	}

	var cleaned []model.Group

	for i := range g.Groups {

		NormalizeGroup(&g.Groups[i])

		if !isEmptyGroup(&g.Groups[i]) {
			cleaned = append(cleaned, g.Groups[i])
		}
	}

	g.Groups = cleaned
}

func NormalizeSVG(svg *model.SVG) {

	for i := range svg.Groups {
		NormalizeGroup(&svg.Groups[i])
	}

}

func isEmptyGroup(g *model.Group) bool {

	return len(g.Groups) == 0 &&
		len(g.Texts) == 0 &&
		len(g.Rects) == 0
}

func sanitizeID(id string) string {

	id = strings.ToLower(id)
	id = strings.ReplaceAll(id, " ", "-")

	return id
}
