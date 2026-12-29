package rules

import (
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// SearchFunction is the SQL function the storage gives every connection, which answers as Holds does.
const SearchFunction = "amer_holds"

// maxSearchWords is the most words one search asks.
const maxSearchWords = 10

// Holds reports a text holding every one of the words, capitals or not; the words are written
// folded and separated by spaces.
func Holds(text, words string) bool {
	folded := Fold(text)
	for word := range strings.FieldsSeq(words) {
		if !strings.Contains(folded, word) {
			return false
		}
	}
	return true
}

// Searchable reports whether a search reads the field: a text of the table, no system field.
func Searchable(field *schema.Field) bool {
	return field.Type == schema.Text && !slices.Contains(schema.SystemColumns, field.Name)
}

// search turns the words asked, and the texts they are looked for in, into one condition, none for a
// blank search. A view without a text refuses both parameters.
func (v *View) search(words, in []string, p *schema.Problems) []clause {
	texts := slices.DeleteFunc(slices.Clone(v.fields), func(field *schema.Field) bool { return !Searchable(field) })
	if len(texts) == 0 {
		if words != nil {
			p.Unknown(ParamSearch)
		}
		if in != nil {
			p.Unknown(ParamSearchIn)
		}
		return nil
	}
	texts = asSearched(texts, in, p)
	if words == nil {
		return nil
	}
	asked := strings.Fields(Fold(words[0]))
	if len(asked) > maxSearchWords {
		p.Add(ParamSearch, schema.CodeMax, map[string]any{"max": maxSearchWords})
		return nil
	}
	if len(asked) == 0 {
		return nil
	}
	slices.Sort(asked)
	return []clause{searching(texts, slices.Compact(asked))}
}

// asSearched keeps the texts named, all of them when none is, in the order of the view.
func asSearched(texts []*schema.Field, in []string, p *schema.Problems) []*schema.Field {
	if in == nil {
		return texts
	}
	named := strings.Split(in[0], ",")
	for _, name := range named {
		if !slices.ContainsFunc(texts, func(field *schema.Field) bool { return field.Name == name }) {
			p.Unknown(ParamSearchIn)
		}
	}
	return slices.DeleteFunc(texts, func(field *schema.Field) bool { return !slices.Contains(named, field.Name) })
}

// searching joins the texts by a line break, which no word holds, so that each is folded once.
func searching(texts []*schema.Field, words []string) clause {
	columns := make([]string, len(texts))
	for i, field := range texts {
		columns[i] = "coalesce(" + schema.Quote(field.Name) + ", '')"
	}
	return clause{
		sql:  SearchFunction + "(" + strings.Join(columns, " || char(10) || ") + ", ?)",
		args: []any{strings.Join(words, " ")},
	}
}
