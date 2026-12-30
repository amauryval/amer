package datafile

import (
	"encoding/json"
	"math/big"
	"regexp"

	"github.com/amauryval/amer/internal/schema"
)

// maxExact is the largest integer every reader of JSON keeps exact.
const maxExact = 1 << 53

// unwritable matches a text of JSON, then what DuckDB writes of a number JSON does not carry.
var unwritable = regexp.MustCompile(`"(?:\\.|[^"\\])*"|-?(?:NaN|nan|Infinity|inf)`)

// served is a value scanned as the caller receives it.
func served(value any, typ schema.Type) any {
	switch v := value.(type) {
	case int64:
		if v > maxExact || v < -maxExact {
			return float64(v)
		}
	case *big.Int:
		return served(exactOrNot(v), typ)
	case float64:
		if typ == schema.Integer {
			return v
		}
	case string:
		if typ == schema.JSON || typ == schema.Geometry {
			return document(v)
		}
	}
	return value
}

func exactOrNot(v *big.Int) any {
	if v.IsInt64() {
		return v.Int64()
	}
	number, _ := new(big.Float).SetInt(v).Float64()
	return number
}

func document(text string) any {
	written := unwritable.ReplaceAllStringFunc(text, func(found string) string {
		if found[0] == '"' {
			return found
		}
		return "null"
	})
	if !json.Valid([]byte(written)) {
		return nil
	}
	return json.RawMessage(written)
}
