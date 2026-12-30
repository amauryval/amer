package demo

import "github.com/amauryval/amer/internal/store"

// The sizes of the diagram of the administration (web/src/views/diagram/cards.ts).
const (
	cardWidth    = 256
	headerHeight = 44
	rowHeight    = 28
	columnGap    = 96
	rowGap       = 32
	margin       = 48
)

// places stacks the cards in columns.
func places(tables []table) map[string]store.Place {
	heights := map[string]int{}
	for _, t := range tables {
		heights[t.name] = headerHeight + (len(t.definition.Fields)+1)*rowHeight
	}
	placed := map[string]store.Place{}
	for column, names := range [][]string{{authors, genres, libraries}, {books, datasets, stocktake}, {loans, readers, proposals}} {
		y := margin
		for _, name := range names {
			placed[name] = store.Place{X: margin + column*(cardWidth+columnGap), Y: y}
			y += heights[name] + rowGap
		}
	}
	return placed
}
