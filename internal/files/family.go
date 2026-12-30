package files

import (
	"archive/zip"
	"bytes"
	"io"
	"path"
	"strings"
)

// The types of the files that are read as a table.
const (
	TypeCSV     = "text/csv"
	TypeParquet = "application/vnd.apache.parquet"
)

const (
	// entriesLimit and typesLimit bound what is looked at of an archive.
	entriesLimit = 10_000
	typesLimit   = 1 << 20

	officeTypes = "application/vnd.openxmlformats-officedocument."
	openTypes   = "application/vnd.oasis.opendocument."
	typeZip     = "application/zip"
	typeText    = "text/plain"
	typeBytes   = "application/octet-stream"

	contentTypesEntry = "[Content_Types].xml"
	mimetypeEntry     = "mimetype"
)

var (
	compoundMagic = []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}
	compoundTypes = map[string]string{
		".doc": "application/msword",
		".xls": "application/vnd.ms-excel",
		".ppt": "application/vnd.ms-powerpoint",
	}
	textTypes = map[string]string{
		".csv":      TypeCSV,
		".md":       "text/markdown",
		".markdown": "text/markdown",
		".json":     "application/json",
	}
	// declaredTypes are the types an archive may name in its mimetype entry.
	declaredTypes = map[string]bool{
		openTypes + "text":         true,
		openTypes + "spreadsheet":  true,
		openTypes + "presentation": true,
		"application/epub+zip":     true,
	}
	officeFolders = []struct{ folder, mediaType string }{
		{"word/", officeTypes + "wordprocessingml.document"},
		{"xl/", officeTypes + "spreadsheetml.sheet"},
		{"ppt/", officeTypes + "presentationml.presentation"},
	}
)

// toldApart names the type within the family the content was found to be of.
func toldApart(found string, head []byte, name string, content io.ReaderAt, size int64) string {
	extension := strings.ToLower(path.Ext(name))
	switch {
	case found == typeZip:
		return archiveType(content, size)
	case found == typeText:
		if told, known := textTypes[extension]; known {
			return told
		}
	case found == typeBytes && bytes.HasPrefix(head, compoundMagic):
		if told, known := compoundTypes[extension]; known {
			return told
		}
	}
	return found
}

// archiveType is the document an archive holds, typeZip when it is none that is known.
func archiveType(content io.ReaderAt, size int64) string {
	archive, err := zip.NewReader(content, size)
	if err != nil || len(archive.File) > entriesLimit {
		return typeZip
	}
	entries := make(map[string]*zip.File, len(archive.File))
	for _, entry := range archive.File {
		entries[entry.Name] = entry
	}
	if types, office := entries[contentTypesEntry]; office {
		return officeType(types, archive.File)
	}
	if declared, present := entries[mimetypeEntry]; present {
		if value, read := readEntry(declared, typesLimit); read && declaredTypes[string(value)] {
			return string(value)
		}
	}
	return typeZip
}

// officeType leaves a document holding macros an archive.
func officeType(types *zip.File, entries []*zip.File) string {
	declared, read := readEntry(types, typesLimit)
	if !read || bytes.Contains(bytes.ToLower(declared), []byte("macroenabled")) {
		return typeZip
	}
	for _, entry := range entries {
		if strings.EqualFold(path.Base(entry.Name), "vbaProject.bin") {
			return typeZip
		}
	}
	for _, office := range officeFolders {
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name, office.folder) {
				return office.mediaType
			}
		}
	}
	return typeZip
}

// readEntry reads an entry of limit bytes at most, in memory.
func readEntry(entry *zip.File, limit int64) ([]byte, bool) {
	opened, err := entry.Open()
	if err != nil {
		return nil, false
	}
	value, err := io.ReadAll(io.LimitReader(opened, limit+1))
	closed := opened.Close()
	return value, err == nil && closed == nil && int64(len(value)) <= limit
}
