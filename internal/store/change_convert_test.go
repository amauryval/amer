package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/amauryval/amer/internal/schema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTypedN(typ string) string {
	return `{"name":"n","type":"` + typ + `"}`
}

func Test_Store_Change_Convert(t *testing.T) {
	cases := []struct {
		name     string
		from     string
		before   any
		to       string
		wantFrom any
		wantLost int
	}{
		{name: "text to integer keeps a number", from: "text", before: "12", to: "integer", wantFrom: int64(12)},
		{name: "text to integer loses a word", from: "text", before: "x", to: "integer", wantLost: 1},
		{name: "text to integer loses a leading zero", from: "text", before: "007", to: "integer", wantLost: 1},
		{name: "text to integer loses a decimal", from: "text", before: "3.5", to: "integer", wantLost: 1},
		{name: "text to decimal keeps a decimal", from: "text", before: "1.50", to: "decimal", wantFrom: 1.5},
		{name: "text to decimal keeps an exponent", from: "text", before: "1e3", to: "decimal", wantFrom: 1000.0},
		{name: "text to decimal loses a plus sign", from: "text", before: "+5", to: "decimal", wantLost: 1},
		{name: "integer to text", from: "integer", before: 12, to: "text", wantFrom: "12"},
		{name: "boolean to text", from: "boolean", before: true, to: "text", wantFrom: "true"},
		{name: "text to boolean keeps true", from: "text", before: "true", to: "boolean", wantFrom: true},
		{name: "text to boolean keeps false", from: "text", before: "false", to: "boolean", wantFrom: false},
		{name: "integer to boolean keeps one", from: "integer", before: 1, to: "boolean", wantFrom: true},
		{name: "integer to boolean loses other numbers", from: "integer", before: 2, to: "boolean", wantLost: 1},
		{name: "decimal to integer keeps a whole number", from: "decimal", before: 3.0, to: "integer", wantFrom: int64(3)},
		{name: "decimal to integer loses a fraction", from: "decimal", before: 3.5, to: "integer", wantLost: 1},
		{name: "day to instant", from: "date", before: "2026-01-02", to: "instant",
			wantFrom: "2026-01-02T00:00:00.000Z"},
		{name: "text to instant keeps the instant in UTC", from: "text", before: "2026-01-02T10:00:00+02:00", to: "instant",
			wantFrom: "2026-01-02T08:00:00.000Z"},
		{name: "text to instant loses an invalid date", from: "text", before: "2026-02-31", to: "instant", wantLost: 1},
		{name: "instant to day at midnight", from: "instant", before: "2026-01-02T00:00:00.000Z", to: "date",
			wantFrom: "2026-01-02"},
		{name: "instant to day loses the time", from: "instant", before: "2026-01-02T10:00:00.000Z", to: "date", wantLost: 1},
		{name: "text to json", from: "text", before: "hi", to: "json", wantFrom: json.RawMessage(`"hi"`)},
		{name: "json to text unquotes a string", from: "json", before: json.RawMessage(`"a"`), to: "text", wantFrom: "a"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", setupTypedN(c.from))
			id := setupCreatedID(t, s, "items", Record{"n": c.before})
			change := setupPut(t, setupVersion(t, s), "items", setupTypedN(c.to))

			planned := setupPlanned(t, s, change)
			require.Contains(t, planned.Lost, "n")
			setupChanged(t, s, change)

			assert.Equal(t, c.wantLost, planned.Lost["n"])
			assert.Equal(t, c.wantFrom, setupGet(t, s, "items", id)["n"])
		})
	}
}

func Test_Store_Change_Problems(t *testing.T) {
	cases := []struct {
		name   string
		before []string
		rows   []Record
		after  []string
		want   []schema.Problem
	}{
		{
			name:   "a required field without a value on records",
			before: []string{fieldTitle, fieldNumber},
			rows:   []Record{{"title": "a"}, {"title": "b"}, {"title": "c"}},
			after:  []string{fieldTitle, `{"name":"n","type":"integer","required":true}`},
			want:   []schema.Problem{{Path: "fields.n", Code: "required", Params: map[string]any{"records": 3}}},
		},
		{
			name:   "a new unique field whose default repeats",
			before: []string{fieldTitle},
			rows:   []Record{{"title": "a"}, {"title": "b"}},
			after:  []string{fieldTitle, `{"name":"k","type":"text","unique":true,"default":"x"}`},
			want:   []schema.Problem{{Path: "fields.k", Code: "unique", Params: map[string]any{"records": 2}}},
		},
		{
			name:   "a new pattern over a value breaking it",
			before: []string{fieldTitle},
			rows:   []Record{{"title": "AB"}},
			after:  []string{`{"name":"title","type":"text","pattern":"^[a-z]+$"}`},
			want: []schema.Problem{{Path: "fields.title", Code: "pattern",
				Params: map[string]any{"pattern": "^[a-z]+$", "records": 1}}},
		},
		{
			name:   "a new maximum under a value above it",
			before: []string{fieldNumber},
			rows:   []Record{{"n": 5}},
			after:  []string{`{"name":"n","type":"integer","max":2}`},
			want: []schema.Problem{{Path: "fields.n", Code: "max",
				Params: map[string]any{"max": 2.0, "records": 1}}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "items", c.before...)
			for _, row := range c.rows {
				setupCreatedID(t, s, "items", row)
			}
			change := setupPut(t, setupVersion(t, s), "items", c.after...)

			assert.Equal(t, c.want, setupPlanned(t, s, change).Problems)
			_, err := s.Change(context.Background(), change)
			var invalid *InvalidError
			require.True(t, errors.As(err, &invalid))
			assert.Equal(t, c.want, invalid.Problems)
			assert.ErrorIs(t, err, ErrConstraint)
		})
	}
}

func Test_Store_Change_LostDropped(t *testing.T) {
	cases := []struct {
		name     string
		field    string
		wantLost int
	}{
		{name: "a dropped field counts its values", field: "n", wantLost: 1},
		{name: "a dropped list counts its records with an element", field: "labels", wantLost: 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "tags", fieldTitle)
			t1 := setupCreatedID(t, s, "tags", Record{"title": "1"})
			t2 := setupCreatedID(t, s, "tags", Record{"title": "2"})
			setupApply(t, s, "items", fieldTitle, fieldNumber, setupListField("labels", "tags"))
			setupCreatedID(t, s, "items", Record{"title": "a", "n": 1, "labels": []string{t1}})
			setupCreatedID(t, s, "items", Record{"title": "b"})
			setupCreatedID(t, s, "items", Record{"title": "c", "labels": []string{t1, t2}})
			change := setupMutated(t, s, "items", func(d *schema.Definition) {
				d.Fields = slices.DeleteFunc(d.Fields, func(f schema.FieldDefinition) bool { return f.Name == c.field })
			})

			planned := setupPlanned(t, s, change)

			require.Contains(t, planned.Lost, c.field)
			assert.Equal(t, c.wantLost, planned.Lost[c.field])
		})
	}
}
