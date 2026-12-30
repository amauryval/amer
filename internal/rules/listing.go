package rules

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"

	"github.com/amauryval/amer/internal/schema"
)

// A list of columns that are no table's, as of a data file, takes the words, operators and limits of a
// list of records; who reads it writes the question.

// Condition is one filter asked: its column, its operator and the values read.
type Condition struct {
	Field    *schema.Field
	Operator string
	Values   []any
}

// Order is one column of a sort.
type Order struct {
	Field      *schema.Field
	Descending bool
}

// Listing is what a list of such columns asks.
type Listing struct {
	Conditions []Condition // in an order that does not depend on the request
	Sort       []Order
	Limit      int
	Cursor     string // "" for the first page
}

// ParseListing reads a list of the columns, or returns all that is wrong with the request.
func ParseListing(fields []*schema.Field, params url.Values) (Listing, []schema.Problem) {
	var p schema.Problems
	a := split(params, &p, true, ParamAs, ParamCursor, ParamLimit, ParamSort)
	v := &View{byName: map[string]*schema.Field{}}
	for _, field := range fields {
		v.add(field)
	}
	listing := Listing{Conditions: v.conditions(a.filters, &p)}
	if texts := a.single[ParamSort]; len(texts) > 0 {
		for _, k := range sortKeys(v.byName, texts[0], &p) {
			listing.Sort = append(listing.Sort, Order{Field: k.field, Descending: k.descending})
		}
	}
	most := int64(MaxLimit)
	if v.boxed(a.filters) {
		most = MaxBoxLimit
	}
	listing.Limit = limit(a.single[ParamLimit], most, &p)
	if texts := a.single[ParamCursor]; len(texts) > 0 {
		listing.Cursor = texts[0]
		if listing.Cursor == "" {
			p.Unknown(ParamCursor)
		}
	}
	if len(p) > 0 {
		return Listing{}, sorted(p)
	}
	return listing, nil
}

// ParseTileListing reads what the tiles of such columns are asked, the filters of their list and the
// columns their objects carry, or returns all that is wrong with the request.
func ParseTileListing(fields []*schema.Field, params url.Values) ([]Condition, []*schema.Field, []schema.Problem) {
	var p schema.Problems
	a := split(params, &p, true, ParamFields)
	v := &View{byName: map[string]*schema.Field{}}
	for _, field := range fields {
		v.add(field)
	}
	conditions, properties := v.conditions(a.filters, &p), v.properties(a.single[ParamFields], "", &p)
	if len(p) > 0 {
		return nil, nil, sorted(p)
	}
	return conditions, properties, nil
}

func (v *View) conditions(asked map[string][]string, p *schema.Problems) []Condition {
	var all []Condition
	eachFilter(asked, p, func(name string, texts []string) {
		one, _, ok := condition(v.byName, name, texts, p)
		if !ok {
			return
		}
		if one.Operator == OpAmong {
			slices.SortFunc(one.Values, func(a, b any) int { return cmp.Compare(fmt.Sprint(a), fmt.Sprint(b)) })
		}
		all = append(all, one)
	})
	slices.SortFunc(all, func(a, b Condition) int { return cmp.Compare(a.Canonical(), b.Canonical()) })
	return all
}

// Canonical is the same text for the same condition.
func (c Condition) Canonical() string {
	content, err := json.Marshal([]any{c.Field.Name, c.Operator, c.Values})
	if err != nil {
		return c.Field.Name + c.Operator
	}
	return string(content)
}

// PageCursor writes where the next page of a list starts; list tells the list apart from any other.
func PageCursor(list []string, offset int64) (string, error) {
	return encodeCursor(cursor{List: digestOf(list), Values: []any{offset}})
}

// ReadPageCursor reads where a page starts, false when the text is not a cursor of that list.
func ReadPageCursor(text string, list []string) (int64, bool) {
	c, ok := decodeCursor(text)
	if !ok || c.List != digestOf(list) || len(c.Values) != 1 {
		return 0, false
	}
	offset, ok := c.Values[0].(int64)
	return offset, ok && offset >= 0
}
