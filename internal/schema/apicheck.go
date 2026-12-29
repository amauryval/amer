package schema

import (
	"regexp"
	"slices"
)

var versionLike = regexp.MustCompile(`^v[0-9]+$`)

// apiNameProblem is the code of what forbids a name of a named API, "" when nothing does.
func apiNameProblem(name string) string {
	switch {
	case name == "":
		return CodeRequired
	case !apiName.MatchString(name):
		return CodePattern
	case slices.Contains([]string{"api", "ws", MainAPI}, name) || versionLike.MatchString(name):
		return CodeReserved
	default:
		return ""
	}
}

// newAPIName notes what forbids a named API to take that name.
func (c *checker) newAPIName(in Instance, name string, taken bool) {
	switch code := apiNameProblem(name); {
	case code == CodePattern:
		c.add("name", code, map[string]any{"pattern": apiName.String()})
	case code != "":
		c.add("name", code, nil)
	case len(in.APIs[name]) > 0:
		c.add("name", CodeDuplicate, nil)
	case taken:
		c.add("name", CodeTaken, nil)
	}
}

// APIRename is a named API taking another name, with all it keeps.
type APIRename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Valid reports names two named APIs may have.
func (r APIRename) Valid() bool {
	return apiNameProblem(r.From) == "" && apiNameProblem(r.To) == ""
}

func renameAPI(in Instance, change VersionChange) (*Effect, []Problem, error) {
	to := *change.Rename
	if to == change.API {
		return &Effect{}, nil, nil
	}
	c := &checker{}
	if c.newAPIName(in, to, change.Taken); len(c.problems) > 0 {
		return nil, c.problems, nil
	}
	return &Effect{APIRename: &APIRename{From: change.API, To: to}}, nil, nil
}

// createAPI makes a named API: its current version, numbered after the last one the name took.
func createAPI(in Instance, change VersionChange) (*Effect, []Problem, error) {
	c := &checker{}
	c.newAPIName(in, change.API, change.Taken)
	content := VersionContent{On: true, Tables: []VersionTable{}}
	if change.Put != nil {
		content.Tables = normalizedTables(change.Put.Tables)
	} else {
		c.add("tables", CodeRequired, nil)
	}
	if problems := append(c.problems, checkContent(in, content.Tables)...); len(problems) > 0 {
		return nil, problems, nil
	}
	name := VersionName(in.Numbers[change.API] + 1)
	effect := versionEffect(QualifiedName(change.API, name), &content)
	effect.Created = name
	return effect, nil, nil
}

// dropAPI deletes every version of a named API.
func dropAPI(api string, history History) *Effect {
	changed := map[string]*VersionContent{}
	for _, version := range history.Frozen {
		changed[QualifiedName(api, version.Name)] = nil
	}
	if history.Current != nil {
		changed[QualifiedName(api, history.Current.Name)] = nil
	}
	return &Effect{Block: &Block{versions: changed}}
}
