package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupFilesListened(tb testing.TB, spy *listenerSpy) *Store {
	tb.Helper()
	opts := setupFilesOptions(tb)
	opts.Listener = spy
	return setupStore(tb, opts)
}

func Test_Listener_Files(t *testing.T) {
	cases := []struct {
		name    string
		private bool
		edit    FileEdit
		want    bool
	}{
		{name: "a public file renamed", edit: FileEdit{Name: ptr("b.png")}, want: true},
		{name: "a private file renamed", private: true, edit: FileEdit{Name: ptr("b.png")}},
		{name: "a private file made public", private: true, edit: FileEdit{Private: ptr(false)}, want: true},
		{name: "a public file made private", edit: FileEdit{Private: ptr(true)}, want: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			spy := &listenerSpy{}
			s := setupFilesListened(t, spy)
			id := setupFile(t, s, admin, c.private)
			setupHeld(t, s, "open cover", id)
			before := len(spy.written)

			_, err := s.UpdateFile(context.Background(), admin, id, 0, c.edit)

			require.NoError(t, err)
			assert.Equal(t, []map[string]bool{{"items": c.want}}, spy.written[before:])
		})
	}
}

func Test_Listener_FilesCreated(t *testing.T) {
	spy := &listenerSpy{}
	s := setupFilesListened(t, spy)
	before := len(spy.written)

	setupFile(t, s, admin, false)

	assert.Empty(t, spy.written[before:])
}
