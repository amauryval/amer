package store

import "fmt"

// pendingMigrations returns the files not applied yet, in the order of their series, once those
// applied are all there and unchanged.
func pendingMigrations(series []Series, done []applied) (pending []migration, err error) {
	recorded := map[migrationKey]applied{}
	last := map[string]int{}
	for _, a := range done {
		recorded[a.key()] = a
		last[a.component] = max(last[a.component], a.number)
	}
	for _, s := range series {
		files, err := readSeries(s)
		if err != nil {
			return nil, err
		}
		for _, m := range files {
			a, known := recorded[m.key()]
			delete(recorded, m.key())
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
		if _, missing := recorded[a.key()]; missing {
			return nil, fmt.Errorf("%s: applied but disappeared", migrationLabel(a.component, a.number, a.title))
		}
	}
	return pending, nil
}
