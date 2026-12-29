package versions

import (
	"net/url"
	"strings"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

func cutUnknown(name string) (string, bool) {
	return strings.CutPrefix(name, unknown)
}

// params writes the parameters of a read in the real names; those naming no field are left as they are.
func (n Names) params(t table, asked url.Values) url.Values {
	real := make(url.Values, len(asked))
	for name, values := range asked {
		switch name {
		case rules.ParamSort:
			real[name] = listed(values, func(part string) string {
				field, descending := strings.CutPrefix(part, "-")
				if descending {
					return "-" + t.realField(field)
				}
				return t.realField(field)
			})
		case rules.ParamInclude:
			real[name] = listed(values, func(part string) string { return n.included(t, part) })
		default:
			real[rules.RenameFilter(name, t.realField)] = values
		}
	}
	return real
}

// listed renames each part of values written as lists separated by commas.
func listed(values []string, rename func(string) string) []string {
	renamed := make([]string, len(values))
	for i, value := range values {
		parts := strings.Split(value, ",")
		for j, part := range parts {
			parts[j] = rename(part)
		}
		renamed[i] = strings.Join(parts, ",")
	}
	return renamed
}

// included is the real name of a relation to include, an unknown one when the version does not serve
// the table it points at.
func (n Names) included(t table, name string) string {
	real := t.realField(name)
	def := n.schema.Tables[t.real]
	if def == nil || def.Field(real) == nil {
		return real
	}
	target := def.Field(real).Target
	as, served := n.content.Serving(target)
	if target != "" && target != schema.FilesTable && (!served || !as.Allowing(schema.OpRead)) {
		return unknown + name
	}
	return real
}

func (t table) values(asked store.Record) store.Record {
	if asked == nil {
		return nil
	}
	real := make(store.Record, len(asked))
	for name, value := range asked {
		real[t.realField(name)] = value
	}
	return real
}
