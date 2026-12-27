package store

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupListField(name, table string) string {
	return `{"name":"` + name + `","type":"relations","table":"` + table + `"}`
}

func setupRenamedList(name, was, table string) string {
	return `{"name":"` + name + `","was":"` + was + `","type":"relations","table":"` + table + `"}`
}

func setupRelationField(name, table string) string {
	return `{"name":"` + name + `","type":"relation","table":"` + table + `"}`
}

func Test_Store_Change_ListRename(t *testing.T) {
	cases := []struct {
		name  string
		after []string
		want  map[string]string
	}{
		{
			name:  "a rename keeps the content",
			after: []string{setupRenamedList("renamed", "first", "tags"), setupListField("second", "tags")},
			want:  map[string]string{"renamed": "first", "second": "second"},
		},
		{
			name:  "two lists swap their names",
			after: []string{setupRenamedList("first", "second", "tags"), setupRenamedList("second", "first", "tags")},
			want:  map[string]string{"first": "second", "second": "first"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "tags", fieldTitle)
			t1 := setupCreatedID(t, s, "tags", Record{"title": "1"})
			t2 := setupCreatedID(t, s, "tags", Record{"title": "2"})
			setupApply(t, s, "items", fieldTitle, setupListField("first", "tags"), setupListField("second", "tags"))
			id := setupCreatedID(t, s, "items", Record{"first": []string{t1, t2}, "second": []string{t2}})
			before := setupGet(t, s, "items", id)

			setupApply(t, s, "items", append([]string{fieldTitle}, c.after...)...)

			after := setupGet(t, s, "items", id)
			for name, was := range c.want {
				assert.Equal(t, before[was], after[name], name)
			}
		})
	}
}

func Test_Store_Change_ListToRelation(t *testing.T) {
	cases := []struct {
		name     string
		size     int
		records  int
		wantLost int
	}{
		{name: "records with two elements lose the others", size: 2, records: 4, wantLost: 4},
		{name: "records with one element lose nothing", size: 1, records: 2, wantLost: 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "tags", fieldTitle)
			tags := []string{
				setupCreatedID(t, s, "tags", Record{"title": "1"}),
				setupCreatedID(t, s, "tags", Record{"title": "2"}),
			}
			setupApply(t, s, "items", fieldTitle, setupListField("labels", "tags"))
			ids := make([]string, 0, c.records)
			for range c.records {
				ids = append(ids, setupCreatedID(t, s, "items", Record{"labels": tags[:c.size]}))
			}
			change := setupPut(t, setupVersion(t, s), "items", fieldTitle,
				`{"name":"labels","type":"relation","table":"tags"}`)

			planned := setupPlanned(t, s, change)
			require.Contains(t, planned.Lost, "labels")
			setupChanged(t, s, change)

			assert.Equal(t, c.wantLost, planned.Lost["labels"])
			for _, id := range ids {
				assert.Equal(t, tags[0], setupGet(t, s, "items", id)["labels"])
			}
		})
	}
}

func Test_Store_Change_RelationToList(t *testing.T) {
	cases := []struct {
		name     string
		from     string
		to       string
		target   string
		wantLost int
	}{
		{name: "same target and name", from: "label", to: "label", target: "tags"},
		{name: "same target, new name", from: "label", to: "labels", target: "tags"},
		{name: "new target loses the value outside it", from: "label", to: "label", target: "a", wantLost: 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupStore(t, setupChangeOptions(t))
			setupApply(t, s, "tags", fieldTitle)
			setupApply(t, s, "a", fieldTitle)
			t1 := setupCreatedID(t, s, "tags", Record{"title": "1"})
			setupApply(t, s, "items", fieldTitle, setupRelationField(c.from, "tags"))
			id := setupCreatedID(t, s, "items", Record{c.from: t1})
			change := setupPut(t, setupVersion(t, s), "items", fieldTitle, setupRenamedList(c.to, c.from, c.target))

			planned := setupPlanned(t, s, change)
			require.Contains(t, planned.Lost, c.to)
			setupChanged(t, s, change)

			assert.Equal(t, c.wantLost, planned.Lost[c.to])
			want := []string{t1}
			if c.wantLost > 0 {
				want = []string{}
			}
			assert.Equal(t, want, setupGet(t, s, "items", id)[c.to])
		})
	}
}

func Test_Store_Change_ListWasUnknown(t *testing.T) {
	s := setupStore(t, setupChangeOptions(t))
	setupApply(t, s, "tags", fieldTitle)
	setupApply(t, s, "items", fieldTitle, setupRelationField("label", "tags"))
	change := setupPut(t, setupVersion(t, s), "items", fieldTitle, setupRenamedList("labels", "zz", "tags"))

	_, err := s.Change(context.Background(), change)

	var invalid *InvalidError
	require.True(t, errors.As(err, &invalid))
	require.Len(t, invalid.Problems, 1)
	assert.Equal(t, "fields.labels.was", invalid.Problems[0].Path)
	assert.Equal(t, "unknown", invalid.Problems[0].Code)
}

func Test_Store_Change_ListReplay(t *testing.T) {
	opts := setupChangeOptions(t)
	s := setupStore(t, opts)
	setupApply(t, s, "tags", fieldTitle)
	t1 := setupCreatedID(t, s, "tags", Record{"title": "1"})
	setupApply(t, s, "items", fieldTitle, setupRelationField("label", "tags"))
	id := setupCreatedID(t, s, "items", Record{"label": t1})
	require.NoError(t, s.Close())
	earlier := setupCopyOptions(t, opts)
	s = setupStore(t, opts)
	setupApply(t, s, "items", fieldTitle, setupRenamedList("label", "label", "tags"))
	want := setupDescribed(t, s).Tables["items"].Definition
	require.NoError(t, s.Close())

	replayed := setupStore(t, earlier)

	assert.Equal(t, []string{t1}, setupGet(t, replayed, "items", id)["label"])
	assert.Equal(t, want, setupDescribed(t, replayed).Tables["items"].Definition)
}

func Test_Store_Change_ListHandWritten(t *testing.T) {
	cases := []struct {
		name    string
		script  string
		was     string
		wantErr string
	}{
		{name: "a hand-written migration makes a relation a list", script: `ALTER TABLE "items" DROP COLUMN "label";`,
			was: "label"},
		{name: "a was naming no list stops the start", script: `SELECT 1;`, was: "zz", wantErr: `was: no list "zz"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			opts := setupChangeOptions(t)
			first := setupStore(t, opts)
			setupApply(t, first, "tags", fieldTitle)
			t1 := setupCreatedID(t, first, "tags", Record{"title": "1"})
			setupApply(t, first, "items", fieldTitle, setupRelationField("label", "tags"))
			id := setupCreatedID(t, first, "items", Record{"label": t1})
			require.NoError(t, first.Close())
			block := fmt.Sprintf(`/* amer {"tables":{"items":{"fields":{"labels":{"type":"relations","table":"tags","was":"%s"}}}}} */`, c.was)
			setupWriteFile(t, opts.MigrationsDir, "0003_lists.sql", c.script+"\n"+block)

			if c.wantErr != "" {
				_, err := Open(context.Background(), opts)
				assert.ErrorContains(t, err, c.wantErr)
				return
			}
			s := setupStore(t, opts)
			assert.Equal(t, []string{t1}, setupGet(t, s, "items", id)["labels"])
		})
	}
}
