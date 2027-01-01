package settings

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Default(t *testing.T) {
	assert.Equal(t, Values{TileRate: 1200, ExportRate: 10, ExportConcurrent: 5, SocketConcurrent: 100, ArchiveKeepDays: 7, ArchiveKeepWeeks: 4, ArchiveKeepOthers: 5, UnheldDays: 1, JobHistory: 20, MaxFileMB: 50, ArchiveEvery: 1, ArchiveAt: "03:00", RateLimit: 300, MapStyle: "https://tiles.openfreemap.org/styles/liberty"}, Default())
}

func Test_Values_MapOrigin(t *testing.T) {
	cases := []struct {
		name   string
		values Values
		want   string
	}{
		{name: "a tile address", values: Values{MapStyle: "https://a.test:8443/t/{z}/{x}/{y}.png"}, want: "https://a.test:8443"},
		{name: "none", want: ""},
		{name: "the default", values: Default(), want: "https://tiles.openfreemap.org"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, c.values.MapOrigin())
		})
	}
}

func Test_Values_MaxFileBytes(t *testing.T) {
	cases := []struct {
		name   string
		values Values
		want   int64
	}{
		{name: "the default", values: Default(), want: 52428800},
		{name: "one mebibyte", values: Values{MaxFileMB: 1}, want: 1 << 20},
		{name: "the largest", values: Values{MaxFileMB: 10240}, want: 10240 << 20},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, c.values.MaxFileBytes())
		})
	}
}
