package schema

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// mediaKind is a type of file as accept names it: one type/subtype, or every subtype of a type.
var mediaKind = regexp.MustCompile(`^[a-z0-9][a-z0-9.+-]*/(\*|[a-z0-9][a-z0-9.+-]*)$`)

const anySubtype = "*"

func accept(field *Field, kinds []string) error {
	field.Target, field.OnDelete = FilesTable, Refuse
	if kinds == nil {
		return nil
	}
	if len(kinds) == 0 {
		return refusal("accept", CodeRequired, nil, "no accepted type of file")
	}
	for i, kind := range kinds {
		if !mediaKind.MatchString(kind) {
			return refusal("accept", CodePattern, map[string]any{"pattern": mediaKind.String()},
				"%q is no type of file", kind)
		}
		if slices.Contains(kinds[:i], kind) {
			return refusal("accept", CodeDuplicate, nil, "the type %q is accepted twice", kind)
		}
	}
	field.Accept = kinds
	return nil
}

// Takes reports whether a file field takes a file of that type.
func (f *Field) Takes(mediaType string) bool {
	return f.Accept == nil || slices.ContainsFunc(f.Accept, func(kind string) bool {
		if family, whole := strings.CutSuffix(kind, anySubtype); whole {
			return strings.HasPrefix(mediaType, family)
		}
		return mediaType == kind
	})
}

// AcceptProblem is the refusal of a file of a type the field does not take.
func (f *Field) AcceptProblem(path string) Problem {
	return Problem{Path: path, Code: CodeAccept, Params: map[string]any{"accept": f.Accept}}
}

// refusedFile is Takes told in SQL of the type of a file, negated.
func refusedFile(column string, kinds []string) string {
	conditions := make([]string, len(kinds))
	for i, kind := range kinds {
		if family, whole := strings.CutSuffix(kind, anySubtype); whole {
			conditions[i] = fmt.Sprintf("substr(%s, 1, %d) <> %s", column, len(family), sqlLiteral(family))
			continue
		}
		conditions[i] = column + " <> " + sqlLiteral(kind)
	}
	return strings.Join(conditions, " AND ")
}

// acceptCheck counts the records holding a file that a tightened accept no longer takes.
func (p *plan) acceptCheck(pair *pair) (Check, bool) {
	kinds := pair.field.Accept
	if kinds == nil || sameJSON(pair.old.Accept, pair.wanted.Accept) {
		return Check{}, false
	}
	file := Quote(FilesTable)
	refused := "SELECT id FROM " + file + " WHERE " + refusedFile(file+"."+Quote(FileType), kinds)
	var query string
	if pair.old.Type.IsList() {
		record := "count(DISTINCT record)"
		from := Quote(LinkTable(p.w.name, pair.old.Name))
		where := "target IN (" + refused + ")"
		if pair.listed() {
			record, where = "count(*)", "position = 0 AND "+where
		}
		query = "SELECT " + record + " FROM " + from + " WHERE " + where
	} else {
		query = "SELECT count(*) FROM " + Quote(p.w.name) + " WHERE " + Quote(pair.old.Name) +
			" IN (" + refused + ")"
	}
	return Check{Path: "fields." + pair.wanted.Name, Code: CodeAccept, Query: query,
		Params: map[string]any{"accept": kinds}}, true
}
