package schema

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Field_Parse(t *testing.T) {
	cases := []struct {
		name       string
		declared   string
		described  string
		text       string
		want       any
		wantCode   string
		wantParams map[string]any
	}{
		{name: "a text is kept as given", declared: "TEXT", described: `{"type":"text"}`, text: "a b", want: "a b"},
		{name: "an empty text is a text", declared: "TEXT", described: `{"type":"text"}`, text: "", want: ""},
		{name: "an integer", declared: "INTEGER", described: `{"type":"integer"}`, text: "12", want: int64(12)},
		{name: "an integer keeps every digit", declared: "INTEGER", described: `{"type":"integer"}`, text: "9007199254740993", want: int64(9007199254740993)},
		{name: "an integer refuses a text", declared: "INTEGER", described: `{"type":"integer"}`, text: "abc", wantCode: CodeType, wantParams: map[string]any{"type": "integer"}},
		{name: "an integer refuses a decimal", declared: "INTEGER", described: `{"type":"integer"}`, text: "1.5", wantCode: CodeType, wantParams: map[string]any{"type": "integer"}},
		{name: "a decimal", declared: "REAL", described: `{"type":"decimal"}`, text: "1.5", want: 1.5},
		{name: "a decimal refuses a text", declared: "REAL", described: `{"type":"decimal"}`, text: "abc", wantCode: CodeType, wantParams: map[string]any{"type": "decimal"}},
		{name: "a boolean true is stored as 1", declared: "INTEGER", described: `{"type":"boolean"}`, text: "true", want: int64(1)},
		{name: "a boolean false is stored as 0", declared: "INTEGER", described: `{"type":"boolean"}`, text: "false", want: int64(0)},
		{name: "a boolean refuses a text", declared: "INTEGER", described: `{"type":"boolean"}`, text: "x", wantCode: CodeType, wantParams: map[string]any{"type": "boolean"}},
		{name: "a date", declared: "TEXT", described: `{"type":"date"}`, text: "2026-01-02", want: "2026-01-02"},
		{name: "a date refuses a day that does not exist", declared: "TEXT", described: `{"type":"date"}`, text: "2026-13-02", wantCode: CodeType, wantParams: map[string]any{"type": "date"}},
		{name: "an instant with a zone", declared: "TEXT", described: `{"type":"instant"}`, text: "2026-01-02T10:00:00+02:00", want: "2026-01-02T08:00:00.000Z"},
		{name: "an instant without a zone is UTC", declared: "TEXT", described: `{"type":"instant"}`, text: "2026-01-02T10:00:00.5", want: "2026-01-02T10:00:00.500Z"},
		{name: "a day given for an instant is its first instant", declared: "TEXT", described: `{"type":"instant"}`, text: "2026-01-02", want: "2026-01-02T00:00:00.000Z"},
		{name: "an instant refuses a text", declared: "TEXT", described: `{"type":"instant"}`, text: "x", wantCode: CodeType, wantParams: map[string]any{"type": "instant"}},
		{name: "a relation is an id", declared: "TEXT", described: `{"type":"relation","table":"parents"}`, text: "abc", want: "abc"},
		{name: "a list of relations is an id", described: `{"type":"relations","table":"parents"}`, text: "abc", want: "abc"},
		{name: "a json takes no value of a query", declared: "TEXT", described: `{"type":"json"}`, text: "{}", wantCode: CodeType, wantParams: map[string]any{"type": "json"}},
		{name: "a column of another kind takes no value", declared: "BLOB", text: "x", wantCode: CodeType},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			field := setupTypedField(t, c.declared, c.described)
			value, problem := field.Parse(c.text)
			if c.wantCode == "" {
				require.Nil(t, problem)
				assert.Equal(t, c.want, value)
				return
			}
			require.NotNil(t, problem)
			assert.Nil(t, value)
			assert.Equal(t, c.wantCode, problem.Code)
			assert.Equal(t, c.wantParams, problem.Params)
		})
	}
}

func Test_Field_Can(t *testing.T) {
	cases := []struct {
		name         string
		declared     string
		described    string
		wantNull     bool
		wantEquality bool
		wantOrder    bool
		wantHas      bool
	}{
		{name: "a text", declared: "TEXT", described: `{"type":"text"}`, wantNull: true, wantEquality: true, wantOrder: true},
		{name: "an integer", declared: "INTEGER", described: `{"type":"integer"}`, wantNull: true, wantEquality: true, wantOrder: true},
		{name: "a decimal", declared: "REAL", described: `{"type":"decimal"}`, wantNull: true, wantEquality: true, wantOrder: true},
		{name: "a boolean is neither lower nor greater", declared: "INTEGER", described: `{"type":"boolean"}`, wantNull: true, wantEquality: true},
		{name: "a date", declared: "TEXT", described: `{"type":"date"}`, wantNull: true, wantEquality: true, wantOrder: true},
		{name: "an instant", declared: "TEXT", described: `{"type":"instant"}`, wantNull: true, wantEquality: true, wantOrder: true},
		{name: "a json takes null alone", declared: "TEXT", described: `{"type":"json"}`, wantNull: true},
		{name: "a relation takes no order", declared: "TEXT", described: `{"type":"relation","table":"parents"}`, wantNull: true, wantEquality: true},
		{name: "a list of relations takes has alone", described: `{"type":"relations","table":"parents"}`, wantHas: true},
		{name: "a column of another kind takes nothing", declared: "BLOB"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			field := setupTypedField(t, c.declared, c.described)
			assert.Equal(t, c.wantNull, field.Can(TakesNull))
			assert.Equal(t, c.wantEquality, field.Can(TakesEquality))
			assert.Equal(t, c.wantOrder, field.Can(TakesOrder))
			assert.Equal(t, c.wantHas, field.Can(TakesHas))
		})
	}
}

func setupTypedField(tb testing.TB, declared, described string) *Field {
	tb.Helper()
	var columns []Column
	if declared != "" {
		column := Column{Name: "f", Declared: declared}
		if strings.Contains(described, `"relation"`) {
			column.References = "parents"
		}
		columns = []Column{column}
	}
	return setupField(tb, "f", columns, described)
}

func Test_SystemField(t *testing.T) {
	cases := []struct {
		name     string
		wantType Type
	}{
		{name: ColumnID, wantType: Text},
		{name: ColumnCreatedAt, wantType: Instant},
		{name: ColumnUpdatedAt, wantType: Instant},
		{name: ColumnVersion, wantType: Integer},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			field := SystemField(c.name)
			assert.Equal(t, c.name, field.Name)
			assert.Equal(t, c.wantType, field.Type)
			assert.True(t, field.Required)
			assert.True(t, field.Served())
		})
	}
}
