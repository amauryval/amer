package geofile

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
)

const (
	wgs84SRID = 4326
	// geometryColumn is the name of the geometry of the formats that give it none.
	geometryColumn = "geometry"
	// maxColumns bounds the columns of a layer, as those of a table of SQLite.
	maxColumns    = 2000
	instantLayout = "2006-01-02T15:04:05.000Z"
	zonelessTime  = "2006-01-02T15:04:05"
	checkedRows   = 1000
)

// names gives each column a name no other of the layer has, a number following one taken.
type names map[string]bool

func (n names) unique(name string) string {
	given := name
	for i := 2; n[given]; i++ {
		given = name + "_" + strconv.Itoa(i)
	}
	n[given] = true
	return given
}

// picked are the ranks of the columns wanted in the rows of a layer, and those to give as text.
type picked struct {
	at     []int
	asText []bool
}

func (l Layer) pick(wanted []datafile.Wanted) (picked, error) {
	p := picked{at: make([]int, len(wanted)), asText: make([]bool, len(wanted))}
	for i, one := range wanted {
		at := l.column(one.Column)
		if at < 0 {
			return p, fmt.Errorf("the layer has no column %q", one.Column)
		}
		p.at[i], p.asText[i] = at, one.Type == schema.Text && l.Columns[at].Type != schema.Text
	}
	return p, nil
}

func (p picked) of(row []any) []any {
	values := make([]any, len(p.at))
	for i, at := range p.at {
		values[i] = row[at]
		if p.asText[i] {
			values[i] = textOf(row[at])
		}
	}
	return values
}

// textOf writes a value as a text, a document as its JSON.
func textOf(value any) any {
	switch v := value.(type) {
	case nil, string:
		return v
	case json.RawMessage:
		return string(v)
	default:
		written, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(written)
	}
}

// instantOf writes a moment as the records give theirs; a text that is none is left to be refused.
func instantOf(text string) string {
	for _, layout := range []string{time.RFC3339Nano, zonelessTime, "2006-01-02 15:04:05Z07:00", time.DateTime} {
		if moment, err := time.Parse(layout, text); err == nil {
			return moment.UTC().Format(instantLayout)
		}
	}
	return text
}

func sridDocument(srid *int) json.RawMessage {
	if srid == nil {
		return json.RawMessage("null")
	}
	return json.RawMessage(strconv.Itoa(*srid))
}

// emitter counts the rows visited and gives up the reading with the context.
func emitter(ctx context.Context, visit func([]any) error) func([]any) error {
	seen := 0
	return func(row []any) error {
		if seen++; seen%checkedRows == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		return visit(row)
	}
}

func stem(name string) string {
	if at := strings.LastIndexByte(name, '.'); at > 0 {
		return name[:at]
	}
	return name
}
