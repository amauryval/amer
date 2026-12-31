package geofile

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/duckdb/duckdb-go/v2"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// readRank is the column ST_Read makes of the rank of a feature, when the file has none.
const readRank = "OGC_FID"

var spatialProjection = regexp.MustCompile(`^GEOMETRY\('(?:EPSG:([0-9]{1,6})|OGC:CRS84)'\)$`)

// opening is a layer as a question of DuckDB reads it, by one driver of GDAL.
type opening struct {
	source   string
	geometry string // the name given to the geometry, "" for its own
	recoded  recoding
	names    []string // those of the columns when the source gives them others, nil for its own
}

// placed runs what Amer does of a file before DuckDB reads it, in one of the places of the readings and
// within their time.
func placed(ctx context.Context, data *datafile.Reader, work func(context.Context) error) error {
	taken, release, err := data.Place(ctx)
	if err != nil {
		return err
	}
	defer release()
	bounded, stop := context.WithTimeout(taken, datafile.ReadingWait)
	defer stop()
	err = work(bounded)
	switch {
	case err == nil, ctx.Err() != nil:
		return err
	case taken.Err() != nil:
		return datafile.ErrUnavailable
	case errors.Is(bounded.Err(), context.DeadlineExceeded):
		return &datafile.Failure{Code: datafile.CodeTooLong}
	default:
		return err
	}
}

// describe finds the columns, the projection and the number of rows of the layer.
func (o opening) describe(ctx context.Context, data *datafile.Reader, layer *Layer) error {
	taken := names{}
	err := data.Whole(ctx, "SELECT column_name, column_type FROM (DESCRIBE SELECT * FROM "+o.source+")", 2,
		func(rank int64, row []any) error {
			name, _ := row[0].(string)
			kind, _ := row[1].(string)
			if o.names != nil {
				name = o.names[rank-1]
			}
			name = o.recoded.text(name)
			one := Column{Type: spatialType(kind), rank: int(rank)}
			switch {
			case name == readRank:
				return nil
			case strings.HasPrefix(kind, "GEOMETRY"):
				one.Type, layer.SRID = schema.Geometry, spatialSRID(kind)
				if o.geometry != "" {
					name = o.geometry
				}
			}
			if len(layer.Columns) >= maxColumns {
				return datafile.Unreadable(datafile.ReasonContent, errors.New("too many columns"))
			}
			one.Name = taken.unique(name)
			layer.Columns = append(layer.Columns, one)
			return nil
		})
	if err == nil {
		err = data.Whole(ctx, "SELECT count(*) FROM "+o.source, 1, func(_ int64, row []any) error {
			layer.Rows, _ = row[0].(int64)
			return nil
		})
	}
	return spatialFailure(err)
}

// read visits the rows; the columns are asked by their rank among those of the file, so that no name
// of the file is written in the question.
func (o opening) read(ctx context.Context, data *datafile.Reader, layer Layer, visit func([]any) error) error {
	given := make([]string, len(layer.Columns))
	for i, one := range layer.Columns {
		given[i] = "#" + strconv.Itoa(one.rank)
		switch one.Type {
		case schema.Geometry:
			given[i] = "CAST(ST_AsGeoJSON(" + given[i] + ") AS VARCHAR)"
		case schema.Text:
			given[i] = "CAST(" + given[i] + " AS VARCHAR)"
		case schema.JSON:
			given[i] = "CAST(to_json(" + given[i] + ") AS VARCHAR)"
		}
	}
	return spatialFailure(data.Whole(ctx, "SELECT "+strings.Join(given, ", ")+" FROM "+o.source, len(given),
		func(_ int64, row []any) error {
			for i := range row {
				row[i] = spatialValue(row[i], layer.Columns[i].Type)
				if text, ok := row[i].(string); ok {
					row[i] = o.recoded.text(text)
				}
			}
			return visit(row)
		}))
}

// spatialFailure tells the file as the cause of a question that names what DuckDB cannot bind, as two
// columns of one name.
func spatialFailure(err error) error {
	if isUnbound(err) {
		return datafile.Unreadable(datafile.ReasonContent, err)
	}
	return err
}

func isUnbound(err error) bool {
	var failed *duckdb.Error
	return errors.As(err, &failed) && failed.Type == duckdb.ErrorTypeBinder
}

func broken(ctx context.Context, err error) error {
	var system *os.PathError
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.As(err, &system), isOurs(err):
		return err
	default:
		return datafile.Unreadable(datafile.ReasonContent, err)
	}
}

// isOurs reports a failure already told.
func isOurs(err error) bool {
	var failed *datafile.Failure
	var invalid *store.InvalidError
	return errors.As(err, &failed) || errors.As(err, &invalid) || errors.Is(err, disk.ErrFull) ||
		errors.Is(err, datafile.ErrUnavailable)
}

func spatialType(kind string) schema.Type {
	switch {
	case kind == "BOOLEAN":
		return schema.Boolean
	case kind == "INTEGER", kind == "BIGINT", kind == "SMALLINT":
		return schema.Integer
	case kind == "DOUBLE", kind == "FLOAT":
		return schema.Decimal
	case kind == "DATE":
		return schema.Date
	case strings.HasPrefix(kind, "TIMESTAMP"):
		return schema.Instant
	case kind == "JSON", strings.HasSuffix(kind, "[]"):
		return schema.JSON
	default:
		return schema.Text
	}
}

// spatialSRID is the EPSG code of a geometry of DuckDB, nil without one.
func spatialSRID(kind string) *int {
	found := spatialProjection.FindStringSubmatch(kind)
	if found == nil {
		return nil
	}
	srid := wgs84SRID
	if found[1] != "" {
		srid, _ = strconv.Atoi(found[1])
	}
	return &srid
}

func spatialValue(value any, typ schema.Type) any {
	switch v := value.(type) {
	case int32:
		return int64(v)
	case int16:
		return int64(v)
	case float32:
		return float64(v)
	case float64:
		if !finite([]float64{v}) {
			return nil
		}
	case time.Time:
		if typ == schema.Date {
			return v.Format(time.DateOnly)
		}
		return v.UTC().Format(instantLayout)
	case string:
		if typ == schema.Geometry || typ == schema.JSON {
			return json.RawMessage(v)
		}
	}
	return value
}
