package store

import (
	"database/sql/driver"

	"modernc.org/sqlite"

	"github.com/amauryval/amer/internal/rules"
)

// The driver gives a function registered here to every connection opened afterwards, once per process.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction(rules.FoldFunction, 1, fold)
}

// fold answers NULL for what is no text, which then holds no part.
func fold(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
	text, ok := args[0].(string)
	if !ok {
		return nil, nil
	}
	return rules.Fold(text), nil
}
