package files

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Dir_Keep_type(t *testing.T) {
	const (
		openText   = "application/vnd.oasis.opendocument.text"
		openSheet  = "application/vnd.oasis.opendocument.spreadsheet"
		openSlides = "application/vnd.oasis.opendocument.presentation"
		word       = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
		sheet      = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		slides     = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
	)
	contentTypes := member{contentTypesEntry, "<Types/>"}
	parquet := []byte("PAR1 a parquet body PAR1")
	cases := []struct {
		name     string
		content  []byte
		fileName string
		wantType string
	}{
		{name: "an svg", content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), fileName: "a.svg", wantType: "image/svg+xml"},
		{name: "an svg after a byte order mark", content: []byte("\ufeff<svg/>"), fileName: "a.svg", wantType: "image/svg+xml"},
		{name: "an svg after blanks", content: []byte("\n  \t<svg/>"), fileName: "a.svg", wantType: "image/svg+xml"},
		{name: "an svg after an xml declaration", content: []byte(`<?xml version="1.0"?><svg/>`), fileName: "a.svg", wantType: "image/svg+xml"},
		{name: "an svg after a comment", content: []byte("<!-- c --><svg/>"), fileName: "a.svg", wantType: "image/svg+xml"},
		{name: "an svg after a doctype", content: []byte("<!DOCTYPE svg><svg/>"), fileName: "a.svg", wantType: "image/svg+xml"},
		{name: "a root named svgx", content: []byte("<svgx/>"), fileName: "a.xml", wantType: "text/plain"},
		{name: "an html page holding an svg", content: []byte("<!DOCTYPE html><html><svg/></html>"), fileName: "a.html", wantType: "text/html"},
		{name: "an avif", content: ftypOf("avif"), fileName: "a.avif", wantType: "image/avif"},
		{name: "a heic", content: ftypOf("heic"), fileName: "a.heic", wantType: "image/heic"},
		{name: "a mif1", content: ftypOf("mif1"), fileName: "a.heif", wantType: "image/heic"},
		{name: "a quicktime", content: ftypOf("qt  "), fileName: "a.mov", wantType: "video/quicktime"},
		{name: "an m4a", content: ftypOf("M4A "), fileName: "a.m4a", wantType: "audio/mp4"},
		{name: "a word document", content: zipOf(t, contentTypes, member{"word/document.xml", "<w/>"}), fileName: "a.docx", wantType: word},
		{name: "a spreadsheet", content: zipOf(t, contentTypes, member{"xl/workbook.xml", "<x/>"}), fileName: "a.xlsx", wantType: sheet},
		{name: "a presentation", content: zipOf(t, contentTypes, member{"ppt/presentation.xml", "<p/>"}), fileName: "a.pptx", wantType: slides},
		{name: "an OpenDocument text", content: zipOf(t, member{mimetypeEntry, openText}), fileName: "a.odt", wantType: openText},
		{name: "an OpenDocument spreadsheet", content: zipOf(t, member{mimetypeEntry, openSheet}), fileName: "a.ods", wantType: openSheet},
		{name: "an OpenDocument presentation", content: zipOf(t, member{mimetypeEntry, openSlides}), fileName: "a.odp", wantType: openSlides},
		{name: "an epub", content: zipOf(t, member{mimetypeEntry, "application/epub+zip"}), fileName: "a.epub", wantType: "application/epub+zip"},
		{name: "a macro-enabled document", fileName: "a.docm", wantType: "application/zip",
			content: zipOf(t, member{contentTypesEntry, "application/vnd.ms-word.document.macroEnabled.main+xml"}, member{"word/document.xml", "<w/>"})},
		{name: "a document holding a VBA project", fileName: "a.docx", wantType: "application/zip",
			content: zipOf(t, contentTypes, member{"word/document.xml", "<w/>"}, member{"word/vbaProject.bin", "x"})},
		{name: "an unknown mimetype", content: zipOf(t, member{mimetypeEntry, "application/x-unknown"}), fileName: "a.bin", wantType: "application/zip"},
		{name: "a truncated zip", fileName: "a.docx", wantType: "application/zip",
			content: zipOf(t, contentTypes, member{"word/document.xml", "<w/>"})[:40]},
		{name: "a mimetype entry over 1 MiB", fileName: "a.odt", wantType: "application/zip",
			content: zipOf(t, member{mimetypeEntry, openText + strings.Repeat(" ", 1<<20)})},
		{name: "a plain zip named as a word document", content: zipOf(t, member{"a.txt", "x"}), fileName: "a.docx", wantType: "application/zip"},
		{name: "an OLE file named .doc", content: compoundOf, fileName: "a.doc", wantType: "application/msword"},
		{name: "an OLE file named .xls", content: compoundOf, fileName: "a.xls", wantType: "application/vnd.ms-excel"},
		{name: "an OLE file named .ppt", content: compoundOf, fileName: "a.ppt", wantType: "application/vnd.ms-powerpoint"},
		{name: "an OLE file with no known name", content: compoundOf, fileName: "a.bin", wantType: "application/octet-stream"},
		{name: "text named .csv", content: []byte("a,b\n1,2\n"), fileName: "a.csv", wantType: "text/csv"},
		{name: "text named .CSV", content: []byte("a,b\n1,2\n"), fileName: "A.CSV", wantType: "text/csv"},
		{name: "text named .md", content: []byte("# title"), fileName: "a.md", wantType: "text/markdown"},
		{name: "text named .markdown", content: []byte("# title"), fileName: "a.markdown", wantType: "text/markdown"},
		{name: "text named .json", content: []byte("{}"), fileName: "a.json", wantType: "application/json"},
		{name: "text with no known name", content: []byte("hello"), fileName: "a", wantType: "text/plain"},
		{name: "a png named .csv", content: pngOf(t), fileName: "a.csv", wantType: "image/png"},
		{name: "an html page named .csv", content: []byte("<!DOCTYPE html><html></html>"), fileName: "a.csv", wantType: "text/html"},
		{name: "a parquet named .bin", content: parquet, fileName: "a.bin", wantType: "application/vnd.apache.parquet"},
		{name: "a parquet named .csv", content: parquet, fileName: "a.csv", wantType: "application/vnd.apache.parquet"},
		{name: "a mark at the start alone", content: []byte("PAR1 some text here"), fileName: "a", wantType: "text/plain"},
		{name: "a mark at the end alone", content: []byte("some text here PAR1"), fileName: "a", wantType: "text/plain"},
		{name: "a content of the mark alone", content: []byte("PAR1"), fileName: "a", wantType: "text/plain"},
		{name: "random bytes", content: []byte{0x00, 0x9f, 0x92, 0x96, 0x01, 0xfe, 0xff}, fileName: "a.bin", wantType: "application/octet-stream"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, _ := setupDir(t)

			data := keepOf(t, dir, c.content, c.fileName)

			assert.Equal(t, c.wantType, data.Type)
		})
	}
}

func Test_Dir_Keep_dimensions(t *testing.T) {
	cases := []struct {
		name       string
		content    []byte
		fileName   string
		wantWidth  int64
		wantHeight int64
	}{
		{name: "a png", content: pngOf(t), fileName: "a.png", wantWidth: 3, wantHeight: 2},
		{name: "a jpeg", content: jpegOf(t), fileName: "a.jpg", wantWidth: 3, wantHeight: 2},
		{name: "a gif", content: gifOf(t), fileName: "a.gif", wantWidth: 3, wantHeight: 2},
		{name: "a webp", content: webpOf, fileName: "a.webp", wantWidth: 3, wantHeight: 2},
		{name: "a truncated png", content: pngOf(t)[:20], fileName: "a.png"},
		{name: "a jpeg turned sideways", content: setupOrientedJPEG(t, 3, 2, "II", 6), fileName: "a.jpg", wantWidth: 2, wantHeight: 3},
		{name: "a png turned sideways", content: setupPNGExif(t, imageOf(), setupTIFF("MM", 0x2A, 0x0112, 3, 8)), fileName: "a.png", wantWidth: 2, wantHeight: 3},
		{name: "a webp turned sideways", content: setupWebPExif(setupTIFF("II", 0x2A, 0x0112, 3, 6)), fileName: "a.webp", wantWidth: 2, wantHeight: 3},
		{name: "a text", content: []byte("hello"), fileName: "a.txt"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir, _ := setupDir(t)

			data := keepOf(t, dir, c.content, c.fileName)

			assert.Equal(t, c.wantWidth, data.Width)
			assert.Equal(t, c.wantHeight, data.Height)
		})
	}
}
