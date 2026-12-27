package store

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Store_Schema_Restart(t *testing.T) {
	cases := []struct {
		name    string
		restart bool
	}{
		{name: "reopening with nothing pending gives the same schema"},
		{name: "a restart gives the same schema", restart: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			first := setupStore(t, setupOptions(dir, setupTreeSeries()))
			want := setupSchema(first)
			require.NoError(t, first.Close())
			second := setupStore(t, setupOptions(dir, setupTreeSeries()))
			assert.Equal(t, want, setupSchema(second))
		})
	}
}

func Test_Store_Schema_Dropped(t *testing.T) {
	cases := []struct {
		name    string
		restart bool
	}{
		{name: "a table created again has no rule left"},
		{name: "a table created again has no rule left after a restart", restart: true},
	}
	series := setupSeries(
		setupTable("items", "title TEXT"),
		`/* amer {"tables":{"items":{"api":true,"fields":{"title":{"type":"text","max":3}}}}} */`,
		"DROP TABLE items;",
		setupTable("items", "title TEXT"),
	)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			first := setupStore(t, setupOptions(dir, series))
			require.NotNil(t, setupSchema(first).Tables["items"])
			if c.restart {
				require.NoError(t, first.Close())
				first = setupStore(t, setupOptions(dir, series))
			}
			items := setupSchema(first).Tables["items"]
			assert.False(t, items.API)
			assert.Nil(t, items.Field("title").Max)
		})
	}
}

func Test_Store_Schema_Component(t *testing.T) {
	cases := []struct {
		name   string
		series []Series
	}{
		{
			name: "a project block applies over a component's table",
			series: []Series{
				setupComponent("lib", setupTable("lib_items", "title TEXT")),
				setupSeries(`/* amer {"tables":{"lib_items":{"api":true,"fields":{"title":{"type":"text","max":3}}}}} */`),
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupOptions(t.TempDir(), c.series...))
			table := setupSchema(s).Tables["lib_items"]
			require.NotNil(t, table)
			assert.True(t, table.API)
			assert.Equal(t, 3.0, *table.Field("title").Max)
		})
	}
}
