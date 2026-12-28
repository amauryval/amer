package files

import (
	"bytes"
	"encoding/binary"
	"io"
)

const (
	upright = 1

	// partsLimit and exifLimit bound what is looked at of an image for its orientation.
	partsLimit = 1000
	exifLimit  = 64 << 10

	orientationTag = 0x0112
	tiffShort      = 3
	entrySize      = 12
)

var exifPrefix = []byte("Exif\x00\x00")

// orientation is the EXIF orientation of an image, 1 to 8, upright when it says none.
func orientation(mediaType string, content io.ReaderAt) int {
	var exif []byte
	switch mediaType {
	case typeJPEG:
		exif = jpegExif(content)
	case typePNG:
		exif = chunkExif(content, pngLayout)
	case typeWebP:
		exif = chunkExif(content, webpLayout)
	}
	if turn := orientationIn(bytes.TrimPrefix(exif, exifPrefix)); turn > upright && turn <= 8 {
		return turn
	}
	return upright
}

// sideways reports whether the orientation swaps the width and the height.
func sideways(turn int) bool {
	return turn >= 5
}

// jpegExif reads the APP1 segment holding the EXIF, among those before the image itself.
func jpegExif(content io.ReaderAt) []byte {
	const start, app1, scan = 0xFF, 0xE1, 0xDA
	head := make([]byte, 4)
	at := int64(2)
	for range partsLimit {
		if _, err := content.ReadAt(head, at); err != nil || head[0] != start || head[1] == scan {
			return nil
		}
		if head[1] == start {
			at++
			continue
		}
		length := int64(binary.BigEndian.Uint16(head[2:]))
		if length < 2 {
			return nil
		}
		if head[1] == app1 {
			payload := readPart(content, at+4, length-2)
			if bytes.HasPrefix(payload, exifPrefix) {
				return payload
			}
		}
		at += 2 + length
	}
	return nil
}

// layout is how a container of chunks is written: each a header of 8 bytes, its data, then what
// follows it.
type layout struct {
	first  int64
	exif   string
	header func([]byte) (name string, length int64)
	next   func(length int64) int64
}

var (
	pngLayout = layout{
		first: 8,
		exif:  "eXIf",
		header: func(head []byte) (string, int64) {
			return string(head[4:8]), int64(binary.BigEndian.Uint32(head))
		},
		// The data is followed by its checksum.
		next: func(length int64) int64 { return 8 + length + 4 },
	}
	webpLayout = layout{
		first: 12,
		exif:  "EXIF",
		header: func(head []byte) (string, int64) {
			return string(head[:4]), int64(binary.LittleEndian.Uint32(head[4:]))
		},
		// The data of an odd length is padded.
		next: func(length int64) int64 { return 8 + length + length%2 },
	}
)

func chunkExif(content io.ReaderAt, chunks layout) []byte {
	head := make([]byte, 8)
	at := chunks.first
	for range partsLimit {
		if _, err := content.ReadAt(head, at); err != nil {
			return nil
		}
		name, length := chunks.header(head)
		if name == chunks.exif {
			return readPart(content, at+8, length)
		}
		at += chunks.next(length)
	}
	return nil
}

// readPart reads the beginning of a part, nil when it is cut short.
func readPart(content io.ReaderAt, at, length int64) []byte {
	part := make([]byte, min(length, exifLimit))
	if _, err := content.ReadAt(part, at); err != nil {
		return nil
	}
	return part
}

// orientationIn reads the orientation of the first directory of a TIFF structure, 0 when none.
func orientationIn(tiff []byte) int {
	if len(tiff) < 8 {
		return 0
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0
	}
	directory := int64(order.Uint32(tiff[4:]))
	if order.Uint16(tiff[2:]) != 42 || directory < 8 || directory+2 > int64(len(tiff)) {
		return 0
	}
	entries := tiff[directory+2:]
	for range order.Uint16(tiff[directory:]) {
		if len(entries) < entrySize {
			break
		}
		if order.Uint16(entries) == orientationTag && order.Uint16(entries[2:]) == tiffShort {
			return int(order.Uint16(entries[8:]))
		}
		entries = entries[entrySize:]
	}
	return 0
}
