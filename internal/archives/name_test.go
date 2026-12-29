package archives

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func Test_ParseName(t *testing.T) {
	madeAt := time.Date(2026, time.December, 29, 3, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		text   string
		want   Name
		wantOK bool
	}{
		{name: "a night", text: "20261229T030000Z-night.zip", want: Name{MadeAt: madeAt, Reason: Night}, wantOK: true},
		{name: "an asked archive", text: "20261229T030000Z-asked.zip", want: Name{MadeAt: madeAt, Reason: Asked}, wantOK: true},
		{name: "a restore", text: "20261229T030000Z-restore.zip", want: Name{MadeAt: madeAt, Reason: Restore}, wantOK: true},
		{name: "a change", text: "20261229T030000Z-change.zip", want: Name{MadeAt: madeAt, Reason: Change}, wantOK: true},
		{name: "a second of the same instant", text: "20261229T030000Z-night-2.zip", want: Name{MadeAt: madeAt, Reason: Night, Rank: 2}, wantOK: true},
		{name: "other text", text: "notes.txt"},
		{name: "no extension", text: "20261229T030000Z-night"},
		{name: "a parent path", text: "../20261229T030000Z-night.zip"},
		{name: "a path inside a folder", text: "archives/20261229T030000Z-night.zip"},
		{name: "another reason", text: "20261229T030000Z-other.zip"},
		{name: "an impossible month", text: "20261329T030000Z-night.zip"},
		{name: "an impossible hour", text: "20261229T250000Z-night.zip"},
		{name: "a rank of zero", text: "20261229T030000Z-night-0.zip"},
		{name: "a rank of five digits", text: "20261229T030000Z-night-10000.zip"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := ParseName(c.text)

			assert.Equal(t, c.wantOK, ok)
			if !c.wantOK {
				assert.Equal(t, Name{}, got)
				return
			}
			assert.Equal(t, c.want, got)
			assert.Equal(t, c.text, got.String())
		})
	}
}

func Test_Name_String(t *testing.T) {
	cases := []struct {
		name string
		want string
		of   Name
	}{
		{
			name: "a time in another zone is written in UTC",
			of:   Name{MadeAt: time.Date(2026, time.December, 29, 4, 0, 0, 0, time.FixedZone("ahead", 3600)), Reason: Night},
			want: "20261229T030000Z-night.zip",
		},
		{
			name: "a rank of zero has no suffix",
			of:   Name{MadeAt: time.Date(2026, time.December, 29, 3, 0, 0, 0, time.UTC), Reason: Change},
			want: "20261229T030000Z-change.zip",
		},
		{
			name: "a rank above one is written",
			of:   Name{MadeAt: time.Date(2026, time.December, 29, 3, 0, 0, 0, time.UTC), Reason: Night, Rank: 2},
			want: "20261229T030000Z-night-2.zip",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, c.of.String())
		})
	}
}
