package files

import (
	"bytes"
	"context"
	"image"
	"io"
	"io/fs"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
)

func setupReduce(t *testing.T, dir *Dir, content []byte, name string, width int) (Image, bool) {
	t.Helper()
	return reduceOf(t, dir, keepOf(t, dir, content, name).Content, width)
}

func reduceOf(t *testing.T, dir *Dir, id string, width int) (Image, bool) {
	t.Helper()
	reduced, made, err := dir.Reduce(context.Background(), id, width)
	require.NoError(t, err)
	if made {
		t.Cleanup(func() { assert.NoError(t, reduced.Content.Close()) })
	}
	return reduced, made
}

func bodyOf(t *testing.T, reduced Image) []byte {
	t.Helper()
	_, err := reduced.Content.Seek(0, io.SeekStart)
	require.NoError(t, err)
	body, err := io.ReadAll(reduced.Content)
	require.NoError(t, err)
	return body
}

func decodedOf(t *testing.T, reduced Image) image.Image {
	t.Helper()
	decoded, _, err := image.Decode(bytes.NewReader(bodyOf(t, reduced)))
	require.NoError(t, err)
	return decoded
}

func Test_Dir_Reduce(t *testing.T) {
	cases := []struct {
		name       string
		content    []byte
		fileName   string
		id         string
		width      int
		wantErr    error
		wantMade   bool
		wantType   string
		wantWidth  int
		wantHeight int
	}{
		{name: "a jpeg wider than the width", content: setupJPEG(t, setupQuadrants(1200, 900)), fileName: "a.jpg", width: 512,
			wantMade: true, wantType: "image/jpeg", wantWidth: 512, wantHeight: 384},
		{name: "a jpeg of one line", content: setupJPEG(t, setupQuadrants(600, 1)), fileName: "a.jpg", width: 512,
			wantMade: true, wantType: "image/jpeg", wantWidth: 512, wantHeight: 1},
		{name: "a transparent png", content: setupPNG(t, image.NewNRGBA(image.Rect(0, 0, 1200, 900))), fileName: "a.png", width: 512,
			wantMade: true, wantType: "image/png", wantWidth: 512, wantHeight: 384},
		{name: "an opaque png", content: setupPNG(t, setupQuadrants(1200, 900)), fileName: "a.png", width: 512,
			wantMade: true, wantType: "image/jpeg", wantWidth: 512, wantHeight: 384},
		{name: "a width equal to the asked", content: setupJPEG(t, setupQuadrants(512, 384)), fileName: "a.jpg", width: 512},
		{name: "a narrower image", content: setupJPEG(t, setupQuadrants(400, 300)), fileName: "a.jpg", width: 512},
		{name: "more pixels than the limit", content: setupHeaderPNG(7100, 7100), fileName: "a.png", width: 512},
		{name: "a side over the limit", content: setupHeaderPNG(10001, 10), fileName: "a.png", width: 512},
		{name: "a truncated jpeg", content: setupJPEG(t, setupQuadrants(1200, 900))[:1024], fileName: "a.jpg", width: 512},
		{name: "an id of no content", id: unknownID, width: 512, wantErr: fs.ErrNotExist},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, _ := setupDir(t)
			id := c.id
			if id == "" {
				id = keepOf(t, dir, c.content, c.fileName).Content
			}

			reduced, made, err := dir.Reduce(context.Background(), id, c.width)

			require.ErrorIs(t, err, c.wantErr)
			assert.Equal(t, c.wantMade, made)
			if !made {
				return
			}
			t.Cleanup(func() { assert.NoError(t, reduced.Content.Close()) })
			assert.Equal(t, c.wantType, reduced.Type)
			assert.NoError(t, reduced.CacheFailure)
			decoded := decodedOf(t, reduced)
			assert.Equal(t, c.wantWidth, decoded.Bounds().Dx())
			assert.Equal(t, c.wantHeight, decoded.Bounds().Dy())
		})
	}
}

func Test_Dir_Reduce_busy(t *testing.T) {
	dir, _ := setupDir(t)
	id := keepOf(t, dir, setupJPEG(t, setupQuadrants(1200, 900)), "a.jpg").Content
	for range reductionsEach {
		_, err := dir.slots.Take(t.Context(), "")
		require.NoError(t, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, made, err := dir.Reduce(ctx, id, 512)

	assert.ErrorIs(t, err, context.Canceled)
	assert.False(t, made)

	_, made, err = dir.Reduce(rules.WithVisitor(t.Context(), "b"), id, 512)

	require.NoError(t, err, "another visitor waits for nobody")
	assert.True(t, made)
}
