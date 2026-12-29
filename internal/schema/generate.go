package schema

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Instance is what a change is made from.
type Instance struct {
	Tables     map[string]Existing
	Functions  map[string]FunctionAccess // those opened to someone
	Components []string                  // their tables are changed by their own files
	AdminRole  string                    // the administrator's role, which no rule names
	Versions   []Version                 // the frozen ones of the API, by number
	// LastVersion is the number of the last version ever frozen, deleted ones included.
	LastVersion int
	APIs        map[string][]Version // the named APIs, as in Schema
	Numbers     map[string]int
	Now         time.Time // the time of a deprecation
}

func (in Instance) tables() map[string]*Table {
	tables := make(map[string]*Table, len(in.Tables))
	for name, existing := range in.Tables {
		tables[name] = existing.Table
	}
	return tables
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

// Change puts or drops a table, sets who may call a function, or changes a version of the API.
type Change struct {
	Table    string
	Put      *Definition
	Drop     bool
	Function string
	Access   FunctionAccess
	API      *VersionChange
}

// Effect is what a change does: the statements and the rules to apply, and what to count in the
// database before applying them.
type Effect struct {
	Statements []string
	Block      *Block            // the rules the change says, nil when none
	Lost       map[string]string // by field or table, the query counting the records losing a value
	Checks     []Check
	Rename     *TableRename // made once the rest is applied under the former name, nil when none
	APIRename  *APIRename   // nil when no API takes another name
	Created    string       // the version of an API frozen, or the first one of an API made
	Retired    []string     // the versions before the one a retirement keeps
}

// Empty reports a change of nothing.
func (e *Effect) Empty() bool {
	return len(e.Statements) == 0 && e.Block == nil && e.Rename == nil && e.APIRename == nil
}

// Check looks for the records breaking a new constraint. With a Probe, Query lists the values it
// checks; without, Query counts the records breaking Code.
type Check struct {
	Path   string
	Code   string
	Params map[string]any // told with the number of records
	Query  string
	Probe  *Field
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
	case change.API != nil:
		return generateVersion(in, *change.API)
	case change.Function != "":
		return generateFunction(in, change)
	}
	effect, problems, err := generateTable(in, change)
	if err != nil || len(problems) > 0 {
		return effect, problems, err
	}
	if err := followVersions(in, change, effect); err != nil {
		return nil, nil, err
	}
	return effect, nil, nil
}

func generateTable(in Instance, change Change) (*Effect, []Problem, error) {
	switch {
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
