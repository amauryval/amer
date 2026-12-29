package archives

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/store"
)

func Test_Archives_Content(t *testing.T) {
	archive := agoName(2, Asked)
	cases := []struct {
		name       string
		held       where
		target     string
		wantFile   bool
		wantStream bool
		wantErr    error
	}{
		{name: "an archive of the disk", held: where{disk: true}, wantFile: true},
		{name: "an archive of the storage in clear", held: where{storage: true}, wantStream: true},
		{name: "an unknown name", target: unknownArchive, wantErr: store.ErrNotFound},
		{name: "a name that is no archive", target: "notes.txt", wantErr: store.ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			a, _, _ := setupHeld(t, archive, c.held)
			target := archive
			if c.target != "" {
				target = c.target
			}

			download, err := a.Content(t.Context(), target)

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, target, download.Name)
			assert.Equal(t, c.wantFile, download.File != nil)
			assert.Equal(t, c.wantStream, download.Stream != nil)
			var source io.Reader = download.File
			if download.Stream != nil {
				source = download.Stream
			}
			content, err := io.ReadAll(source)
			require.NoError(t, err)
			assert.Equal(t, archiveBytes(archive), content)
			assert.NoError(t, download.Close())
		})
	}
}
