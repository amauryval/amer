package schema

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"time"
)

var versionName = regexp.MustCompile(`^v[1-9][0-9]{0,8}$`)

// Version is a contract of an API over the tables, named v1, v2 and on.
type Version struct {
	Name string `json:"name"`
	VersionContent
}

// VersionContent is whether a version is served, since when it is deprecated and what it serves.
type VersionContent struct {
	On           bool           `json:"on"`
	DeprecatedAt *time.Time     `json:"deprecated_at"` // nil while it is not deprecated
	Tables       []VersionTable `json:"tables"`
}

// VersionTable is a table as a version serves it: under Name, the table Table, for the operations
// it allows.
type VersionTable struct {
	Name   string         `json:"name"`
	Table  string         `json:"table"`
	Allows []string       `json:"allows" enums:"read,create,update,delete"`
	Fields []VersionField `json:"fields"`
}

// VersionField is a field as a version serves it: under Name, the field Field.
type VersionField struct {
	Name  string `json:"name"`
	Field string `json:"field"`
}

// VersionName is the name of the version of a number.
func VersionName(number int) string {
	return "v" + strconv.Itoa(number)
}

// VersionNumber is the number a version's name holds, false when it is no such name.
func VersionNumber(name string) (int, bool) {
	if !versionName.MatchString(name) {
		return 0, false
	}
	number, err := strconv.Atoi(name[1:])
	return number, err == nil
}

// Table returns what the content serves under name.
func (c VersionContent) Table(name string) (VersionTable, bool) {
	i := slices.IndexFunc(c.Tables, func(t VersionTable) bool { return t.Name == name })
	if i < 0 {
		return VersionTable{}, false
	}
	return c.Tables[i], true
}

// Serving returns how the content serves the table.
func (c VersionContent) Serving(table string) (VersionTable, bool) {
	i := slices.IndexFunc(c.Tables, func(t VersionTable) bool { return t.Table == table })
	if i < 0 {
		return VersionTable{}, false
	}
	return c.Tables[i], true
}

// Equal reports two contents serving the same, deprecated or not.
func (c VersionContent) Equal(other VersionContent) bool {
	c.DeprecatedAt, other.DeprecatedAt = nil, nil
	return sameJSON(c, other)
}

// DecodeVersionTables reads the tables of a version; unknown keys and trailing data are refused.
func DecodeVersionTables(data []byte) ([]VersionTable, error) {
	var tables []VersionTable
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&tables); err != nil {
		return nil, fmt.Errorf("invalid tables: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, fmt.Errorf("invalid tables: data after the JSON value")
	}
	return normalizedTables(tables), nil
}

// normalizedTables writes an empty list as such, never as null.
func normalizedTables(tables []VersionTable) []VersionTable {
	if tables == nil {
		return []VersionTable{}
	}
	for i := range tables {
		if tables[i].Fields == nil {
			tables[i].Fields = []VersionField{}
		}
	}
	return tables
}

// decodeVersion reads what a block says of a version, nil when it deletes it.
func decodeVersion(data json.RawMessage) (*VersionContent, error) {
	if isNull(data) {
		return nil, nil
	}
	keys, err := object(data, "on", "deprecated_at", "tables")
	if err != nil {
		return nil, err
	}
	content := &VersionContent{}
	if keys["on"] == nil || keys["tables"] == nil {
		return nil, fmt.Errorf("on and tables are expected")
	}
	if err := value(keys, "on", &content.On); err != nil {
		return nil, err
	}
	if content.DeprecatedAt, err = decodeDeprecation(keys["deprecated_at"]); err != nil {
		return nil, err
	}
	if content.Tables, err = DecodeVersionTables(keys["tables"]); err != nil {
		return nil, err
	}
	AllowAll(content.Tables)
	c := &checker{}
	c.versionNames(content.Tables)
	orderAllows(content.Tables)
	return content, c.first()
}

// decodeDeprecation reads deprecated_at, which may be left out or null.
func decodeDeprecation(data json.RawMessage) (*time.Time, error) {
	if data == nil || isNull(data) {
		return nil, nil
	}
	var at time.Time
	if err := decode(data, &at); err != nil {
		return nil, fmt.Errorf("deprecated_at: %w", err)
	}
	return deprecationTime(at), nil
}
