package schema

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Instance is what a change is made from.
type Instance struct {
	Tables          map[string]Existing
	PublicFunctions map[string]bool
	Components      []string // their tables are changed by their own migrations
}

// reserved are the prefixes no new table may take.
func (in Instance) reserved() []string {
	reserved := []string{"sqlite_", "_"}
	for _, component := range in.Components {
		reserved = append(reserved, component+"_")
	}
	return reserved
}

// Component names the component a table belongs to, "" for the project's.
func (in Instance) Component(table string) string {
	lower := strings.ToLower(table)
	for _, component := range in.Components {
		if strings.HasPrefix(lower, component+"_") {
			return component
		}
	}
	return ""
}

// Change puts or drops a table, or opens or closes a function to the public.
type Change struct {
	Table    string
	Put      *Definition
	Drop     bool
	Function string
	Public   bool
}

// Migration is the migration a change writes, and what to count in the database before applying it.
// An empty Text is a change of nothing.
type Migration struct {
	Title  string
	Text   string
	Lost   map[string]string // by field or table, the query counting the records losing a value
	Checks []Check
}

// Check looks for the records breaking a new constraint. With a Probe, Query lists the values it
// checks; without, Query counts the records breaking Code.
type Check struct {
	Path  string
	Code  string
	Query string
	Probe *Field
}

// ByHandError is a change only a migration written by hand can make.
type ByHandError struct {
	Table, Field string
}

func (e *ByHandError) Error() string {
	return fmt.Sprintf("%s.%s: this change takes a migration written by hand", e.Table, e.Field)
}

var titleSigns = regexp.MustCompile(`[^a-z0-9_-]`)

// ComponentTableError is a change of the table of a component beyond what is served of it.
type ComponentTableError struct {
	Table string
}

func (e *ComponentTableError) Error() string {
	return fmt.Sprintf("table %q: its component alone changes it, but for api and public", e.Table)
}

// Generate writes the migration of a change, or tells what is wrong with it.
func Generate(in Instance, change Change) (*Migration, []Problem, error) {
	switch {
	case change.Function != "":
		return generateFunction(in, change)
	case change.Drop && in.Component(change.Table) != "":
		return nil, nil, &ComponentTableError{Table: change.Table}
	case change.Drop:
		return &Migration{Title: title("drop", change.Table), Text: "DROP TABLE " + Quote(change.Table) + ";\n",
			Lost: map[string]string{change.Table: "SELECT count(*) FROM " + Quote(change.Table)}}, nil, nil
	case change.Put == nil || change.Put.Fields == nil:
		return nil, []Problem{{Path: "fields", Code: CodeRequired}}, nil
	default:
		return generatePut(in, change.Table, change.Put)
	}
}

func generatePut(in Instance, name string, given *Definition) (*Migration, []Problem, error) {
	_, exists := in.Tables[name]
	owned := exists && in.Component(name) != ""
	c := &checker{}
	w, err := checkWanted(c, in, name, given)
	var byHand *ByHandError
	if owned && errors.As(err, &byHand) {
		return nil, nil, &ComponentTableError{Table: name}
	}
	if err != nil || len(c.problems) > 0 {
		return nil, c.problems, err
	}
	p := newPlan(in, w)
	said := w.said()
	if _, fields := said["fields"]; owned && (fields || p.touches()) {
		return nil, nil, &ComponentTableError{Table: name}
	}
	m, err := writtenBy(p, said)
	return m, nil, err
}

// writtenBy is the migration of a plan, with what to count before applying it.
func writtenBy(p *plan, said map[string]any) (*Migration, error) {
	statements, err := p.statements()
	if err != nil {
		return nil, err
	}
	block, err := p.w.block(said)
	if err != nil {
		return nil, err
	}
	m := &Migration{Title: title("change", p.w.name), Text: script(statements, block)}
	if p.w.existing == nil {
		m.Title = title("create", p.w.name)
		return m, nil
	}
	m.Lost, m.Checks = p.lost(), p.checks()
	return m, nil
}

func script(statements []string, block string) string {
	var text strings.Builder
	for _, statement := range statements {
		text.WriteString(statement + ";\n")
	}
	if block != "" && len(statements) > 0 {
		text.WriteString("\n")
	}
	text.WriteString(block)
	return text.String()
}

func title(verb, name string) string {
	return verb + "_" + titleSigns.ReplaceAllString(strings.ToLower(name), "_")
}

func generateFunction(in Instance, change Change) (*Migration, []Problem, error) {
	if !functionName.MatchString(change.Function) {
		return nil, []Problem{{Path: "name", Code: CodePattern,
			Params: map[string]any{"pattern": functionName.String()}}}, nil
	}
	verb := "close"
	if change.Public {
		verb = "open"
	}
	m := &Migration{Title: title(verb, change.Function)}
	if in.PublicFunctions[change.Function] == change.Public {
		return m, nil, nil
	}
	text, err := blockText(map[string]any{"functions": map[string]any{
		change.Function: map[string]any{"public": change.Public}}})
	m.Text = text
	return m, nil, err
}

var functionName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
