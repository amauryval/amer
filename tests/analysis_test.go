package amer_test

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

func Test_App_Analyze_Closed(t *testing.T) {
	cases := []struct {
		name      string
		afterStop bool
	}{
		{name: "before Run"},
		{name: "after the stop", afterStop: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, logs := setupApp(t, setupOptions(t))
			if c.afterStop {
				_, stop := startApp(t, app, logs)
				require.NoError(t, stop())
			}

			err := app.Analyze(t.Context(), amer.Analysis{Query: "SELECT 1"}, func(*sql.Rows) error { return nil })
			assert.ErrorIs(t, err, amer.ErrClosed)
		})
	}
}

func Test_App_Analyze(t *testing.T) {
	cases := []struct {
		name    string
		asked   amer.Analysis
		wantN   int64
		wantErr error
	}{
		{
			name: "records of a literal keep every digit",
			asked: amer.Analysis{
				Sources: map[string]amer.Source{"items": amer.Records("SELECT ? AS n", int64(9223372036854775807))},
				Query:   "SELECT n FROM items",
			},
			wantN: 9223372036854775807,
		},
		{
			name:    "a question DuckDB refuses",
			asked:   amer.Analysis{Query: "SELEC 1"},
			wantErr: amer.ErrQuestion,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			app, logs := setupApp(t, setupOptions(t))
			startApp(t, app, logs)

			var n int64
			err := app.Analyze(t.Context(), c.asked, func(rows *sql.Rows) error {
				if !rows.Next() {
					return errors.New("no row")
				}
				return rows.Scan(&n)
			})
			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantN, n)
		})
	}
}
