package archives

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func archivesOn(reason string, days ...int) []string {
	var names []string
	for _, day := range days {
		names = append(names, fmt.Sprintf("202612%02dT100000Z-%s.zip", day, reason))
	}
	return names
}

func Test_Surplus(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("ahead", 2*3600)
	t.Cleanup(func() { time.Local = local })
	cases := []struct {
		name   string
		names  []string
		pinned map[string]bool
		want   []string
	}{
		{
			name:  "the last of each of the last days and weeks is kept",
			names: slices.Concat(archivesOn("night", 20, 21, 22, 23, 24, 25, 26, 27, 28, 29), []string{"20261229T200000Z-night.zip"}),
			want:  []string{"20261229T100000Z-night.zip", "20261222T100000Z-night.zip", "20261221T100000Z-night.zip"},
		},
		{
			name:  "the gaps between days do not count",
			names: archivesOn("night", 29, 25, 21, 17, 13, 9, 5, 1),
			want:  []string{"20261201T100000Z-night.zip"},
		},
		{
			name:  "fewer nights than the periods are all kept",
			names: archivesOn("night", 27, 29),
		},
		{
			name:  "the others keep their last five",
			names: archivesOn("asked", 1, 2, 3, 4, 5, 6, 7),
			want:  []string{"20261201T100000Z-asked.zip", "20261202T100000Z-asked.zip"},
		},
		{
			name:   "a pinned one counts for nothing",
			names:  archivesOn("asked", 1, 2, 3, 4, 5, 6, 7),
			pinned: map[string]bool{"20261207T100000Z-asked.zip": true},
			want:   []string{"20261201T100000Z-asked.zip"},
		},
		{
			name:  "unknown names are ignored",
			names: append(archivesOn("asked", 1, 2, 3, 4, 5), "notes.txt", "20261230T100000Z-other.zip"),
		},
		{
			name:  "nights and others are apart",
			names: append(archivesOn("night", 1), archivesOn("asked", 1, 2, 3, 4, 5)...),
		},
		{
			name:  "the last of a local day is kept, not the last of a UTC day",
			names: []string{"20261228T230000Z-night.zip", "20261229T003000Z-night.zip"},
			want:  []string{"20261228T230000Z-night.zip"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.ElementsMatch(t, c.want, Surplus(c.names, c.pinned))
		})
	}
}
