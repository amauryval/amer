package schema

import "fmt"

// The conversions of a text that is exactly what another type holds; %[1]s is the text.
var fromText = map[Type]string{
	Integer: "CASE WHEN json_valid(%[1]s) THEN CASE WHEN json_type(%[1]s) = 'integer' " +
		"AND CAST(CAST(%[1]s AS INTEGER) AS TEXT) = %[1]s THEN CAST(%[1]s AS INTEGER) END END",
	Decimal: "CASE WHEN json_valid(%[1]s) AND trim(%[1]s) = %[1]s THEN CASE WHEN json_type(%[1]s) IN ('integer', 'real') " +
		"AND CAST(%[1]s AS REAL) NOT IN (9e999, -9e999) AND (json_type(%[1]s) = 'real' " +
		"OR CAST(CAST(%[1]s AS REAL) AS INTEGER) = CAST(%[1]s AS INTEGER)) THEN CAST(%[1]s AS REAL) END END",
	Boolean: "CASE %[1]s WHEN 'true' THEN 1 WHEN 'false' THEN 0 END",
	Date:    "CASE WHEN date(%[1]s) = %[1]s THEN %[1]s WHEN %[1]s = date(%[1]s) || 'T00:00:00.000Z' THEN date(%[1]s) END",
	Instant: "CASE WHEN date(%[1]s) = %[1]s THEN %[1]s || 'T00:00:00.000Z' " +
		"WHEN substr(%[1]s, 11, 1) = 'T' AND date(substr(%[1]s, 1, 10)) = substr(%[1]s, 1, 10) " +
		"THEN strftime('%%Y-%%m-%%dT%%H:%%M:%%fZ', %[1]s) END",
}

// The conversions of numbers and booleans, by the type held then the type wanted.
var between = map[Type]map[Type]string{
	Integer: {
		Decimal: "CASE WHEN CAST(CAST(%[1]s AS REAL) AS INTEGER) = %[1]s THEN CAST(%[1]s AS REAL) END",
		Boolean: "CASE WHEN %[1]s IN (0, 1) THEN CAST(%[1]s AS INTEGER) END",
	},
	Decimal: {
		Integer: "CASE WHEN CAST(%[1]s AS INTEGER) = %[1]s THEN CAST(%[1]s AS INTEGER) END",
		Boolean: "CASE WHEN %[1]s IN (0, 1) THEN CAST(%[1]s AS INTEGER) END",
	},
	Boolean: {Integer: "%[1]s", Decimal: "CAST(%[1]s AS REAL)"},
}

var toText = map[Type]string{
	Integer: "CAST(%[1]s AS TEXT)",
	Decimal: "CASE WHEN CAST(CAST(%[1]s AS TEXT) AS REAL) = %[1]s THEN CAST(%[1]s AS TEXT) " +
		"WHEN %[1]s IS NOT NULL THEN printf('%%!.17g', %[1]s) END",
	Boolean: "CASE %[1]s WHEN 1 THEN 'true' WHEN 0 THEN 'false' END",
}

// converted writes a value of one type as the field wanted takes it, NULL when that would lose it. A
// relation is kept only when it points at a record of its target.
func converted(from Type, wanted *Field, value string) string {
	to := wanted.Type
	if to == Relation {
		if from != Relation {
			value = converted(from, &Field{Type: Text}, value)
		}
		return fmt.Sprintf("(SELECT id FROM %s WHERE id = %s)", Quote(wanted.Target), value)
	}
	if to == Geometry {
		return geometrySQL(value, wanted.Shape)
	}
	if from == Relation {
		from = Text
	}
	if from == to || from == Geometry {
		return value
	}
	if to == JSON {
		if pattern, ok := toText[from]; ok {
			return fmt.Sprintf(pattern, value)
		}
		return fmt.Sprintf("CASE WHEN %[1]s IS NOT NULL THEN json_quote(%[1]s) END", value)
	}
	if from == JSON {
		from = Text
		value = fmt.Sprintf("CASE WHEN json_valid(%[1]s) AND json_type(%[1]s) = 'text' "+
			"THEN json_extract(%[1]s, '$') ELSE %[1]s END", value)
	}
	switch {
	case to == Text:
		if pattern, ok := toText[from]; ok {
			return fmt.Sprintf(pattern, value)
		}
		return value
	case from == Date && to == Instant, from == Instant && to == Date, from == Text:
		if pattern, ok := fromText[to]; ok {
			return fmt.Sprintf(pattern, value)
		}
	}
	if pattern, ok := between[from][to]; ok {
		return fmt.Sprintf(pattern, value)
	}
	return sqlNull
}
