package schema

// NewTable is the table the definition would create, or what is wrong with it.
func NewTable(in Instance, name string, definition *Definition) (*Table, []Problem, error) {
	c := &checker{}
	wanted, err := checkWanted(c, in, name, name, definition)
	if err != nil || len(c.problems) > 0 {
		return nil, c.problems, err
	}
	return wanted.table, nil, nil
}
