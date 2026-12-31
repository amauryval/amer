package export

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"strconv"

	"github.com/amauryval/amer/internal/rules"
)

const crsName = "urn:ogc:def:crs:EPSG::"

// WriteGeoJSON writes the sheet as a FeatureCollection, naming its projection when not WGS 84.
func (s *Sheet) WriteGeoJSON(ctx context.Context, w io.Writer, rows Rows) error {
	out := bufio.NewWriterSize(w, written)
	head := `{"type":"FeatureCollection",`
	if s.srid != wgs84SRID {
		head += `"crs":{"type":"name","properties":{"name":"` + crsName + strconv.Itoa(s.srid) + `"}},`
	}
	if _, err := out.WriteString(head + `"features":[`); err != nil {
		return err
	}
	separator, properties := "\n", s.columns[:len(s.columns)-1]
	var feature bytes.Buffer
	err := s.each(ctx, rows, func(values []any) error {
		feature.Reset()
		feature.WriteString(separator)
		separator = ",\n"
		if err := writeFeature(&feature, properties, values); err != nil {
			return err
		}
		_, err := out.Write(feature.Bytes())
		return err
	})
	if err != nil {
		return err
	}
	if _, err := out.WriteString("\n]}\n"); err != nil {
		return err
	}
	return out.Flush()
}

// writeFeature writes a record, its geometry being the value after those of its properties.
func writeFeature(out *bytes.Buffer, properties []rules.ExportColumn, values []any) error {
	out.WriteString(`{"type":"Feature","geometry":`)
	if text, ok := values[len(properties)].(string); ok && json.Valid([]byte(text)) {
		out.WriteString(text)
	} else {
		out.WriteString("null")
	}
	out.WriteString(`,"properties":{`)
	for i, column := range properties {
		if i > 0 {
			out.WriteByte(',')
		}
		if err := writeMember(out, column, values[i]); err != nil {
			return err
		}
	}
	out.WriteString("}}")
	return nil
}

// writeMember writes one property, a geometry being an object and not its text.
func writeMember(out *bytes.Buffer, column rules.ExportColumn, value any) error {
	if text, ok := value.(string); ok && isGeometry(column) && json.Valid([]byte(text)) {
		value = json.RawMessage(text)
	}
	name, err := encoded(column.Name)
	if err != nil {
		return err
	}
	content, err := encoded(value)
	if err != nil {
		return err
	}
	out.Write(name)
	out.WriteByte(':')
	out.Write(content)
	return nil
}
