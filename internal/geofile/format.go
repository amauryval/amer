package geofile

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	headSize = 100
	// maxGeoJSON is the largest GeoJSON read, which is read whole.
	maxGeoJSON = 200 << 20
	// prologSize bounds what is read before the root element of a text.
	prologSize = 1 << 16

	sqliteMagic   = "SQLite format 3\x00"
	appIDAt       = 68
	zipMagic      = "PK\x03\x04"
	byteOrderMark = "\ufeff"
)

var geoPackageIDs = []string{"GPKG", "GP10", "GP11"}

// formatOf tells the format of a content from what it holds, never from its name or its type.
func (r *Reader) formatOf(path string) (_ format, err error) {
	file, err := os.Open(path) //nolint:gosec // a content, found by its identifier
	if err != nil {
		return nil, fmt.Errorf("open a content: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	info, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("measure a content: %w", err)
	}
	head := make([]byte, prologSize)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, fmt.Errorf("read a content: %w", err)
	}
	head = head[:n]
	switch {
	case isGeoPackage(head):
		return geoPackage{data: r.data}, nil
	case bytes.HasPrefix(head, []byte(zipMagic)) && r.archived.holdsShapefile(path):
		return &shapefile{data: r.data, archived: r.archived}, nil
	}
	text := bytes.TrimLeft(bytes.TrimPrefix(head, []byte(byteOrderMark)), " \t\r\n")
	switch {
	case bytes.HasPrefix(text, []byte("{")):
		return geoJSON{data: r.data}, small(info.Size())
	case bytes.HasPrefix(text, []byte("<")) && isKML(text):
		return kml{}, nil
	}
	return nil, datafile.Unreadable(datafile.ReasonFormat, nil)
}

func small(size int64) error {
	if size <= maxGeoJSON {
		return nil
	}
	return tooLarge(maxGeoJSON)
}

func tooLarge(limit int64) error {
	var problems schema.Problems
	problems.Add(pathSize, schema.CodeMax, map[string]any{"max": limit})
	return &store.InvalidError{Problems: problems}
}

func isGeoPackage(head []byte) bool {
	if len(head) < headSize || string(head[:len(sqliteMagic)]) != sqliteMagic {
		return false
	}
	id := make([]byte, 4)
	binary.BigEndian.PutUint32(id, binary.BigEndian.Uint32(head[appIDAt:]))
	for _, one := range geoPackageIDs {
		if string(id) == one {
			return true
		}
	}
	return false
}

// isKML reports whether the root element of an XML is kml.
func isKML(start []byte) bool {
	decoder := xml.NewDecoder(bytes.NewReader(start))
	decoder.CharsetReader = charsetReader
	for {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		if element, ok := token.(xml.StartElement); ok {
			return element.Name.Local == "kml"
		}
	}
}
