package amer_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

func Test_App_archiveChange(t *testing.T) {
	cases := []struct {
		name        string
		migrations  fstest.MapFS
		wantRunErr  bool
		wantReasons []string
	}{
		{name: "a pending component file on an existing database", migrations: setupMigrations("notes_items"),
			wantReasons: []string{"change"}},
		{name: "a failing component file", migrations: fstest.MapFS{"0001_notes.sql": {Data: []byte("CREATE TABLE")}},
			wantRunErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupOptions(t)
			app, logs := setupApp(t, options)
			app.Plug(amer.Component{Name: "notes", Migrations: c.migrations})

			if c.wantRunErr {
				require.Error(t, app.Run(t.Context()))
			} else {
				_, stop := startApp(t, app, logs)
				require.NoError(t, stop())
			}

			listed, err := app.ListArchives(t.Context())
			require.NoError(t, err)
			var reasons []string
			for _, archive := range listed {
				reasons = append(reasons, archive.Reason)
			}
			assert.Equal(t, c.wantReasons, reasons)
		})
	}
}
