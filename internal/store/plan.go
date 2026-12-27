package store

import "fmt"

type migrationKey struct {
	component string
	number    int
}

// planMigrations returns the missing migrations in the order they are applied.
func planMigrations(series []Series, done []applied) ([]migration, error) {
	recorded := map[migrationKey]applied{}
	last := map[string]int{}
	for _, a := range done {
		recorded[migrationKey{a.Component, a.Number}] = a
		last[a.Component] = max(last[a.Component], a.Number)
	}
	var pending []migration
	for _, s := range series {
		files, err := readSeries(s)
		if err != nil {
			return nil, err
		}
		for _, m := range files {
			key := migrationKey{m.component, m.number}
			a, known := recorded[key]
			delete(recorded, key)
			switch {
			case known && a.fingerprint != m.fingerprint:
				return nil, fmt.Errorf("%s: modified since it was applied", m)
			case !known && m.number < last[m.component]:
				return nil, fmt.Errorf("%s: numbered before the last applied", m)
			case !known:
				pending = append(pending, m)
			}
		}
	}
	for _, a := range done {
		if _, missing := recorded[migrationKey{a.Component, a.Number}]; missing {
			return nil, fmt.Errorf("%s: applied but disappeared",
				migrationLabel(a.Component, a.Number, a.Title))
		}
	}
	return pending, nil
}
