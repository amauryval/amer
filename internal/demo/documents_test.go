package demo

import (
	"bytes"
	"path"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_bookDocuments(t *testing.T) {
	var holders, both, extracts, sheets, documents int
	for rank := range bookCount {
		held := bookDocuments(rank)
		documents += len(held)
		switch {
		case len(held) == 2:
			holders++
			both++
		case len(held) == 1 && strings.HasPrefix(held[0].name, "extrait-"):
			holders++
			extracts++
		case len(held) == 1:
			holders++
			sheets++
		}
	}
	assert.Equal(t, 50, holders)
	assert.Equal(t, 17, both)
	assert.Equal(t, 17, extracts)
	assert.Equal(t, 16, sheets)
	assert.Equal(t, 67, documents)
}

func Test_bookDocuments_order(t *testing.T) {
	held := bookDocuments(1)

	require.Len(t, held, 2)
	assert.True(t, strings.HasPrefix(held[0].name, "extrait-"))
	assert.Equal(t, ".txt", path.Ext(held[0].name))
	assert.True(t, strings.HasPrefix(held[1].name, "fiche-"))
	assert.Equal(t, ".pdf", path.Ext(held[1].name))
}

func Test_sheetOf(t *testing.T) {
	sheet := sheetOf("Titre")

	assert.True(t, bytes.HasPrefix(sheet, []byte("%PDF-")))
	assert.Contains(t, string(sheet), "Fiche : Titre")
}
