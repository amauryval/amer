// Package export writes the records of a table as one file: CSV, GeoJSON or Parquet.
package export

import (
	"bytes"
	"context"
	"encoding/json"
	"slices"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// Format is that of an exported file, which is also its extension.
type Format string

// The formats.
const (
	CSV     Format = "csv"
	GeoJSON Format = "geojson"
	Parquet Format = "parquet"
)

// wgs84SRID is the projection of a GeoJSON asked in no other.
const wgs84SRID = 4326

// The separators of a CSV, the semicolon being that of the spreadsheets that write a decimal with a
// comma.
const (
	Comma     = "comma"
	Semicolon = "semicolon"
)

// Separators are all of them.
func Separators() []string {
	return []string{Comma, Semicolon}
}

// CSVOptions says how a CSV is written.
type CSVOptions struct {
	// Raw leaves the texts a spreadsheet would run as they are.
	Raw bool
	// Semicolon separates the cells by one, the decimals being written with a comma.
	Semicolon bool
}

// Formats are all of them.
func Formats() []Format {
	return []Format{CSV, GeoJSON, Parquet}
}

// ContentType is the media type of a file of the format.
func (f Format) ContentType() string {
	switch f {
	case CSV:
		return "text/csv; charset=utf-8"
	case GeoJSON:
		return "application/geo+json"
	default:
		return "application/vnd.apache.parquet"
	}
}

// Rows gives to visit the stored values of the columns of every record, in a slice it may reuse.
type Rows func(ctx context.Context, columns []rules.ExportColumn, visit func([]any) error) error

// Convert converts geometries to another projection.
type Convert func(ctx context.Context, to *schema.Projection) error

// Sheet is what one file holds.
type Sheet struct {
	format Format
	// columns end with the geometry of a GeoJSON, the others being the properties.
	columns []rules.ExportColumn
	srid    int // the projection the geometries are written in, 0 for their own
	convert Convert
}

// NewSheet lays out the file of a format, geometry naming that of a GeoJSON, "" for the only one.
func NewSheet(format Format, query *rules.ExportQuery, geometry string,
	convert Convert,
) (*Sheet, []schema.Problem) {
	s := &Sheet{format: format, columns: query.Columns, srid: query.SRID, convert: convert}
	if format != GeoJSON {
		return s, nil
	}
	drawn, problems := drawnGeometry(query.Geometries, geometry)
	if problems != nil {
		return nil, problems
	}
	s.columns = slices.DeleteFunc(slices.Clone(query.Columns), func(c rules.ExportColumn) bool {
		return c.Field == drawn.Field
	})
	s.columns = append(s.columns, drawn)
	if s.srid == 0 {
		s.srid = wgs84SRID
	}
	return s, nil
}

func drawnGeometry(geometries []rules.ExportColumn, name string) (rules.ExportColumn, []schema.Problem) {
	var p schema.Problems
	switch {
	case len(geometries) == 0:
		p.Add(ParamFormat, schema.CodeValues, map[string]any{"values": []Format{CSV, Parquet}})
	case name == "" && len(geometries) == 1:
		return geometries[0], nil
	case name == "":
		p.Add(ParamGeometry, schema.CodeRequired, nil)
	default:
		at := slices.IndexFunc(geometries, func(c rules.ExportColumn) bool { return c.Name == name })
		if at >= 0 {
			return geometries[at], nil
		}
		p.Unknown(ParamGeometry)
	}
	return rules.ExportColumn{}, p
}

// The parameters of an export beside those of a list.
const (
	ParamFormat   = "format"
	ParamGeometry = "geometry"
	ParamRaw      = "raw"
	// ParamSeparator is that of the cells of a CSV.
	ParamSeparator = "separator"
)

// Geospatial reports whether the file holds a geometry.
func (s *Sheet) Geospatial() bool {
	return slices.ContainsFunc(s.columns, isGeometry)
}

func isGeometry(c rules.ExportColumn) bool {
	return c.Field.Type == schema.Geometry
}

// moved reports whether the column is a geometry to convert.
func (s *Sheet) moved(c rules.ExportColumn) bool {
	return isGeometry(c) && s.srid != 0 && s.srid != c.Field.SRID
}

// Check tells, before anything is written, whether the geometries can be converted as asked and,
// for a Parquet, described in their projection.
func (s *Sheet) Check(ctx context.Context) error {
	moved := &schema.Projection{SRID: s.srid}
	for _, column := range s.columns {
		if s.moved(column) {
			// No geometry: the projection of the column is all that is asked about.
			moved.Add("", column.Field.SRID, false)
		}
	}
	if len(moved.Geometries) > 0 {
		if err := s.convert(ctx, moved); err != nil {
			return err
		}
	}
	if s.format != Parquet {
		return nil
	}
	for _, column := range s.columns {
		if isGeometry(column) && !s.moved(column) {
			if err := s.convert(ctx, &schema.Projection{SRID: column.Field.SRID}); err != nil {
				return err
			}
		}
	}
	return nil
}

// encoded writes a value in JSON as it is, no character escaped for HTML.
func encoded(value any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}
