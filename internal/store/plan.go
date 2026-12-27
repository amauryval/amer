package store

import "fmt"

// planMigrations returns all the migrations in the order of their series, and the missing ones.
func planMigrations(series []Series, done []applied) (all, pending []migration, err error) {
	recorded := map[migrationKey]applied{}
	last := map[string]int{}
	for _, a := range done {
		recorded[migrationKey{a.Component, a.Number}] = a
		last[a.Component] = max(last[a.Component], a.Number)
	}
	for _, s := range series {
		files, err := readSeries(s)
		if err != nil {
			return nil, nil, err
		}
		all = append(all, files...)
		for _, m := range files {
			a, known := recorded[m.key()]
			delete(recorded, m.key())
			switch {
			case known && a.fingerprint != m.fingerprint:
				return nil, nil, changedFile(fileName(m.number, m.title),
					fmt.Errorf("%s: modified since it was applied", m))
			case !known && m.number < last[m.component]:
				return nil, nil, changedFile(fileName(m.number, m.title),
					fmt.Errorf("%s: numbered before the last applied", m))
			case !known:
				pending = append(pending, m)
			}
		}
	}
	for _, a := range done {
		if _, missing := recorded[migrationKey{a.Component, a.Number}]; missing {
			return nil, nil, changedFile(fileName(a.Number, a.Title), fmt.Errorf("%s: applied but disappeared",
				migrationLabel(a.Component, a.Number, a.Title)))
		}
	}
	return all, pending, nil
}
