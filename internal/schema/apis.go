package schema

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

// MainAPI is the name of the API at /api; the code writes it "".
const MainAPI = "main"

var apiName = regexp.MustCompile(`^[a-z][a-z0-9-]{0,39}$`)

// Standing is what the name of a version of an API stands for.
type Standing int

// NoVersion names nothing, CurrentVersion follows the tables, FrozenVersion keeps what it serves: a
// frozen one, or the current one of a named API.
const (
	NoVersion Standing = iota
	CurrentVersion
	FrozenVersion
)

// History is one API: its frozen versions by number, its current one, nil for the main API whose
// follows the tables, and the last number taken.
type History struct {
	Frozen  []Version
	Current *Version
	Last    int
}

// CurrentName is the name of the current version.
func (h History) CurrentName() string {
	if h.Current != nil {
		return h.Current.Name
	}
	return VersionName(h.Last + 1)
}

// published is what the APIs keep of their versions.
type published struct {
	main  []Version
	last  int
	named map[string][]Version
}

func (s *Schema) published() published {
	return published{s.Versions, s.LastVersion, s.APIs}
}

func (in Instance) published() published {
	return published{in.Versions, in.LastVersion, in.APIs}
}

// history is that of an API, "" the main one, false when there is none of that name.
func (p published) history(api string) (History, bool) {
	if api == "" {
		return History{Frozen: p.main, Last: p.last}, true
	}
	versions := p.named[api]
	if len(versions) == 0 {
		return History{}, false
	}
	current := versions[len(versions)-1]
	last, _ := VersionNumber(current.Name)
	return History{Frozen: versions[:len(versions)-1], Current: &current, Last: last}, true
}

// kept are all the contents held, under their qualified names.
func (p published) kept() []Version {
	all := slices.Clone(p.main)
	for _, api := range slices.Sorted(maps.Keys(p.named)) {
		for _, version := range p.named[api] {
			version.Name = QualifiedName(api, version.Name)
			all = append(all, version)
		}
	}
	return all
}

// History returns that of an API, "" the main one, false when there is none of that name.
func (s *Schema) History(api string) (History, bool) {
	return s.published().history(api)
}

// Kept are the contents all the APIs hold, under their qualified names.
func (s *Schema) Kept() []Version {
	return s.published().kept()
}

// APINames are those of the named APIs, sorted.
func (s *Schema) APINames() []string {
	return slices.Sorted(maps.Keys(s.APIs))
}

// Named tells what a name stands for in an API, "" being its current version, with that version:
// the one following the tables is on and lists no table.
func (s *Schema) Named(api, name string) (Version, Standing) {
	history, known := s.History(api)
	if !known {
		return Version{}, NoVersion
	}
	current := history.CurrentName()
	if name == "" {
		name = current
	}
	switch {
	case name != current:
		if version, frozen := versionNamed(history.Frozen, name); frozen {
			return version, FrozenVersion
		}
		return Version{}, NoVersion
	case history.Current != nil:
		return *history.Current, FrozenVersion
	default:
		return Version{Name: name, VersionContent: VersionContent{On: true}}, CurrentVersion
	}
}

// ServedVersion returns a version of an API keeping what it serves, when it is on.
func (s *Schema) ServedVersion(api, name string) (Version, bool) {
	version, standing := s.Named(api, name)
	return version, standing == FrozenVersion && version.On
}

func versionNamed(versions []Version, name string) (Version, bool) {
	for _, version := range versions {
		if version.Name == name {
			return version, true
		}
	}
	return Version{}, false
}

// QualifiedName is how a version of an API is told: v1 for the main one, shop/v1 for another.
func QualifiedName(api, version string) string {
	if api == "" {
		return version
	}
	return api + "/" + version
}

// SplitName is the API and the version of a qualified name.
func SplitName(qualified string) (api, version string) {
	api, version, named := strings.Cut(qualified, "/")
	if !named {
		return "", qualified
	}
	return api, version
}

func validVersionName(qualified string) bool {
	api, version := SplitName(qualified)
	_, numbered := VersionNumber(version)
	return numbered && (!strings.Contains(qualified, "/") || apiNameProblem(api) == "")
}

// ParseRef reads how a client or a description is asked for: "" and v1 of the main API, shop the
// current version of a named one, shop/v1 one of its versions. False when it is none of these.
func ParseRef(ref string) (api, version string, ok bool) {
	if _, numbered := VersionNumber(ref); numbered || ref == "" {
		return "", ref, true
	}
	api, version, versioned := strings.Cut(ref, "/")
	if api == MainAPI {
		api = ""
	} else if apiNameProblem(api) != "" {
		return "", "", false
	}
	_, numbered := VersionNumber(version)
	return api, version, !versioned || numbered
}
