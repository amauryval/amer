package schema

import "unicode/utf8"

// Type is the type of a field; "" is a column of another kind, known but not served.
type Type string

// The field types.
const (
	Text      Type = "text"
	Integer   Type = "integer"
	Decimal   Type = "decimal"
	Boolean   Type = "boolean"
	Date      Type = "date"
	Instant   Type = "instant"
	JSON      Type = "json"
	Relation  Type = "relation"
	Relations Type = "relations"
)

// The declarations of a column a field may be kept in.
const (
	declaredText    = "TEXT"
	declaredInteger = "INTEGER"
	declaredReal    = "REAL"
)

// option is what the block may say of a field of a type.
type option int

const (
	takesPattern option = 1 << iota
	takesBounds
	takesValues
	takesTarget
)

// kind is what a type does; a new type is one more entry of kinds.
type kind struct {
	column     string // the declaration of its column, "" for a list, which has none
	takes      option
	filterable bool
	convert    func(any) (any, bool) // a given value into the value of a record
	store      func(any) any         // the value of a record into the stored form
	serve      func(any) any         // the stored form into the value of a record
	measure    func(any) float64     // what min and max bound
}

func same(value any) any { return value }

var kinds = map[Type]kind{
	"": {convert: convertRaw, store: storeRaw, serve: same},
	Text: {column: declaredText, takes: takesPattern | takesBounds | takesValues, filterable: true,
		convert: convertText, store: same, serve: same,
		measure: func(v any) float64 { return float64(utf8.RuneCountInString(v.(string))) }},
	Integer: {column: declaredInteger, takes: takesBounds | takesValues, filterable: true,
		convert: convertInteger, store: same, serve: same,
		measure: func(v any) float64 { return float64(v.(int64)) }},
	Decimal: {column: declaredReal, takes: takesBounds, filterable: true,
		convert: convertDecimal, store: same, serve: same,
		measure: func(v any) float64 { return v.(float64) }},
	Boolean: {column: declaredInteger, filterable: true, convert: convertBoolean, store: storeBoolean, serve: serveBoolean},
	Date:    {column: declaredText, filterable: true, convert: convertDate, store: same, serve: same},
	Instant: {column: declaredText, filterable: true, convert: convertInstant, store: same, serve: same},
	JSON:    {column: declaredText, convert: convertJSON, store: storeJSON, serve: serveJSON},
	Relation: {column: declaredText, takes: takesTarget, filterable: true,
		convert: convertText, store: same, serve: same},
	Relations: {takes: takesTarget, convert: convertList, store: same, serve: same},
}
