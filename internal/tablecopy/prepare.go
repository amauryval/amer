package tablecopy

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const pathFields = "fields"

// plan is a copy checked, ready to be run.
type plan struct {
	src    datafile.Source
	fields []Field
	change store.SchemaChange
	draft  *store.Draft
	rows   int64
}

// prepare holds a request against the file and the schema.
func (c *Copier) prepare(ctx context.Context, src datafile.Source, req Request) (*plan, error) {
	table, err := c.files.Columns(ctx, src, nil)
	if err != nil {
		return nil, err
	}
	if table.Rows > maxRows {
		return nil, &store.InvalidError{Problems: []schema.Problem{
			{Path: "rows", Code: schema.CodeMax, Params: map[string]any{"max": maxRows}}}}
	}
	definition, problems := definitionOf(req.Fields, table.Columns)
	if len(problems) > 0 {
		return nil, &store.InvalidError{Problems: problems}
	}
	change := store.SchemaChange{Version: req.Version, Copy: true,
		Change: schema.Change{Table: req.Name, Put: definition}}
	draft, err := c.storage.Draft(ctx, change)
	var invalid *store.InvalidError
	if errors.As(err, &invalid) {
		return nil, &store.InvalidError{Problems: byRank(invalid.Problems, req.Fields)}
	}
	return &plan{src: src, fields: req.Fields, change: change, draft: draft, rows: table.Rows}, err
}

// definitionOf is the closed table of the fields asked, held against the columns of the file.
func definitionOf(fields []Field, columns []datafile.Column) (*schema.Definition, schema.Problems) {
	var problems schema.Problems
	if len(fields) == 0 {
		problems.Add(pathFields, schema.CodeRequired, nil)
	}
	definition := &schema.Definition{Fields: []schema.FieldDefinition{}, Indexes: []schema.IndexDefinition{}}
	used := map[string]bool{}
	for i, field := range fields {
		path := pathFields + "." + strconv.Itoa(i)
		at := slices.IndexFunc(columns, func(c datafile.Column) bool { return c.Name == field.Column })
		if at < 0 {
			problems.Unknown(path + ".column")
			continue
		}
		if used[field.Column] {
			problems.Add(path+".column", schema.CodeDuplicate, nil)
		}
		used[field.Column] = true
		column := columns[at]
		if field.Type != column.Type && field.Type != schema.Text {
			problems.Add(path+".type", schema.CodeValues, map[string]any{"values": typesOf(column)})
			continue
		}
		definition.Fields = append(definition.Fields, schema.FieldDefinition{Name: field.Name, Type: field.Type,
			Required: field.Required, Unique: field.Unique, Shape: field.Shape,
			SRID: projection(field, column, path+".srid", &problems)})
	}
	return definition, problems
}

func typesOf(column datafile.Column) []schema.Type {
	return slices.Compact([]schema.Type{column.Type, schema.Text})
}

// projection is that of the file when it tells one, which the request may only repeat.
func projection(field Field, column datafile.Column, path string, problems *schema.Problems) *float64 {
	var told *float64
	if field.Type != schema.Geometry || json.Unmarshal(column.SRID, &told) != nil || told == nil {
		return field.SRID
	}
	if field.SRID != nil && *field.SRID != *told {
		problems.Add(path, schema.CodeValues, map[string]any{"values": []float64{*told}})
	}
	return told
}

// byRank names the fields of the problems by their rank in the request, not by their name.
func byRank(problems []schema.Problem, fields []Field) []schema.Problem {
	ranked := slices.Clone(problems)
	for i, problem := range ranked {
		rest, ofField := strings.CutPrefix(problem.Path, pathFields+".")
		if !ofField {
			continue
		}
		name, property, _ := strings.Cut(rest, ".")
		at := slices.IndexFunc(fields, func(f Field) bool { return f.Name == name })
		if problem.Code == schema.CodeDuplicate {
			for later, f := range fields {
				if strings.EqualFold(f.Name, name) {
					at = later
				}
			}
		}
		if property == "" {
			property = "name"
		}
		if at >= 0 {
			ranked[i].Path = pathFields + "." + strconv.Itoa(at) + "." + property
		}
	}
	return ranked
}

func (p *plan) wanted() []datafile.Wanted {
	wanted := make([]datafile.Wanted, len(p.fields))
	for i, field := range p.fields {
		wanted[i] = datafile.Wanted{Column: field.Column, Type: field.Type}
	}
	return wanted
}

// record is that of a row, by the names of the fields.
func (p *plan) record(values []any) store.Record {
	record := make(store.Record, len(p.fields))
	for i, field := range p.fields {
		record[field.Name] = values[i]
	}
	return record
}
