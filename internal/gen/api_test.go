package gen_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/schema"
)

func setupNamedAPIs() *schema.Schema {
	s := &schema.Schema{
		Tables: map[string]*schema.Table{
			"items": {Name: "items", API: true, Realtime: true,
				Fields: []*schema.Field{{Name: "title", Type: schema.Text, Required: true}, {Name: "cover", Type: schema.File, Accept: []string{"*"}}},
				Roles:  map[string]schema.Right{"editor": schema.RightWrite, "reader": schema.RightRead}},
			"notes": {Name: "notes", API: true,
				Fields: []*schema.Field{{Name: "text", Type: schema.Text}},
				Roles:  map[string]schema.Right{"editor": schema.RightWrite}},
			"posts": {Name: "posts", API: true, Public: &schema.Public{Fields: []string{"heading"}},
				Fields: []*schema.Field{{Name: "heading", Type: schema.Text}},
				Roles:  map[string]schema.Right{"reader": schema.RightRead}},
		},
		Functions: map[string]schema.FunctionAccess{"contact": {Public: true}},
	}
	shop := []schema.VersionTable{
		{Name: "a", Table: "items", Allows: schema.Operations()},
		{Name: "b", Table: "posts", Allows: []string{schema.OpRead}},
		{Name: "c", Table: "notes", Allows: []string{schema.OpUpdate}},
	}
	s.APIs = map[string][]schema.Version{
		"shop": {
			{Name: "v1", VersionContent: schema.VersionContent{On: true, Tables: shop}},
			{Name: "v2", VersionContent: schema.VersionContent{On: true, Tables: shop}},
		},
		"quiet": {{Name: "v1", VersionContent: schema.VersionContent{On: true, Tables: []schema.VersionTable{
			{Name: "b", Table: "posts", Allows: []string{schema.OpRead}},
		}}}},
	}
	return s
}

func setupContract(t *testing.T, s *schema.Schema, api, name string) *schema.Schema {
	t.Helper()
	contract, ok := s.Contract(api, name)
	require.True(t, ok)
	return contract
}

func setupNamedAdded(base string) gen.Added {
	return gen.Added{BasePath: base, Channels: map[string]realtime.Channel{"team": {Roles: []string{"editor", "reader"}}}}
}

func operationsOf(t *testing.T, document map[string]any) []string {
	t.Helper()
	var got []string
	for path, operations := range dig(t, document, "paths").(map[string]any) {
		for method := range operations.(map[string]any) {
			got = append(got, method+" "+path)
		}
	}
	slices.Sort(got)
	return got
}

func shopOperations(base string) []string {
	return []string{
		"get " + base + "/table/a", "post " + base + "/table/a", "get " + base + "/table/a/{id}",
		"patch " + base + "/table/a/{id}", "delete " + base + "/table/a/{id}", "get " + base + "/table/a/export",
		"get " + base + "/table/b", "get " + base + "/table/b/{id}", "get " + base + "/table/b/export",
		"patch " + base + "/table/c/{id}",
		"post " + base + "/batch",
	}
}

func Test_NamedOpenAPI(t *testing.T) {
	s := setupNamedAPIs()
	cases := []struct {
		name    string
		api     string
		version string
		ref     string
		want    []string
	}{
		{name: "the current version of a named API", api: "shop", ref: "shop", want: shopOperations("/shop/api")},
		{name: "a frozen version of a named API", api: "shop", version: "v1", ref: "shop/v1",
			want: shopOperations("/shop/api/v1")},
		{name: "no batch when none writes", api: "quiet", ref: "quiet",
			want: []string{"get /quiet/api/table/b", "get /quiet/api/table/b/{id}", "get /quiet/api/table/b/export"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contract := setupContract(t, s, c.api, c.version)

			content, err := gen.VersionOpenAPI(contract, c.ref, "", 3, nil)
			require.NoError(t, err)
			var document map[string]any
			require.NoError(t, json.Unmarshal(content, &document))

			want := slices.Clone(c.want)
			slices.Sort(want)
			assert.Equal(t, want, operationsOf(t, document))
		})
	}
}

func Test_NamedTypeScript(t *testing.T) {
	contract := setupContract(t, setupNamedAPIs(), "shop", "")

	written := string(gen.VersionTypeScript(contract, "shop", setupNamedAdded("")))

	assert.Equal(t, "export type CreateTables = 'a'", section([]byte(written), "export type CreateTables "))
	assert.Equal(t, "export type UpdateTables = 'a' | 'c'", section([]byte(written), "export type UpdateTables "))
	assert.Equal(t, "export type DeleteTables = 'a'", section([]byte(written), "export type DeleteTables "))
}

func Test_NamedAddresses(t *testing.T) {
	s := setupNamedAPIs()
	cases := []struct {
		name    string
		version string
		ref     string
		base    string
		want    []string
	}{
		{name: "the current version, no prefix", ref: "shop",
			want: []string{"`/shop/api/table/", "'/shop/api/batch'", "}/shop/ws", "'/api/auth/session",
				"`/api/rpc/${encodeURIComponent(name)}"}},
		{name: "a frozen version, no prefix", version: "v1", ref: "shop/v1",
			want: []string{"`/shop/api/v1/table/", "'/shop/api/v1/batch'", "}/shop/ws", "'/api/auth/session",
				"`/api/rpc/${encodeURIComponent(name)}"}},
		{name: "the current version under a prefix", ref: "shop", base: "/base",
			want: []string{"`/base/shop/api/table/", "'/base/shop/api/batch'", "}/base/shop/ws",
				"'/base/api/auth/session", "`/base/api/rpc/${encodeURIComponent(name)}"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			contract := setupContract(t, s, "shop", c.version)

			written := string(gen.VersionTypeScript(contract, c.ref, setupNamedAdded(c.base)))

			for _, want := range c.want {
				assert.Contains(t, written, want)
			}
			assert.NotContains(t, written, "/base/base/")
			assert.NotContains(t, written, "/shop/shop/")
			assert.NotContains(t, written, "`/api/table/")
		})
	}
}

func Test_FileUrl(t *testing.T) {
	cases := []struct {
		name string
		base string
		want []string
	}{
		{name: "no prefix", want: []string{"`/api/files/", "fileUrl(", "search.set('width'", "search.set('download', 'true')"}},
		{name: "under a prefix", base: "/base", want: []string{"`/base/api/files/", "fileUrl(", "search.set('width'", "search.set('download', 'true')"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			written := string(gen.TypeScript(setupSample(t), gen.Added{BasePath: c.base}))

			for _, want := range c.want {
				assert.Contains(t, written, want)
			}
		})
	}
}
