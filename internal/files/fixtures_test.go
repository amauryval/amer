package files

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/store"
)

const unknownID = "0190a6a4-6b5e-7c1a-9d3f-2e4b5c6d7e8f"

var (
	webpOf = []byte{
		0x52, 0x49, 0x46, 0x46, 0x16, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x58,
		0x0a, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x02, 0x00, 0x00, 0x01, 0x00, 0x00,
	}
	compoundOf = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1, 0, 0, 0, 0, 0, 0, 0, 0}
)

type member struct{ name, body string }

func setupDir(t *testing.T) (*Dir, string) {
	t.Helper()
	workDir := t.TempDir()
	dir, err := Open(workDir)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, dir.Close()) })
	return dir, filepath.Join(workDir, directory)
}

func keepOf(t *testing.T, dir *Dir, content []byte, name string) store.FileData {
	t.Helper()
	data, err := dir.Keep(bytes.NewReader(content), name)
	require.NoError(t, err)
	return data
}

func digestOf(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func imageOf() image.Image {
	return image.NewRGBA(image.Rect(0, 0, 3, 2))
}

func pngOf(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, imageOf()))
	return buf.Bytes()
}

func jpegOf(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, imageOf(), nil))
	return buf.Bytes()
}

func gifOf(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, gif.Encode(&buf, imageOf(), nil))
	return buf.Bytes()
}

func ftypOf(brand string) []byte {
	return []byte("\x00\x00\x00\x10ftyp" + brand + "\x00\x00\x00\x00")
}

func zipOf(t *testing.T, members ...member) []byte {
	t.Helper()
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	for _, m := range members {
		entry, err := archive.Create(m.name)
		require.NoError(t, err)
		_, err = entry.Write([]byte(m.body))
		require.NoError(t, err)
	}
	require.NoError(t, archive.Close())
	return buf.Bytes()
}
