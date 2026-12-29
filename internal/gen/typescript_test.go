package gen_test

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/gen"
	"github.com/amauryval/amer/internal/realtime"
	"github.com/amauryval/amer/internal/schema"
)

func setupAdded() gen.Added {
	return gen.Added{Channels: map[string]realtime.Channel{
		"news":   {Public: true},
		"team":   {Roles: []string{"reader"}},
		"admins": {},
	}}
}

func setupFunctions() *schema.Schema {
	return &schema.Schema{Functions: map[string]schema.FunctionAccess{
		"open":   {Public: true},
		"mine":   {Users: true},
		"review": {Roles: []string{"editor"}},
		"hidden": {},
		"files":  {Public: true},
	}}
}

func setupItems(table schema.Table) *schema.Schema {
	table.Name = "items"
	return &schema.Schema{Tables: map[string]*schema.Table{"items": &table}}
}

func section(written []byte, head string) string {
	for _, block := range strings.Split(string(written), "\n\n") {
		if strings.HasPrefix(block, head) {
			return block
		}
	}
	return ""
}

func visitorPart(written []byte) string {
	var parts []string
	for _, head := range []string{"export interface Tables ", "export interface Filters ", "export interface Relations ",
		"export type PublicFunction ", "export type LiveTable ", "export type PublicChannel "} {
		parts = append(parts, section(written, head))
	}
	return strings.Join(parts, "\n\n")
}

func assertSection(t *testing.T, written []byte, head string, want, absent []string) {
	t.Helper()
	block := section(written, head)
	require.NotEmpty(t, block, head)
	for _, line := range want {
		assert.Contains(t, block, line)
	}
	for _, line := range absent {
		assert.NotContains(t, block, line)
	}
}

func Test_TypeScript(t *testing.T) {
	written := gen.TypeScript(setupSample(t), setupAdded())
	if *update {
		require.NoError(t, os.WriteFile(golden, written, 0o644))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)

	assert.Equal(t, string(want), string(written), "run go test ./internal/gen -update")
}

func Test_TypeScript_basePath(t *testing.T) {
	added := setupAdded()
	added.BasePath = "/amer"
	written := string(gen.TypeScript(setupSample(t), added))

	for _, want := range []string{"`/amer/api/table/", "'/amer/api/batch'", "`/amer/api/rpc/", "`/amer/api/files/",
		"'/amer/api/auth/session'", "}/amer/api/auth/login", "}/amer/ws"} {
		assert.Contains(t, written, want)
	}
	for _, absent := range []string{"`/api/", "'/api/", "}/api/", "}/ws", "/amer/amer"} {
		assert.NotContains(t, written, absent)
	}
}

func Test_TypeScript_names(t *testing.T) {
	name := `it's "a\b"` + "\n*/"
	s := &schema.Schema{
		Tables: map[string]*schema.Table{name: {Name: name, API: true,
			Fields: []*schema.Field{{Name: "a-b", Type: schema.Text, Values: []any{"it's"}, Required: true}},
			Public: &schema.Public{Fields: []string{"a-b"}}}},
		Functions: map[string]schema.FunctionAccess{"b": {Public: true}, "a": {Public: true}},
	}

	written := string(gen.TypeScript(s, gen.Added{}))

	assert.Contains(t, written, `    'it\'s "a\\b"\n*/': {`)
	assert.Contains(t, written, `'a-b': 'it\'s'`+"\n")
	assert.Contains(t, written, "export type PublicFunction = 'a' | 'b'\n")
}

func Test_TypeScript_functionsNotPublic(t *testing.T) {
	s := &schema.Schema{Functions: map[string]schema.FunctionAccess{
		"open":  {Public: true},
		"users": {Users: true},
		"roles": {Roles: []string{"editor"}},
	}}

	written := string(gen.TypeScript(s, gen.Added{}))

	assert.Contains(t, written, "export type PublicFunction = 'open'\n")
}

func Test_TypeScript_addressed(t *testing.T) {
	s := &schema.Schema{Functions: map[string]schema.FunctionAccess{
		"files": {Public: true},
		"open":  {Public: true},
	}}

	written := string(gen.TypeScript(s, gen.Added{Addressed: []string{"files"}}))

	assert.Contains(t, written, "export type PublicFunction = 'open'\n")
	assert.NotContains(t, written, "'files'")
}

func Test_TypeScript_empty(t *testing.T) {
	written := gen.TypeScript(&schema.Schema{Tables: map[string]*schema.Table{"items": {Name: "items", API: true}}}, gen.Added{})

	for _, want := range []string{"export interface Tables {}\n", "export interface Filters {}\n", "export type PublicFunction = never\n"} {
		assert.Contains(t, string(written), want)
	}
}

func Test_TypeScript_roles(t *testing.T) {
	withRoles := setupSample(t)
	withoutRoles := setupSample(t)
	withoutRoles.Tables["notes"].Roles = nil
	withoutRoles.Tables["private"].Roles = nil
	withoutRoles.Functions["review"] = schema.FunctionAccess{}
	withoutAdded := gen.Added{Channels: map[string]realtime.Channel{"news": {Public: true}, "team": {}, "admins": {}}}

	with := visitorPart(gen.TypeScript(withRoles, setupAdded()))

	require.Contains(t, with, "export type LiveTable = 'notes'")
	assert.Equal(t, visitorPart(gen.TypeScript(withoutRoles, withoutAdded)), with)
}

func Test_TypeScript_userTables(t *testing.T) {
	cases := []struct {
		name   string
		s      *schema.Schema
		want   []string
		absent []string
	}{
		{
			name: "whole table for a role",
			s: setupItems(schema.Table{API: true,
				Fields: []*schema.Field{{Name: "title", Type: schema.Text, Required: true}, {Name: "secret", Type: schema.Text}},
				Public: &schema.Public{Fields: []string{"title"}},
				Roles:  map[string]schema.Right{"reader": schema.RightRead}}),
			want: []string{"    items: {", "        secret: string | null"},
		},
		{
			name: "public view only without a role",
			s: setupItems(schema.Table{API: true,
				Fields: []*schema.Field{{Name: "title", Type: schema.Text, Required: true}, {Name: "secret", Type: schema.Text}},
				Public: &schema.Public{Fields: []string{"title"}}}),
			want:   []string{"        title: string"},
			absent: []string{"secret"},
		},
		{
			name: "json and lists are never null",
			s: setupItems(schema.Table{API: true,
				Fields: []*schema.Field{{Name: "data", Type: schema.JSON}, {Name: "tags", Type: schema.Relations}},
				Roles:  map[string]schema.Right{"reader": schema.RightRead}}),
			want:   []string{"        data: unknown", "        tags: string[]"},
			absent: []string{"| null"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assertSection(t, gen.TypeScript(c.s, gen.Added{}), "export interface UserTables ", c.want, c.absent)
		})
	}
}

func Test_TypeScript_userRelations(t *testing.T) {
	s := &schema.Schema{Tables: map[string]*schema.Table{
		"items": {Name: "items", API: true,
			Fields: []*schema.Field{
				{Name: "main", Type: schema.Relation, Target: "tags"},
				{Name: "owner", Type: schema.Relation, Target: "private"},
			},
			Roles: map[string]schema.Right{"reader": schema.RightRead}},
		"tags": {Name: "tags", API: true,
			Fields: []*schema.Field{{Name: "label", Type: schema.Text}},
			Public: &schema.Public{Fields: []string{"label"}}},
		"private": {Name: "private", API: true,
			Fields: []*schema.Field{{Name: "x", Type: schema.Text}}},
	}}

	assertSection(t, gen.TypeScript(s, gen.Added{}), "export interface UserRelations ",
		[]string{"        main: 'tags'"}, []string{"owner"})
}

func Test_TypeScript_creates(t *testing.T) {
	cases := []struct {
		name   string
		s      *schema.Schema
		want   []string
		absent []string
	}{
		{
			name: "writable table with its own fields",
			s: setupItems(schema.Table{API: true,
				Fields: []*schema.Field{
					{Name: "title", Type: schema.Text, Required: true},
					{Name: "note", Type: schema.Text},
					{Name: "rank", Type: schema.Integer, Required: true, HasDefault: true},
					{Name: "data", Type: schema.JSON},
					{Name: "tags", Type: schema.Relations},
					{Name: schema.ColumnCreatedAt, Type: schema.Instant},
					{Name: schema.ColumnVersion, Type: schema.Integer, Required: true},
				},
				Roles: map[string]schema.Right{"editor": schema.RightWrite}}),
			want: []string{"    items: {\n        id?: string\n        title: string\n        note?: string | null\n" +
				"        rank?: number\n        data?: unknown\n        tags?: string[]\n    }"},
			absent: []string{schema.ColumnCreatedAt, schema.ColumnVersion},
		},
		{
			name: "read role writes nothing",
			s: setupItems(schema.Table{API: true,
				Fields: []*schema.Field{{Name: "title", Type: schema.Text}},
				Roles:  map[string]schema.Right{"reader": schema.RightRead}}),
			want: []string{"export interface Creates {}"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assertSection(t, gen.TypeScript(c.s, gen.Added{}), "export interface Creates ", c.want, c.absent)
		})
	}
}

func Test_TypeScript_functionUnions(t *testing.T) {
	cases := []struct {
		name string
		s    *schema.Schema
		head string
		want string
	}{
		{name: "visitor's functions", s: setupFunctions(), head: "export type PublicFunction ", want: "export type PublicFunction = 'open'"},
		{name: "user's functions", s: setupFunctions(), head: "export type UserFunction ", want: "export type UserFunction = 'mine' | 'open' | 'review'"},
		{name: "no function for a visitor", s: &schema.Schema{Functions: map[string]schema.FunctionAccess{"mine": {Users: true}}},
			head: "export type PublicFunction ", want: "export type PublicFunction = never"},
		{name: "no function at all", s: &schema.Schema{}, head: "export type UserFunction ", want: "export type UserFunction = never"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			written := gen.TypeScript(c.s, gen.Added{Addressed: []string{"files"}})

			assert.Equal(t, c.want, section(written, c.head))
		})
	}
}

func Test_TypeScript_apiOff(t *testing.T) {
	s := setupItems(schema.Table{Realtime: true,
		Fields: []*schema.Field{{Name: "title", Type: schema.Text}},
		Public: &schema.Public{Fields: []string{"title"}},
		Roles:  map[string]schema.Right{"editor": schema.RightWrite, "reader": schema.RightRead}})
	written := gen.TypeScript(s, gen.Added{})

	for _, head := range []string{"export interface Tables ", "export interface UserTables ", "export interface Filters ",
		"export interface Relations ", "export interface UserRelations ", "export interface Creates "} {
		assertSection(t, written, head, []string{head + "{}"}, nil)
	}
	assert.Equal(t, "export type LiveTable = never", section(written, "export type LiveTable "))
	assert.Equal(t, "export type UserLiveTable = never", section(written, "export type UserLiveTable "))
}

func Test_TypeScript_channels(t *testing.T) {
	cases := []struct {
		name  string
		s     *schema.Schema
		added gen.Added
		head  string
		want  string
	}{
		{name: "visitor's channels", s: setupFunctions(), added: setupAdded(), head: "export type PublicChannel ", want: "export type PublicChannel = 'news'"},
		{name: "user's channels, a role named by a channel alone", s: &schema.Schema{}, added: setupAdded(), head: "export type UserChannel ",
			want: "export type UserChannel = 'news' | 'team'"},
		{name: "no channel for a visitor", s: &schema.Schema{}, added: gen.Added{Channels: map[string]realtime.Channel{"team": {Roles: []string{"reader"}}}},
			head: "export type PublicChannel ", want: "export type PublicChannel = never"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, section(gen.TypeScript(c.s, c.added), c.head))
		})
	}
}

func Test_TypeScript_liveTables(t *testing.T) {
	cases := []struct {
		name string
		s    *schema.Schema
		head string
		want string
	}{
		{name: "visitor follows a live table it reads",
			s: setupItems(schema.Table{API: true, Realtime: true, Fields: []*schema.Field{{Name: "title", Type: schema.Text}},
				Public: &schema.Public{Fields: []string{"title"}}}),
			head: "export type LiveTable ", want: "export type LiveTable = 'items'"},
		{name: "a table not realtime is not live",
			s: setupItems(schema.Table{API: true, Fields: []*schema.Field{{Name: "title", Type: schema.Text}},
				Public: &schema.Public{Fields: []string{"title"}}}),
			head: "export type LiveTable ", want: "export type LiveTable = never"},
		{name: "a role's live table is live for the user only",
			s: setupItems(schema.Table{API: true, Realtime: true, Fields: []*schema.Field{{Name: "title", Type: schema.Text}},
				Roles: map[string]schema.Right{"reader": schema.RightRead}}),
			head: "export type LiveTable ", want: "export type LiveTable = never"},
		{name: "a role's live table, for the user",
			s: setupItems(schema.Table{API: true, Realtime: true, Fields: []*schema.Field{{Name: "title", Type: schema.Text}},
				Roles: map[string]schema.Right{"reader": schema.RightRead}}),
			head: "export type UserLiveTable ", want: "export type UserLiveTable = 'items'"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, section(gen.TypeScript(c.s, gen.Added{}), c.head))
		})
	}
}
