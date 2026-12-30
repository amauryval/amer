package store

import (
	"database/sql/driver"
	"encoding/json"

	"modernc.org/sqlite"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// The driver gives a function registered here to every connection opened afterwards, once per process.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction(rules.FoldFunction, 1, fold)
	sqlite.MustRegisterDeterministicScalarFunction(rules.SearchFunction, 2, holds)
	sqlite.MustRegisterDeterministicScalarFunction(schema.GeometryFunction, 2, geometry)
	sqlite.MustRegisterDeterministicScalarFunction(schema.BoxFunction, 1, boundingBox)
}

// fold answers NULL for what is no text, which then holds no part.
func fold(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	text, ok := args[0].(string)
	if !ok {
		return nil, nil
	}
	return rules.Fold(text), nil
}

// holds answers false for what is no text.
func holds(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	text, isText := args[0].(string)
	words, asked := args[1].(string)
	return isText && asked && rules.Holds(text, words), nil
}

// boundingBox answers [[xmin,xmax,ymin,ymax]], one row for json_each, NULL for what has no box.
func boundingBox(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	text, _ := args[0].(string)
	box, ok := schema.BoxOf(text)
	if !ok {
		return nil, nil
	}
	written, err := json.Marshal([][]float64{{box.XMin, box.XMax, box.YMin, box.YMax}})
	return string(written), err
}

// geometry answers NULL for what is no geometry of the shape asked.
func geometry(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	text, isText := args[0].(string)
	shape, asked := args[1].(string)
	if !isText || !asked {
		return nil, nil
	}
	if stored, ok := schema.GeometryOf(text, schema.Shape(shape)); ok {
		return stored, nil
	}
	return nil, nil
}
