package geofile

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/amauryval/amer/internal/schema"
)

const (
	elementPlacemark = "Placemark"
	elementName      = "name"
)

// kml reads the placemarks of a KML, a layer by folder or document holding some. Links are not
// followed, and no entity is declared.
type kml struct{}

func (kml) name() string { return "kml" }

func (kml) shared() bool { return false }

func kmlColumns() []Column {
	return []Column{{Name: "name", Type: schema.Text}, {Name: "description", Type: schema.Text},
		{Name: geometryColumn, Type: schema.Geometry}}
}

func (kml) layers(ctx context.Context, path string) ([]Layer, error) {
	rows := map[int]int64{}
	named, err := walkKML(ctx, path, func(folder int, _ []any) error {
		rows[folder]++
		return nil
	})
	if err != nil {
		return nil, err
	}
	taken := names{}
	var layers []Layer
	for folder, name := range named {
		if count := rows[folder]; count > 0 {
			if name == "" {
				name = "layer_" + strconv.Itoa(len(layers)+1)
			}
			layers = append(layers, kmlLayer(taken.unique(name), count, folder))
		}
	}
	if len(layers) == 0 {
		layers = []Layer{kmlLayer("layer_1", 0, 0)}
	}
	return layers, nil
}

func kmlLayer(name string, rows int64, folder int) Layer {
	srid := wgs84SRID
	return Layer{Name: name, Rows: rows, Columns: kmlColumns(), SRID: &srid, at: folder}
}

func (kml) rows(ctx context.Context, path string, layer Layer, visit func([]any) error) error {
	emit := emitter(ctx, visit)
	_, err := walkKML(ctx, path, func(folder int, row []any) error {
		if folder != layer.at {
			return nil
		}
		return emit(row)
	})
	return err
}

// kmlWalk is a reading of a KML: the folders met, the first being the file itself, and where it is.
type kmlWalk struct {
	decoder *xml.Decoder
	visit   func(folder int, row []any) error
	named   []string
	inside  []int    // the folders open
	open    []string // the elements open
}

// walkKML visits the placemarks with the rank of their folder, and gives the names of the folders.
func walkKML(ctx context.Context, path string, visit func(int, []any) error) (_ []string, err error) {
	file, err := os.Open(path) //nolint:gosec // a content, found by its identifier
	if err != nil {
		return nil, fmt.Errorf("open a content: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	w := &kmlWalk{decoder: xml.NewDecoder(file), visit: visit, named: []string{""}, inside: []int{0}}
	w.decoder.CharsetReader = charsetReader
	for seen := 1; ; seen++ {
		if seen%checkedRows == 0 && ctx.Err() != nil {
			return nil, ctx.Err()
		}
		token, err := w.decoder.Token()
		if errors.Is(err, io.EOF) {
			return w.named, nil
		}
		if err != nil {
			return nil, err
		}
		if err := w.take(token); err != nil {
			return nil, err
		}
	}
}

func isFolder(element string) bool {
	return element == "Folder" || element == "Document"
}

func (w *kmlWalk) take(token xml.Token) error {
	switch element := token.(type) {
	case xml.StartElement:
		return w.start(element)
	case xml.EndElement:
		if isFolder(element.Name.Local) {
			w.inside = w.inside[:len(w.inside)-1]
		}
		w.open = w.open[:len(w.open)-1]
	}
	return nil
}

func (w *kmlWalk) start(element xml.StartElement) error {
	folder := w.inside[len(w.inside)-1]
	named := element.Name.Local == elementName && len(w.open) > 0 && isFolder(w.open[len(w.open)-1])
	switch {
	case element.Name.Local == elementPlacemark:
		var placemark kmlNode
		if err := w.decoder.DecodeElement(&placemark, &element); err != nil {
			return err
		}
		return w.visit(folder, placemark.row())
	case named:
		var name string
		if err := w.decoder.DecodeElement(&name, &element); err != nil {
			return err
		}
		w.named[folder] = strings.TrimSpace(name)
		return nil
	case isFolder(element.Name.Local):
		w.inside = append(w.inside, len(w.named))
		w.named = append(w.named, "")
	}
	w.open = append(w.open, element.Name.Local)
	return nil
}

// kmlNode is a placemark or one of its geometries.
type kmlNode struct {
	XMLName     xml.Name
	Name        *string   `xml:"name"`
	Description *string   `xml:"description"`
	Coordinates string    `xml:"coordinates"`
	Outer       []kmlRing `xml:"outerBoundaryIs"`
	Inner       []kmlRing `xml:"innerBoundaryIs"`
	Nodes       []kmlNode `xml:",any"`
}

type kmlRing struct {
	Rings []struct {
		Coordinates string `xml:"coordinates"`
	} `xml:"LinearRing"`
}

func (n kmlNode) row() []any {
	row := []any{written(n.Name), written(n.Description), nil}
	var parts []shaped
	for _, one := range n.Nodes {
		parts = append(parts, one.geometries()...)
	}
	switch {
	case len(parts) == 1 && !slices.ContainsFunc(n.Nodes, isMulti):
		row[2] = document(parts[0])
	case len(parts) > 0:
		row[2] = document(*gathered(parts))
	}
	return row
}

func isMulti(n kmlNode) bool { return n.XMLName.Local == "MultiGeometry" }

func written(text *string) any {
	if text == nil {
		return nil
	}
	return strings.TrimSpace(*text)
}

// geometries are those of an element, several for a MultiGeometry, none for another element.
func (n kmlNode) geometries() []shaped {
	switch n.XMLName.Local {
	case typePoint:
		var position any = []float64{}
		if at := positions(n.Coordinates); len(at) == 1 {
			position = at[0]
		}
		return []shaped{{Type: typePoint, Coordinates: position}}
	case typeLineString, "LinearRing":
		return []shaped{{Type: typeLineString, Coordinates: positions(n.Coordinates)}}
	case typePolygon:
		var rings []any
		for _, boundary := range slices.Concat(n.Outer, n.Inner) {
			for _, ring := range boundary.Rings {
				rings = append(rings, positions(ring.Coordinates))
			}
		}
		return []shaped{{Type: typePolygon, Coordinates: rings}}
	case "MultiGeometry":
		var parts []shaped
		for _, one := range n.Nodes {
			parts = append(parts, one.geometries()...)
		}
		return parts
	default:
		return nil
	}
}

// positions reads the tuples of coordinates, longitude first; one that is none is left empty, to be
// refused.
func positions(text string) [][]float64 {
	fields := strings.Fields(text)
	read := make([][]float64, len(fields))
	for i, tuple := range fields {
		for _, part := range strings.Split(tuple, ",") {
			number, err := strconv.ParseFloat(part, 64)
			if err != nil {
				read[i] = []float64{}
				break
			}
			read[i] = append(read[i], number)
		}
		if !finite(read[i]) {
			read[i] = []float64{}
		}
	}
	return read
}

// charsetReader reads the charsets of one byte a KML may declare besides UTF-8.
func charsetReader(charset string, input io.Reader) (io.Reader, error) {
	switch strings.ToLower(charset) {
	case "utf-8", "us-ascii":
		return input, nil
	case "iso-8859-1", "windows-1252":
		return &latin{input: input}, nil
	default:
		return nil, fmt.Errorf("unknown charset %q", charset)
	}
}

type latin struct {
	input   io.Reader
	pending []byte
}

func (l *latin) Read(p []byte) (int, error) {
	if len(l.pending) == 0 {
		read := make([]byte, max(1, len(p)/utf8.UTFMax))
		n, err := l.input.Read(read)
		for _, b := range read[:n] {
			l.pending = utf8.AppendRune(l.pending, rune(b))
		}
		if len(l.pending) == 0 {
			return 0, err
		}
	}
	n := copy(p, l.pending)
	l.pending = l.pending[n:]
	return n, nil
}
