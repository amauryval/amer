package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_Schema_Named(t *testing.T) {
	s := &Schema{LastVersion: 2, Versions: []Version{
		{Name: "v1", VersionContent: VersionContent{On: true}},
		{Name: "v2"},
	}}
	cases := []struct {
		name         string
		version      string
		wantVersion  Version
		wantStanding Standing
	}{
		{name: "the current one", version: "v3", wantVersion: Version{Name: "v3", VersionContent: VersionContent{On: true}},
			wantStanding: CurrentVersion},
		{name: "a frozen version on", version: "v1", wantVersion: Version{Name: "v1", VersionContent: VersionContent{On: true}},
			wantStanding: FrozenVersion},
		{name: "a frozen version off", version: "v2", wantVersion: Version{Name: "v2"}, wantStanding: FrozenVersion},
		{name: "an unknown version", version: "v4", wantStanding: NoVersion},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			version, standing := s.Named("", c.version)
			assert.Equal(t, c.wantVersion, version)
			assert.Equal(t, c.wantStanding, standing)
		})
	}
}

func Test_Schema_Contract(t *testing.T) {
	items := []VersionTable{{Name: "a", Table: "items", Fields: []VersionField{{Name: "b", Field: "title"}}}}
	s := &Schema{
		Tables: map[string]*Table{"items": setupSchemaTable("items", true, "title")},
		Versions: []Version{
			{Name: "v1", VersionContent: VersionContent{On: true, Tables: items}},
			{Name: "v2", VersionContent: VersionContent{Tables: items}},
		},
		LastVersion: 2,
	}
	projected := map[string]*Table{"a": setupSchemaTable("a", true, "b")}
	cases := []struct {
		name       string
		version    string
		wantOK     bool
		wantSame   bool
		wantTables map[string]*Table
	}{
		{name: "the current one is the tables themselves", version: "v3", wantOK: true, wantSame: true},
		{name: "a frozen version on is projected", version: "v1", wantOK: true, wantTables: projected},
		{name: "a frozen version off is projected too", version: "v2", wantOK: true, wantTables: projected},
		{name: "an unknown version", version: "v4"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := s.Contract("", c.version)
			assert.Equal(t, c.wantOK, ok)
			switch {
			case !c.wantOK:
				assert.Nil(t, got)
			case c.wantSame:
				assert.Same(t, s, got)
			default:
				assert.Equal(t, c.wantTables, got.Tables)
			}
		})
	}
}
