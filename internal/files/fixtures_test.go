package files

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"path/filepath"
	"slices"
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
	return setupPNG(t, imageOf())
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

var (
	red    = color.NRGBA{R: 255, A: 255}
	green  = color.NRGBA{G: 255, A: 255}
	blue   = color.NRGBA{B: 255, A: 255}
	yellow = color.NRGBA{R: 255, G: 255, A: 255}
)

const pngIHDREnd = 33

func setupQuadrants(width, height int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	colours := [2][2]color.NRGBA{{red, green}, {blue, yellow}}
	for y := range height {
		for x := range width {
			img.SetNRGBA(x, y, colours[y*2/height][x*2/width])
		}
	}
	return img
}

func setupJPEG(t *testing.T, img image.Image, segments ...[]byte) []byte {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, jpeg.Encode(&out, img, &jpeg.Options{Quality: 100}))
	content := out.Bytes()
	return slices.Concat(content[:2], bytes.Join(segments, nil), content[2:])
}

func setupPNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	return buf.Bytes()
}

func setupPNGExif(t *testing.T, img image.Image, tiff []byte) []byte {
	t.Helper()
	content := setupPNG(t, img)
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(tiff)))
	chunk = append(chunk, "eXIf"...)
	chunk = append(chunk, tiff...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(chunk[4:]))
	return slices.Concat(content[:pngIHDREnd], chunk, content[pngIHDREnd:])
}

func setupHeaderPNG(width, height uint32) []byte {
	header := binary.BigEndian.AppendUint32(nil, width)
	header = binary.BigEndian.AppendUint32(header, height)
	header = append(header, 8, 6, 0, 0, 0)
	chunk := append([]byte("IHDR"), header...)
	return slices.Concat(
		[]byte("\x89PNG\r\n\x1a\n"),
		binary.BigEndian.AppendUint32(nil, uint32(len(header))),
		chunk,
		binary.BigEndian.AppendUint32(nil, crc32.ChecksumIEEE(chunk)),
	)
}

func setupSegment(marker byte, payload []byte) []byte {
	segment := []byte{0xFF, marker}
	segment = binary.BigEndian.AppendUint16(segment, uint16(len(payload)+2))
	return append(segment, payload...)
}

func setupExif(tiff []byte) []byte {
	return setupSegment(0xE1, append([]byte("Exif\x00\x00"), tiff...))
}

func setupTIFF(mark string, magic, tag, kind, value uint16) []byte {
	var order binary.AppendByteOrder = binary.LittleEndian
	if mark == "MM" {
		order = binary.BigEndian
	}
	tiff := order.AppendUint16([]byte(mark), magic)
	tiff = order.AppendUint32(tiff, 8)
	tiff = order.AppendUint16(tiff, 1)
	tiff = order.AppendUint16(tiff, tag)
	tiff = order.AppendUint16(tiff, kind)
	tiff = order.AppendUint32(tiff, 1)
	tiff = order.AppendUint16(tiff, value)
	tiff = append(tiff, 0, 0)
	return order.AppendUint32(tiff, 0)
}

func setupOrientedJPEG(t *testing.T, width, height int, mark string, turn uint16) []byte {
	t.Helper()
	return setupJPEG(t, setupQuadrants(width, height), setupExif(setupTIFF(mark, 0x2A, 0x0112, 3, turn)))
}

func setupWebPExif(tiff []byte) []byte {
	content := slices.Clone(webpOf)
	content[20] |= 0x08
	content = append(content, "EXIF"...)
	content = binary.LittleEndian.AppendUint32(content, uint32(len(tiff)))
	content = append(content, tiff...)
	binary.LittleEndian.PutUint32(content[4:], uint32(len(content)-8))
	return content
}
