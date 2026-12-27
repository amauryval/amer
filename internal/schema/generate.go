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
	Components      []string // their tables are changed by their own files
	AdminRole       string   // the administrator's role, which no table names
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

// Effect is what a change does: the statements and the rules to apply, and what to count in the
// database before applying them.
type Effect struct {
	Statements []string
	Block      *Block            // the rules the change says, nil when none
	Lost       map[string]string // by field or table, the query counting the records losing a value
	Checks     []Check
	Rename     *TableRename // made once the rest is applied under the former name, nil when none
}

// Empty reports a change of nothing.
func (e *Effect) Empty() bool {
	return len(e.Statements) == 0 && e.Block == nil && e.Rename == nil
}

// Check looks for the records breaking a new constraint. With a Probe, Query lists the values it
// checks; without, Query counts the records breaking Code.
type Check struct {
	Path  string
	Code  string
	Query string
	Probe *Field
}

// UnsupportedError is a change the engine does not make.
type UnsupportedError struct {
	Table, Field string
}

func (e *UnsupportedError) Error() string {
	return fmt.Sprintf("%s.%s: this change is not supported", e.Table, e.Field)
}

// ComponentTableError is a change of the table of a component beyond what is served of it.
type ComponentTableError struct {
	Table string
}

func (e *ComponentTableError) Error() string {
	return fmt.Sprintf("table %q: its component alone changes it, but for what is served of it", e.Table)
}

// Generate tells what a change does, or what is wrong with it.
func Generate(in Instance, change Change) (*Effect, []Problem, error) {
	switch {
	case change.Function != "":
		return generateFunction(in, change)
	case change.Drop && in.Component(change.Table) != "":
		return nil, nil, &ComponentTableError{Table: change.Table}
	case change.Drop:
		return &Effect{Statements: []string{"DROP TABLE " + Quote(change.Table)},
			Lost: map[string]string{change.Table: "SELECT count(*) FROM " + Quote(change.Table)}}, nil, nil
	case change.Put == nil || change.Put.Fields == nil:
		return nil, []Problem{{Path: "fields", Code: CodeRequired}}, nil
	case change.Put.Was != "" && change.Put.Was != change.Table:
		return generateRename(in, change.Table, change.Put)
	default:
		return generatePut(&checker{}, in, change.Table, change.Table, change.Put)
	}
}

// generatePut creates the table name or brings it to the definition; as is the name it takes.
func generatePut(c *checker, in Instance, name, as string, given *Definition) (*Effect, []Problem, error) {
	_, exists := in.Tables[name]
	owned := exists && in.Component(name) != ""
	w, err := checkWanted(c, in, name, as, given)
	var unsupported *UnsupportedError
	if owned && errors.As(err, &unsupported) {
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
	effect, err := effectOf(p, said)
	return effect, nil, err
}

// effectOf is the effect of a plan, with what to count before applying it.
func effectOf(p *plan, said map[string]any) (*Effect, error) {
	statements, err := p.statements()
	if err != nil {
		return nil, err
	}
	block, err := p.w.block(said)
	if err != nil {
		return nil, err
	}
	effect := &Effect{Statements: statements, Block: block}
	if p.w.existing != nil {
		effect.Lost, effect.Checks = p.lost(), p.checks()
	}
	return effect, nil
}

func generateFunction(in Instance, change Change) (*Effect, []Problem, error) {
	if !functionName.MatchString(change.Function) {
		return nil, []Problem{{Path: "name", Code: CodePattern,
			Params: map[string]any{"pattern": functionName.String()}}}, nil
	}
	if in.PublicFunctions[change.Function] == change.Public {
		return &Effect{}, nil, nil
	}
	block, err := blockOf(map[string]any{"functions": map[string]any{
		change.Function: map[string]any{"public": change.Public}}})
	return &Effect{Block: block}, nil, err
}

var functionName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
