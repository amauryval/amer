package store

import (
	"encoding/json"
	"fmt"
	"maps"

	"github.com/amauryval/amer/internal/schema"
)

// The types corrected of the columns of a data file are one JSON text of its record, by name.

func readCorrections(kept string) (map[string]schema.Type, error) {
	columns := map[string]schema.Type{}
	if kept == "" {
		return columns, nil
	}
	if err := json.Unmarshal([]byte(kept), &columns); err != nil {
		return nil, fmt.Errorf("read the types of the columns of a file: %w", err)
	}
	return columns, nil
}

// correctedColumns is the text kept once the corrections are applied, nil when none is left.
func correctedColumns(kept string, corrections map[string]*schema.Type) (any, error) {
	columns, err := readCorrections(kept)
	if err != nil {
		return nil, err
	}
	maps.DeleteFunc(columns, func(name string, _ schema.Type) bool {
		given, asked := corrections[name]
		return asked && given == nil
	})
	for name, given := range corrections {
		if given != nil {
			columns[name] = *given
		}
	}
	if len(columns) == 0 {
		return nil, nil
	}
	content, err := json.Marshal(columns)
	if err != nil {
		return nil, fmt.Errorf("write the types of the columns of a file: %w", err)
	}
	return string(content), nil
}
