package geofile

import (
	"bufio"
	"context"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/schema"
)

// wgs84HeightSRID is WGS 84 with a height, which GDAL tells of positions of three numbers.
const wgs84HeightSRID = 4979

var geoJSONTypes = []string{"FeatureCollection", "Feature", typePoint, typeMultiPoint, typeLineString,
	typeMultiLineString, typePolygon, typeMultiPolygon, typeCollection}

// namedCRS is a crs that names a projection: any other may be an address or a path, which GDAL opens.
var namedCRS = regexp.MustCompile(`^(?:urn:ogc:def:crs:[A-Za-z0-9:._]+|[A-Z]+:[A-Za-z0-9]+|CRS84)$`)

// geoJSON reads a GeoJSON, one layer, by the one driver of GDAL.
type geoJSON struct{ data *datafile.Reader }

func (geoJSON) name() string { return "geojson" }

// shared: the questions asked to DuckDB take their places themselves.
func (geoJSON) shared() bool { return true }

func (g geoJSON) layers(ctx context.Context, path string) ([]Layer, error) {
	if err := placed(ctx, g.data, func(ctx context.Context) error { return checkGeoJSON(ctx, path) }); err != nil {
		return nil, broken(ctx, err)
	}
	layer := Layer{Name: "features"}
	err := geoJSONOpening(path, "").describe(ctx, g.data, &layer)
	if isUnbound(err) {
		layer.Columns = nil
		err = g.describeNamed(ctx, path, &layer)
	}
	if err != nil {
		return nil, err
	}
	if layer.SRID != nil && *layer.SRID == wgs84HeightSRID {
		*layer.SRID = wgs84SRID
	}
	return []Layer{layer}, nil
}

// describeNamed describes a file one property of which is named geom, as DuckDB names the geometry: the
// names are asked with the geometry under another one, then the types with none of them.
func (g geoJSON) describeNamed(ctx context.Context, path string, layer *Layer) error {
	var given []string
	renamed := geoJSONOpening(path, ", keep_wkb := true")
	err := g.data.Whole(ctx, "SELECT column_name FROM (DESCRIBE SELECT * FROM "+renamed.source+")", 1,
		func(_ int64, row []any) error {
			name, _ := row[0].(string)
			given = append(given, name)
			return nil
		})
	if err != nil {
		return spatialFailure(err)
	}
	numbered := geoJSONOpening(path, "")
	numbered.source += numberedColumns(len(given))
	numbered.names = given
	return numbered.describe(ctx, g.data, layer)
}

// numberedColumns names the columns of a source by their rank.
func numberedColumns(count int) string {
	named := make([]string, count)
	for i := range named {
		named[i] = "c" + strconv.Itoa(i+1)
	}
	return " AS t(" + strings.Join(named, ", ") + ")"
}

func (g geoJSON) rows(ctx context.Context, path string, layer Layer, visit func([]any) error) error {
	// The moments are asked as they are written: DuckDB drops the offset one is given with.
	written := geoJSONOpening(path, ", open_options := ['DATE_AS_STRING=YES']")
	written.source += numberedColumns(layer.Columns[len(layer.Columns)-1].rank)
	return written.read(ctx, g.data, layer, func(row []any) error {
		for i, one := range layer.Columns {
			text, ok := row[i].(string)
			switch {
			case ok && one.Type == schema.Date:
				row[i] = strings.ReplaceAll(text, "/", "-")
			case ok && one.Type == schema.Instant:
				row[i] = instantOf(strings.ReplaceAll(text, "/", "-"))
			}
		}
		return visit(row)
	})
}

func geoJSONOpening(path, options string) opening {
	return opening{source: "ST_Read(" + duck.Literal(path) + ", allowed_drivers := ['GeoJSON']" + options + ")",
		geometry: geometryColumn}
}

// checkGeoJSON refuses, before GDAL sees it, what is no GeoJSON, a crs that is not a name, wherever it
// is, GDAL reading that of any geometry, and an integer of more than 64 bits, which it would change.
func checkGeoJSON(ctx context.Context, path string) (err error) {
	file, err := os.Open(path) //nolint:gosec // a content, found by its identifier
	if err != nil {
		return fmt.Errorf("open a content: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	text := bufio.NewReader(file)
	if mark, _ := text.Peek(len(byteOrderMark)); string(mark) == byteOrderMark {
		_, _ = text.Discard(len(byteOrderMark))
	}
	decoder := jsontext.NewDecoder(text, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true))
	typed := false
	for seen := 1; ; seen++ {
		if seen%checkedRows == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		token, err := decoder.ReadToken()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		if token.Kind() == '0' && isTooLong(token.String()) {
			return errors.New("an integer of more than 64 bits")
		}
		root, err := checkMember(decoder, token)
		if err != nil {
			return err
		}
		typed = typed || root
	}
	if !typed {
		return datafile.Unreadable(datafile.ReasonFormat, nil)
	}
	return nil
}

// checkMember checks the value of the member a token names, if it names one, and reports the type of the
// root.
func checkMember(decoder *jsontext.Decoder, token jsontext.Token) (root bool, _ error) {
	depth := decoder.StackDepth()
	inside, length := decoder.StackIndex(depth)
	if inside != '{' || length%2 == 0 {
		return false, nil
	}
	key := token.String()
	root = key == "type" && depth == 1
	if !root && key != "crs" {
		return false, nil
	}
	value, err := decoder.ReadValue()
	if err != nil {
		return false, err
	}
	if root && !isGeoJSONType(value) || !root && !isNamed(value) {
		return false, datafile.Unreadable(datafile.ReasonFormat, nil)
	}
	return root, nil
}

func isGeoJSONType(value jsontext.Value) bool {
	var name string
	return json.Unmarshal(value, &name) == nil && slices.Contains(geoJSONTypes, name)
}

func isTooLong(number string) bool {
	_, err := strconv.ParseInt(number, 10, 64)
	return errors.Is(err, strconv.ErrRange)
}

// isNamed reports a crs by name; what is no object is not a crs, but a property.
func isNamed(crs jsontext.Value) bool {
	if crs.Kind() != '{' {
		return true
	}
	var read struct {
		Type       string `json:"type"`
		Properties struct {
			Name string `json:"name"`
		} `json:"properties"`
	}
	return json.Unmarshal(crs, &read) == nil && read.Type == "name" && namedCRS.MatchString(read.Properties.Name)
}
