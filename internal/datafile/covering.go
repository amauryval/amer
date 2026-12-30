package datafile

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/amauryval/amer/internal/duck"
)

// box are the expressions reading the edges of a geometry in the columns of a file: xmin, ymin, xmax
// and ymax.
type box [4]string

var edges = [4]string{"xmin", "ymin", "xmax", "ymax"}

// boxesOf reads the covering a GeoParquet tells of its geometry columns, as GeoParquet 1.1 writes it:
// each edge a column and its field.
func boxesOf(geo string) map[string]box {
	var metadata struct {
		Columns map[string]struct {
			Covering struct {
				Box map[string][]string `json:"bbox"`
			} `json:"covering"`
		} `json:"columns"`
	}
	boxes := map[string]box{}
	if json.Unmarshal([]byte(geo), &metadata) != nil {
		return boxes
	}
	for name, told := range metadata.Columns {
		var found box
		complete := true
		for i, edge := range edges {
			path := told.Covering.Box[edge]
			if complete = complete && len(path) == 2; complete {
				found[i] = "TRY_CAST(struct_extract(" + duck.Identifier(path[0]) + ", " + duck.Literal(path[1]) +
					") AS DOUBLE)"
			}
		}
		if complete {
			boxes[name] = found
		}
	}
	return boxes
}

// boxHeld is the covering told when the file holds its columns, nil when none is told or it does not.
func (r *Reader) boxHeld(ctx context.Context, path string, told box) (*box, error) {
	if told[0] == "" {
		return nil, nil
	}
	err := r.read(ctx, r.plain, func(ctx context.Context, conn *sql.Conn) error {
		return scan(ctx, conn, len(told), func([]any) {}, "SELECT "+told[0]+", "+told[1]+", "+told[2]+", "+
			told[3]+" FROM "+parquet(path, false)+" LIMIT 0")
	})
	var failed *Failure
	// The file says a covering it does not hold: it is read without one.
	if errors.As(err, &failed) || isBinding(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &told, nil
}
