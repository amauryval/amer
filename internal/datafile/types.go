package datafile

import (
	"fmt"
	"strings"

	"github.com/amauryval/amer/internal/duck"
	"github.com/amauryval/amer/internal/schema"
)

// corrected are the types a column of a CSV may be given.
var corrected = []schema.Type{schema.Text, schema.Integer, schema.Decimal, schema.Boolean, schema.Date,
	schema.Instant}

// CorrectedTypes are the types a column of a CSV may be corrected to.
func CorrectedTypes() []schema.Type {
	return corrected
}

// The formats a day and a moment are read in besides ISO 8601, the day before the month.
var (
	dayFormats = []string{"%Y-%m-%d", "%d/%m/%y", "%d/%m/%Y", "%d-%m-%y", "%d-%m-%Y", "%Y/%m/%d", "%d.%m.%Y"}
	// A day given for a moment is its first instant.
	momentFormats = append([]string{"%d/%m/%Y %H:%M:%S", "%d/%m/%Y %H:%M", "%d-%m-%Y %H:%M:%S",
		"%Y/%m/%d %H:%M:%S"}, dayFormats...)
)

// boundedDay keeps the days and moments JSON writes with a year of four digits.
func boundedDay(value string) string {
	return fmt.Sprintf("CASE WHEN isfinite(%[1]s) AND year(%[1]s) BETWEEN 0 AND 9999 THEN %[1]s END", value)
}

func finite(value string) string {
	return fmt.Sprintf("CASE WHEN isfinite(%[1]s) THEN %[1]s END", value)
}

func formats(found string, others []string) string {
	all := make([]string, 0, len(others)+1)
	if found != "" {
		all = append(all, duck.Literal(found))
	}
	for _, format := range others {
		all = append(all, duck.Literal(format))
	}
	return "[" + strings.Join(all, ", ") + "]"
}

// cast reads the text of a CSV column as a value of the type, NULL for one that does not fit.
func (d *dialect) cast(name string, typ schema.Type) string {
	raw := duck.Identifier(name)
	text := "trim(" + raw + ")"
	switch typ {
	case schema.Integer:
		return fmt.Sprintf("CASE WHEN regexp_full_match(%[1]s, '[+-]?[0-9]+([.,]0*)?') "+
			"THEN TRY_CAST(regexp_replace(%[1]s, '[.,]0*$', '') AS BIGINT) END", text)
	case schema.Decimal:
		return finite("TRY_CAST(replace(" + text + ", ',', '.') AS DOUBLE)")
	case schema.Boolean:
		return "TRY_CAST(" + text + " AS BOOLEAN)"
	case schema.Date:
		return boundedDay(fmt.Sprintf("CAST(try_strptime(%s, %s) AS DATE)", text, formats(d.date, dayFormats)))
	case schema.Instant:
		return boundedDay(fmt.Sprintf("date_trunc('millisecond', coalesce("+
			"TRY_CAST(%[1]s AS TIMESTAMPTZ) AT TIME ZONE 'UTC', CAST(try_strptime(%[1]s, %[2]s) AS TIMESTAMP)))",
			text, formats(d.instant, momentFormats)))
	default:
		return raw
	}
}

// parquetColumn is the type of a field for a column of a Parquet, and how its value is read as one.
func parquetColumn(name, kind string) (schema.Type, string) {
	switch {
	case isGeometry(kind):
		return schema.Geometry, name
	case strings.HasSuffix(kind, "]"), strings.HasPrefix(kind, "STRUCT"), strings.HasPrefix(kind, "MAP"),
		strings.HasPrefix(kind, "UNION"), kind == "JSON", kind == "VARIANT":
		return schema.JSON, "to_json(" + name + ")"
	case strings.HasPrefix(kind, "DECIMAL") && strings.HasSuffix(kind, ",0)"):
		// Without decimals it is an integer, kept exact.
		return schema.Integer, "CAST(" + name + " AS HUGEINT)"
	case strings.HasPrefix(kind, "DECIMAL"):
		return schema.Decimal, "CAST(" + name + " AS DOUBLE)"
	case strings.HasPrefix(kind, "TIMESTAMP"):
		if strings.HasSuffix(kind, "WITH TIME ZONE") {
			name = "(" + name + " AT TIME ZONE 'UTC')"
		}
		return schema.Instant, boundedDay("date_trunc('millisecond', CAST(" + name + " AS TIMESTAMP))")
	}
	switch kind {
	case "BOOLEAN":
		return schema.Boolean, name
	case "BIGINT":
		return schema.Integer, name
	case "TINYINT", "SMALLINT", "INTEGER", "UTINYINT", "USMALLINT", "UINTEGER":
		return schema.Integer, "CAST(" + name + " AS BIGINT)"
	case "UBIGINT":
		return schema.Integer, "CAST(" + name + " AS HUGEINT)"
	case "DOUBLE":
		return schema.Decimal, finite(name)
	case "FLOAT":
		// Through its text, so that 0.1 stays 0.1.
		return schema.Decimal, finite("CAST(CAST(" + name + " AS VARCHAR) AS DOUBLE)")
	case "DATE":
		return schema.Date, boundedDay(name)
	case textKind:
		return schema.Text, name
	case "BLOB":
		return schema.Text, "base64(" + name + ")"
	default:
		return schema.Text, "CAST(" + name + " AS VARCHAR)"
	}
}

// shown writes a typed value as the records give theirs.
func shown(value string, typ schema.Type) string {
	switch typ {
	case schema.Date:
		return "strftime(" + value + ", '%Y-%m-%d')"
	case schema.Instant:
		return "strftime(" + value + ", '%Y-%m-%dT%H:%M:%S.%gZ')"
	case schema.Geometry:
		return "CAST(ST_AsGeoJSON(" + value + ") AS VARCHAR)"
	case schema.JSON:
		return "CAST(" + value + " AS VARCHAR)"
	default:
		return value
	}
}
