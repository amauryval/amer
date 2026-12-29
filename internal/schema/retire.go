package schema

import "time"

// Retirement deprecates, or deletes, every frozen version before the one kept.
type Retirement struct {
	Keep   string // a frozen version or the current one
	Delete bool
}

func retireVersions(in Instance, retirement Retirement) (*Effect, []Problem, error) {
	_, frozen := versionNamed(in.Versions, retirement.Keep)
	if !frozen && retirement.Keep != VersionName(in.LastVersion+1) {
		return nil, []Problem{{Path: "keep", Code: CodeUnknown}}, nil
	}
	kept, _ := VersionNumber(retirement.Keep)
	effect, changed := &Effect{Retired: []string{}}, map[string]*VersionContent{}
	for _, version := range in.Versions {
		if number, _ := VersionNumber(version.Name); number >= kept {
			continue
		}
		effect.Retired = append(effect.Retired, version.Name)
		switch {
		case retirement.Delete:
			changed[version.Name] = nil
		case version.DeprecatedAt == nil:
			content := version.VersionContent
			content.DeprecatedAt = deprecationTime(in.Now)
			changed[version.Name] = &content
		}
	}
	if len(changed) > 0 {
		effect.Block = &Block{versions: changed}
	}
	return effect, nil, nil
}

// deprecationTime is a time as a deprecation keeps it: UTC, to the second.
func deprecationTime(at time.Time) *time.Time {
	kept := at.UTC().Truncate(time.Second)
	return &kept
}
