package files

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const windowsText = "12€;Œuvre;l’été"

var (
	errRoomRefused = errors.New("no room")
	windowsContent = []byte("12\x80;\x8cuvre;l\x92\xe9t\xe9")
)

type roomSpy struct {
	asked    int64
	released bool
	refusal  error
}

func setupRoom(refusal error) *roomSpy {
	return &roomSpy{refusal: refusal}
}

func (r *roomSpy) take(size int64) (func(), error) {
	r.asked = size
	if r.refusal != nil {
		return nil, r.refusal
	}
	return func() { r.released = true }, nil
}

func versionPath(path, id string) string {
	return filepath.Join(cacheOf(path), id+"-utf8")
}

func entriesOf(t *testing.T, path string) []string {
	t.Helper()
	entries, err := os.ReadDir(cacheOf(path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	require.NoError(t, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func Test_Dir_UTF8(t *testing.T) {
	cases := []struct {
		name     string
		content  []byte
		wantText string
	}{
		{name: "a UTF-8 content", content: []byte("déjà vu")},
		{name: "a two-byte character cut by the first chunk", content: []byte(strings.Repeat("a", 1<<20-1) + "é")},
		{name: "a Windows-1252 content", content: windowsContent, wantText: windowsText},
		{name: "bytes Windows-1252 leaves undefined", content: []byte{0x81, 0x8d, 0x8f, 0x90, 0x9d},
			wantText: strings.Repeat("\uFFFD", 5)},
		{name: "an invalid byte after the first chunk", content: []byte(strings.Repeat("a", 1<<20) + "\xe9"),
			wantText: strings.Repeat("a", 1<<20) + "é"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, path := setupDir(t)
			data := keepOf(t, dir, c.content, "a.csv")

			got, err := dir.UTF8(context.Background(), data.Content, setupRoom(nil).take)

			require.NoError(t, err)
			if c.wantText == "" {
				want, err := dir.Path(data.Content)
				require.NoError(t, err)
				assert.Equal(t, want, got)
				assert.Empty(t, entriesOf(t, path))
				return
			}
			assert.Equal(t, versionPath(path, data.Content), got)
			text, err := os.ReadFile(got)
			require.NoError(t, err)
			assert.Equal(t, c.wantText, string(text))
		})
	}
}

func Test_Dir_UTF8_again(t *testing.T) {
	cases := []struct {
		name     string
		removed  bool
		refuse   bool
		wantMade bool
	}{
		{name: "a version kept, answered when the room refuses", refuse: true},
		{name: "a version removed, made again", removed: true, wantMade: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, path := setupDir(t)
			data := keepOf(t, dir, windowsContent, "a.csv")
			version, err := dir.UTF8(context.Background(), data.Content, setupRoom(nil).take)
			require.NoError(t, err)
			if c.removed {
				require.NoError(t, os.Remove(version))
			}
			room := setupRoom(nil)
			if c.refuse {
				room = setupRoom(errRoomRefused)
			}

			got, err := dir.UTF8(context.Background(), data.Content, room.take)

			require.NoError(t, err)
			assert.Equal(t, versionPath(path, data.Content), got)
			text, err := os.ReadFile(got)
			require.NoError(t, err)
			assert.Equal(t, windowsText, string(text))
			assert.Equal(t, c.wantMade, room.asked > 0)
		})
	}
}

func Test_Dir_UTF8_room(t *testing.T) {
	cases := []struct {
		name         string
		refusal      error
		wantErr      error
		wantReleased bool
	}{
		{name: "a room refused, its error returned and nothing kept", refusal: errRoomRefused, wantErr: errRoomRefused},
		{name: "a room granted, released after the version is written", wantReleased: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, path := setupDir(t)
			data := keepOf(t, dir, windowsContent, "a.csv")
			room := setupRoom(c.refusal)

			_, err := dir.UTF8(context.Background(), data.Content, room.take)

			assert.ErrorIs(t, err, c.wantErr)
			assert.Equal(t, int64(2*len(windowsContent)), room.asked)
			assert.Equal(t, c.wantReleased, room.released)
			if c.wantErr != nil {
				assert.Empty(t, entriesOf(t, path))
			}
		})
	}
}

func Test_Dir_UTF8_failure(t *testing.T) {
	cases := []struct {
		name      string
		content   []byte
		cancelled bool
		unknown   bool
		wantErr   error
	}{
		{name: "a UTF-16 text with a little-endian mark", content: []byte("\xff\xfeh\x00i\x00"), wantErr: ErrNotText},
		{name: "a UTF-16 text with a big-endian mark", content: []byte("\xfe\xff\x00h\x00i"), wantErr: ErrNotText},
		{name: "a text no UTF-8 holding a NUL byte", content: []byte("\x80\x00a"), wantErr: ErrNotText},
		{name: "a cancelled context", content: windowsContent, cancelled: true, wantErr: context.Canceled},
		{name: "an unknown content", unknown: true, wantErr: fs.ErrNotExist},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, path := setupDir(t)
			id := unknownID
			if !c.unknown {
				id = keepOf(t, dir, c.content, "a.csv").Content
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if c.cancelled {
				cancel()
			}

			_, err := dir.UTF8(ctx, id, setupRoom(nil).take)

			assert.ErrorIs(t, err, c.wantErr)
			assert.Empty(t, entriesOf(t, path))
		})
	}
}

func Test_Dir_Clean_utf8(t *testing.T) {
	cases := []struct {
		name     string
		removed  bool
		wantKept bool
	}{
		{name: "a version of a content still there kept", wantKept: true},
		{name: "a version of a content gone removed", removed: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, _ := setupDir(t)
			data := keepOf(t, dir, windowsContent, "a.csv")
			version, err := dir.UTF8(context.Background(), data.Content, setupRoom(nil).take)
			require.NoError(t, err)
			if c.removed {
				require.NoError(t, dir.Remove(data.Content))
			}

			err = dir.Clean(time.Now().Add(-24*time.Hour), func() ([]string, error) { return nil, nil })

			require.NoError(t, err)
			assertPresence(t, version, c.wantKept)
		})
	}
}
