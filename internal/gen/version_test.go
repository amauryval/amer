package gen_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/schema"
)

func setupVersioned() *schema.Schema {
	return &schema.Schema{
		Tables: map[string]*schema.Table{
			"posts": {Name: "posts", API: true, Realtime: true,
				Fields: []*schema.Field{
					{Name: "heading", Type: schema.Text, Required: true},
					{Name: "secret", Type: schema.Text},
					{Name: "owner", Type: schema.Relation, Target: "tags"},
				},
				Public: &schema.Public{Fields: []string{"heading"}},
				Roles:  map[string]schema.Right{"reader": schema.RightRead}},
			"tags": {Name: "tags", API: true,
				Fields: []*schema.Field{{Name: "label", Type: schema.Text}},
				Public: &schema.Public{Fields: []string{"label"}}},
		},
		Functions:   map[string]schema.FunctionAccess{"contact": {Public: true}},
		LastVersion: 1,
		Versions: []schema.Version{{Name: "v1", VersionContent: schema.VersionContent{On: true,
			Tables: []schema.VersionTable{{Name: "a", Table: "posts",
				Fields: []schema.VersionField{{Name: "title", Field: "heading"}}}}}}},
	}
}

func Test_VersionOpenAPI(t *testing.T) {
	s := setupVersioned()

	content, err := gen.VersionOpenAPI(s.Projected(s.Versions[0]), "v1", "", 3, sampleServed)
	require.NoError(t, err)
	var document map[string]any
	require.NoError(t, json.Unmarshal(content, &document))

	assert.Equal(t, map[string]string{
		"get /api/v1/table/a": "rules", "post /api/v1/table/a": "admin",
		"get /api/v1/table/a/export": "rules",
		"get /api/v1/table/a/{id}":   "rules", "patch /api/v1/table/a/{id}": "admin", "delete /api/v1/table/a/{id}": "admin",
		"post /api/v1/batch": "admin", "post /api/rpc/contact": "public",
	}, accessOf(t, document))
	assert.Contains(t, string(content), `"title"`)
	for _, absent := range []string{"posts", "heading", "secret", "owner", "tags"} {
		assert.NotContains(t, string(content), absent)
	}
}

func Test_VersionTypeScript(t *testing.T) {
	s := setupVersioned()
	written := string(gen.VersionTypeScript(s.Projected(s.Versions[0]), "v1", gen.Added{}))

	for _, want := range []string{"`/api/v1/table/", "'/api/v1/batch'", "'?version=v1&as=visitor'", "(base, '?version=v1')",
		"`/api/rpc/${encodeURIComponent(name)}", "'/api/auth/session"} {
		assert.Contains(t, written, want)
	}
	for _, absent := range []string{"`/api/table/", "'/api/batch'", "'?as=visitor'", "(base, '')",
		"posts", "heading", "secret", "owner", "tags"} {
		assert.NotContains(t, written, absent)
	}
}

func Test_VersionTypeScript_basePath(t *testing.T) {
	s := setupVersioned()
	written := string(gen.VersionTypeScript(s.Projected(s.Versions[0]), "v1", gen.Added{BasePath: "/amer"}))

	for _, want := range []string{"`/amer/api/v1/table/", "'/amer/api/v1/batch'", "'?version=v1&as=visitor'",
		"`/amer/api/rpc/${encodeURIComponent(name)}", "'/amer/api/auth/session", "}/amer/ws"} {
		assert.Contains(t, written, want)
	}
	for _, absent := range []string{"`/api/", "'/api/", "}/api/", "}/ws", "/amer/amer"} {
		assert.NotContains(t, written, absent)
	}
}

func deprecationOf(t *testing.T, document map[string]any) map[string]bool {
	t.Helper()
	got := map[string]bool{}
	for path, operations := range dig(t, document, "paths").(map[string]any) {
		for method, operation := range operations.(map[string]any) {
			deprecated, _ := operation.(map[string]any)["deprecated"].(bool)
			got[method+" "+path] = deprecated
		}
	}
	return got
}

func Test_VersionDeprecated(t *testing.T) {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	note := "/** @deprecated Version v1 of the API is deprecated. */\n"
	cases := []struct {
		name       string
		deprecated bool
	}{
		{name: "a deprecated version", deprecated: true},
		{name: "a version not deprecated"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupVersioned()
			version := s.Versions[0]
			if c.deprecated {
				version.DeprecatedAt = &at
			}
			contract := s.Projected(version)

			content, err := gen.VersionOpenAPI(contract, "v1", "", 3, sampleServed)
			require.NoError(t, err)
			var document map[string]any
			require.NoError(t, json.Unmarshal(content, &document))
			assert.Equal(t, map[string]bool{
				"get /api/v1/table/a": c.deprecated, "post /api/v1/table/a": c.deprecated,
				"get /api/v1/table/a/export": c.deprecated,
				"get /api/v1/table/a/{id}":   c.deprecated, "patch /api/v1/table/a/{id}": c.deprecated,
				"delete /api/v1/table/a/{id}": c.deprecated, "post /api/v1/batch": c.deprecated,
				"post /api/rpc/contact": false,
			}, deprecationOf(t, document))

			written := string(gen.VersionTypeScript(contract, "v1", gen.Added{}))
			if !c.deprecated {
				assert.NotContains(t, written, "@deprecated")
				return
			}
			assert.Equal(t, 2, strings.Count(written, note))
			assert.Contains(t, written, note+"export function createClient(")
			assert.Contains(t, written, note+"export function createUserClient(")
		})
	}
}
