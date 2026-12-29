package store

import (
	"regexp"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

// maxTitle keeps the name of a migration within 80 characters.
const maxTitle = 60

var untitled = regexp.MustCompile(`[^a-z0-9_-]+`)

// titleOf says in a few words what a change does.
func titleOf(made madeChange) string {
	title := untitled.ReplaceAllString(strings.ToLower(strings.Join(titleWords(made), "_")), "_")
	return title[:min(len(title), maxTitle)]
}

func titleWords(made madeChange) []string {
	change := made.change
	existing, known := made.from.existing[change.Table]
	if rename := made.effect.Rename; rename != nil {
		former := made.from.existing[rename.From]
		if len(fieldWords(made, former.Definition().Fields)) == 0 {
			return []string{rename.From, "rename", "to", rename.To}
		}
		return []string{rename.From, "change"}
	}
	switch {
	case change.API != nil:
		return apiWords(*change.API, made.effect.Created)
	case change.Function != "":
		return []string{"function", change.Function}
	case change.Drop:
		return []string{change.Table, "drop"}
	case !known:
		return []string{change.Table, "create"}
	}
	words := fieldWords(made, existing.Definition().Fields)
	switch {
	case len(words) == 1:
		return append([]string{change.Table}, words[0]...)
	case len(words) == 0 && len(made.effect.Statements) == 0 && !made.effect.Block.SaysFields():
		return []string{change.Table, "access"}
	default:
		return []string{change.Table, "change"}
	}
}

// apiWords says what is made of an API: its creation, change or deletion, or those of its versions.
func apiWords(change schema.VersionChange, created string) []string {
	of := func(version string) string { return schema.QualifiedName(change.API, version) }
	switch {
	case change.Retire != nil:
		words := []string{"versions", "deprecate"}
		if change.Retire.Delete {
			words[1] = "drop"
		}
		if change.API != "" {
			words = append([]string{change.API}, words...)
		}
		return words
	case change.Create:
		return []string{"api", change.API, "create"}
	case change.Rename != nil:
		return []string{"api", change.API, "rename", "to", *change.Rename}
	case change.Allows != nil:
		return []string{"api", schema.MainAPI, "change"}
	case change.Name == "" && change.Drop:
		return []string{"api", change.API, "drop"}
	case change.Name == "" && change.Put != nil:
		return []string{"api", change.API, "change"}
	case change.Name == "":
		return []string{of(created), "create"}
	case change.Drop:
		return []string{of(change.Name), "drop"}
	default:
		return []string{of(change.Name), "change"}
	}
}

// fieldWords says each field added, removed or renamed.
func fieldWords(made madeChange, current []schema.FieldDefinition) [][]string {
	var words [][]string
	var kept []string
	for _, field := range made.change.Put.Fields {
		former := field.Was
		if former == "" {
			former = field.Name
		}
		kept = append(kept, former)
		switch {
		case !slices.ContainsFunc(current, func(f schema.FieldDefinition) bool { return f.Name == former }):
			words = append(words, []string{"add", field.Name})
		case former != field.Name:
			words = append(words, []string{"rename", former, "to", field.Name})
		}
	}
	for _, field := range current {
		if !slices.Contains(kept, field.Name) {
			words = append(words, []string{"drop", field.Name})
		}
	}
	return words
}
