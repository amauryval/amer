package schema

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Field_Check(t *testing.T) {
	cases := []struct {
		name       string
		declared   string
		notNull    bool
		described  string
		given      any
		wantStored any
		wantCode   string
		wantParams map[string]any
	}{
		{name: "a missing value of a required field", declared: "TEXT", notNull: true, wantCode: CodeRequired},
		{name: "a missing value of an optional field", declared: "TEXT"},
		{name: "a value of another type", declared: "INTEGER", given: "x", wantCode: CodeType, wantParams: map[string]any{"type": "integer"}},
		{name: "a value of an unserved column", declared: "BLOB", given: struct{}{}, wantCode: CodeType},
		{name: "a text given a number", declared: "TEXT", given: 1, wantCode: CodeType, wantParams: map[string]any{"type": "text"}},
		{name: "a pattern refuses what it does not match", declared: "TEXT", described: `{"type":"text","pattern":"[a-z]+"}`,
			given: "A", wantCode: CodePattern, wantParams: map[string]any{"pattern": "[a-z]+"}},
		{name: "a pattern refuses a part of the alternation", declared: "TEXT", described: `{"type":"text","pattern":"a|b"}`,
			given: "ab", wantCode: CodePattern, wantParams: map[string]any{"pattern": "a|b"}},
		{name: "a pattern accepts one whole alternative", declared: "TEXT", described: `{"type":"text","pattern":"a|b"}`,
			given: "b", wantStored: "b"},
		{name: "a text shorter than min", declared: "TEXT", described: `{"type":"text","min":2}`,
			given: "a", wantCode: CodeMin, wantParams: map[string]any{"min": 2.0}},
		{name: "a text longer than max", declared: "TEXT", described: `{"type":"text","max":2}`,
			given: "abc", wantCode: CodeMax, wantParams: map[string]any{"max": 2.0}},
		{name: "a text length counts characters", declared: "TEXT", described: `{"type":"text","max":2}`,
			given: "éé", wantStored: "éé"},
		{name: "an empty text passes required", declared: "TEXT", notNull: true, given: "", wantStored: ""},
		{name: "an empty text fails min 1", declared: "TEXT", notNull: true, described: `{"type":"text","min":1}`,
			given: "", wantCode: CodeMin, wantParams: map[string]any{"min": 1.0}},
		{name: "a value outside the allowed values", declared: "TEXT", described: `{"type":"text","values":["a","b"]}`,
			given: "c", wantCode: CodeValues, wantParams: map[string]any{"values": []any{"a", "b"}}},
		{name: "a value among the allowed values", declared: "TEXT", described: `{"type":"text","values":["a","b"]}`,
			given: "b", wantStored: "b"},
		{name: "an integer", declared: "INTEGER", given: int64(7), wantStored: int64(7)},
		{name: "an integer refuses a float", declared: "INTEGER", given: 1.5, wantCode: CodeType, wantParams: map[string]any{"type": "integer"}},
		{name: "an integer refuses a json number with a fraction", declared: "INTEGER", given: json.Number("1.5"), wantCode: CodeType, wantParams: map[string]any{"type": "integer"}},
		{name: "an integer refuses an exponent", declared: "INTEGER", given: json.Number("1e3"), wantCode: CodeType, wantParams: map[string]any{"type": "integer"}},
		{name: "an integer refuses beyond int64", declared: "INTEGER", given: json.Number("9223372036854775808"), wantCode: CodeType, wantParams: map[string]any{"type": "integer"}},
		{name: "a decimal refuses NaN", declared: "REAL", given: math.NaN(), wantCode: CodeType, wantParams: map[string]any{"type": "decimal"}},
		{name: "a decimal refuses infinity", declared: "REAL", given: math.Inf(1), wantCode: CodeType, wantParams: map[string]any{"type": "decimal"}},
		{name: "a boolean accepts only a bool", declared: "INTEGER", described: `{"type":"boolean"}`, given: "true", wantCode: CodeType,
			wantParams: map[string]any{"type": "boolean"}},
		{name: "a true boolean is stored as 1", declared: "INTEGER", described: `{"type":"boolean"}`, given: true, wantStored: int64(1)},
		{name: "a false boolean is stored as 0", declared: "INTEGER", described: `{"type":"boolean"}`, given: false, wantStored: int64(0)},
		{name: "a date with an impossible day", declared: "TEXT", described: `{"type":"date"}`, given: "2026-02-30",
			wantCode: CodeType, wantParams: map[string]any{"type": "date"}},
		{name: "a date", declared: "TEXT", described: `{"type":"date"}`, given: "2026-02-28", wantStored: "2026-02-28"},
		{name: "an instant with a zone is stored in UTC", declared: "TEXT", described: `{"type":"instant"}`,
			given: "2026-01-02T04:04:05+01:00", wantStored: "2026-01-02T03:04:05.000Z"},
		{name: "a time in another zone is stored in UTC", declared: "TEXT", described: `{"type":"instant"}`,
			given: time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("plus-one", 3600)), wantStored: "2026-01-02T02:04:05.000Z"},
		{name: "an instant without zone is read as UTC", declared: "TEXT", described: `{"type":"instant"}`,
			given: "2026-01-02T03:04:05", wantStored: "2026-01-02T03:04:05.000Z"},
		{name: "an instant refuses a non date", declared: "TEXT", described: `{"type":"instant"}`, given: "nope",
			wantCode: CodeType, wantParams: map[string]any{"type": "instant"}},
		{name: "json is stored compact", declared: "TEXT", described: `{"type":"json"}`,
			given: json.RawMessage(`{ "a" : 1 }`), wantStored: `{"a":1}`},
		{name: "json is not HTML-escaped", declared: "TEXT", described: `{"type":"json"}`,
			given: map[string]any{"h": "<b>"}, wantStored: `{"h":"<b>"}`},
		{name: "a JSON null is no value", declared: "TEXT", described: `{"type":"json"}`, given: json.RawMessage("null")},
		{name: "a JSON null of a required field", declared: "TEXT", notNull: true, described: `{"type":"json"}`,
			given: json.RawMessage("null"), wantCode: CodeRequired},
		{name: "json refuses a byte slice", declared: "TEXT", described: `{"type":"json"}`, given: []byte(`{}`),
			wantCode: CodeType, wantParams: map[string]any{"type": "json"}},
		{name: "a list of strings keeps its order", described: `{"type":"relations","table":"parents"}`,
			given: []string{"b", "a"}, wantStored: []string{"b", "a"}},
		{name: "a list of any keeps its order", described: `{"type":"relations","table":"parents"}`,
			given: []any{"b", "a"}, wantStored: []string{"b", "a"}},
		{name: "a nil list is empty", described: `{"type":"relations","table":"parents"}`, wantStored: []string{}},
		{name: "a duplicate in a list", described: `{"type":"relations","table":"parents"}`,
			given: []string{"a", "a"}, wantCode: CodeDuplicate},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			field := setupCheckField(t, c.declared, c.notNull, c.described)
			stored, problem := field.Check(c.given)
			if c.wantCode == "" {
				require.Nil(t, problem)
				assert.Equal(t, c.wantStored, stored)
				return
			}
			require.NotNil(t, problem)
			assert.Equal(t, c.wantCode, problem.Code)
			assert.Equal(t, c.wantParams, problem.Params)
			assert.Equal(t, "f", problem.Path)
		})
	}
}

func Test_Field_Serve(t *testing.T) {
	cases := []struct {
		name      string
		declared  string
		described string
		stored    any
		want      any
	}{
		{name: "a stored 1 is true", declared: "INTEGER", described: `{"type":"boolean"}`, stored: int64(1), want: true},
		{name: "a stored 0 is false", declared: "INTEGER", described: `{"type":"boolean"}`, stored: int64(0), want: false},
		{name: "a missing value is nil", declared: "TEXT", described: `{"type":"text"}`, stored: nil, want: nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			field := setupCheckField(t, c.declared, false, c.described)
			assert.Equal(t, c.want, field.Serve(c.stored))
		})
	}
}

func setupCheckField(tb testing.TB, declared string, notNull bool, described string) *Field {
	tb.Helper()
	var columns []Column
	if declared != "" {
		columns = []Column{{Name: "f", Declared: declared, NotNull: notNull}}
	}
	return setupField(tb, "f", columns, described)
}
