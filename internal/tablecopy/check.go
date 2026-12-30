package tablecopy

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/amauryval/amer/internal/datafile"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	maxExamples = 3
	maxExample  = 200 // in characters
)

// Report is what a copy would do.
type Report struct {
	Rows    int64    `json:"rows"`
	Refused int64    `json:"refused"`
	Reasons []Reason `json:"reasons"`
	// Shapes counts, by geometry column of the file, its values of each shape.
	Shapes map[string]map[schema.Shape]int64 `json:"shapes"`
}

// Reason is one thing rows are refused for, by the field and the code a record would be.
type Reason struct {
	Path     string         `json:"path"`
	Code     string         `json:"code"`
	Params   map[string]any `json:"params,omitempty"`
	Rows     int64          `json:"rows"`
	Examples []Example      `json:"examples"`
}

// Example is one value refused, at its rank in the file from 1; null for an empty one.
type Example struct {
	Row   int64   `json:"row"`
	Value *string `json:"value"`
}

// Check tells what the copy asked would do, writing nothing.
func (c *Copier) Check(ctx context.Context, src datafile.Source, req Request) (Report, error) {
	p, err := c.prepare(ctx, src, req)
	if err != nil {
		return Report{}, err
	}
	return c.examine(ctx, p)
}

// examination gathers the report row by row.
type examination struct {
	plan   *plan
	report Report
	// seen holds, by unique field, a digest of each value of a row that would be kept.
	seen map[string]map[[16]byte]struct{}
}

func (c *Copier) examine(ctx context.Context, p *plan) (Report, error) {
	e := &examination{plan: p, seen: map[string]map[[16]byte]struct{}{},
		report: Report{Rows: p.rows, Reasons: []Reason{}, Shapes: map[string]map[schema.Shape]int64{}}}
	for _, field := range p.fields {
		if field.Unique {
			e.seen[field.Name] = map[[16]byte]struct{}{}
		}
		if field.Type == schema.Geometry {
			e.report.Shapes[field.Column] = map[schema.Shape]int64{}
		}
	}
	err := c.files.Stream(ctx, p.src, p.wanted(), func(rank int64, values []any) error {
		e.row(rank, values)
		return nil
	})
	slices.SortStableFunc(e.report.Reasons, func(a, b Reason) int {
		return cmp.Or(cmp.Compare(e.rankOf(a.Path), e.rankOf(b.Path)), cmp.Compare(a.Code, b.Code))
	})
	return e.report, err
}

func (e *examination) rankOf(name string) int {
	return slices.IndexFunc(e.plan.fields, func(f Field) bool { return f.Name == name })
}

func (e *examination) row(rank int64, values []any) {
	e.countShapes(values)
	record := e.plan.record(values)
	stored, problems := e.plan.draft.Check(record)
	keys := map[string][16]byte{}
	for name, seen := range e.seen {
		if stored[name] == nil || slices.ContainsFunc(problems, func(p schema.Problem) bool { return p.Path == name }) {
			continue
		}
		key := digest(stored[name])
		if _, twice := seen[key]; twice {
			problems = append(problems, schema.Problem{Path: name, Code: schema.CodeUnique})
		}
		keys[name] = key
	}
	if len(problems) == 0 {
		for name, key := range keys {
			e.seen[name][key] = struct{}{}
		}
		return
	}
	e.report.Refused++
	for _, problem := range problems {
		e.count(rank, problem, record)
	}
}

func (e *examination) countShapes(values []any) {
	for i, field := range e.plan.fields {
		if field.Type != schema.Geometry {
			continue
		}
		if stored, ok := schema.AnyGeometry(values[i]); ok {
			e.report.Shapes[field.Column][schema.ShapeOf(stored)]++
		}
	}
}

func (e *examination) count(rank int64, problem schema.Problem, record store.Record) {
	at := slices.IndexFunc(e.report.Reasons, func(r Reason) bool {
		return r.Path == problem.Path && r.Code == problem.Code
	})
	if at < 0 {
		at = len(e.report.Reasons)
		e.report.Reasons = append(e.report.Reasons,
			Reason{Path: problem.Path, Code: problem.Code, Params: problem.Params, Examples: []Example{}})
	}
	reason := &e.report.Reasons[at]
	reason.Rows++
	if len(reason.Examples) < maxExamples {
		reason.Examples = append(reason.Examples, Example{Row: rank, Value: shortened(record[problem.Path])})
	}
}

// digest compares two stored values as SQLite does, in little room.
func digest(value any) [16]byte {
	if value == 0.0 {
		value = 0.0 // -0 is 0
	}
	sum := sha256.Sum256(fmt.Append(nil, value))
	return [16]byte(sum[:16])
}

func shortened(value any) *string {
	var text string
	switch v := value.(type) {
	case nil:
		return nil
	case json.RawMessage:
		text = string(v)
	default:
		text = fmt.Sprint(v)
	}
	if runes := []rune(text); len(runes) > maxExample {
		text = string(runes[:maxExample])
	}
	return &text
}
