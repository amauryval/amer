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
	File      Type = "file"
	Files     Type = "files"
	Geometry  Type = "geometry"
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
	takesAccept
	takesShape
)

// Ability is what the values of a type may be asked in a read.
type Ability int

// The abilities of a type.
const (
	TakesNull     Ability = 1 << iota // whether it is empty
	TakesEquality                     // equal or not to another, and sorted on
	TakesOrder                        // lower or greater than another
	TakesHas                          // whether a list holds a record
	TakesPart                         // whether a text holds a part of one
	TakesBox                          // whether the bounding box of a geometry touches a rectangle

	takesComparisons = TakesNull | TakesEquality | TakesOrder
)

// kind is what a type does; a new type is one more entry of kinds.
type kind struct {
	column    string // the declaration of its column, "" for a list, which has none
	takes     option
	abilities Ability
	list      bool                     // whether it holds several records, in a link table
	convert   func(any) (any, bool)    // a given value into the value of a record
	store     func(any) any            // the value of a record into the stored form
	serve     func(any) any            // the stored form into the value of a record
	parse     func(string) (any, bool) // a text of a query into the stored form, nil when it takes none
	measure   func(any) float64        // what min and max bound
}

func same(value any) any { return value }

var kinds = map[Type]kind{
	"": {convert: convertRaw, store: storeRaw, serve: same},
	Text: {column: declaredText, takes: takesPattern | takesBounds | takesValues, abilities: takesComparisons | TakesPart,
		convert: convertText, store: same, serve: same, parse: parseText,
		measure: func(v any) float64 { return float64(utf8.RuneCountInString(v.(string))) }},
	Integer: {column: declaredInteger, takes: takesBounds | takesValues, abilities: takesComparisons,
		convert: convertInteger, store: same, serve: same, parse: parseInteger,
		measure: func(v any) float64 { return float64(v.(int64)) }},
	Decimal: {column: declaredReal, takes: takesBounds, abilities: takesComparisons,
		convert: convertDecimal, store: same, serve: same, parse: parseDecimal,
		measure: func(v any) float64 { return v.(float64) }},
	Boolean: {column: declaredInteger, abilities: TakesNull | TakesEquality,
		convert: convertBoolean, store: storeBoolean, serve: serveBoolean, parse: parseBoolean},
	Date: {column: declaredText, abilities: takesComparisons,
		convert: convertDate, store: same, serve: same, parse: parseDate},
	Instant: {column: declaredText, abilities: takesComparisons,
		convert: convertInstant, store: same, serve: same, parse: parseInstant},
	JSON: {column: declaredText, abilities: TakesNull, convert: convertJSON, store: storeJSON, serve: serveJSON},
	Relation: {column: declaredText, takes: takesTarget, abilities: TakesNull | TakesEquality,
		convert: convertText, store: same, serve: same, parse: parseText},
	Relations: {takes: takesTarget, abilities: TakesHas, list: true,
		convert: convertList, store: same, serve: serveList, parse: parseText},
	File: {column: declaredText, takes: takesAccept, abilities: TakesNull | TakesEquality,
		convert: convertText, store: same, serve: same, parse: parseText},
	Geometry: {column: declaredText, takes: takesShape, abilities: TakesNull | TakesBox,
		convert: convertGeometry, store: storeJSON, serve: serveJSON},
	Files: {takes: takesAccept, abilities: TakesHas, list: true,
		convert: convertList, store: same, serve: serveList, parse: parseText},
}

// IsList reports whether a field of the type holds several records.
func (t Type) IsList() bool {
	return kinds[t].list
}

// IsReference reports whether a field of the type is a column holding the id of one record.
func (t Type) IsReference() bool {
	return kinds[t].takes&(takesTarget|takesAccept) != 0 && !kinds[t].list
}

// HoldsFiles reports whether a field of the type points at files.
func (t Type) HoldsFiles() bool {
	return kinds[t].takes&takesAccept != 0
}
