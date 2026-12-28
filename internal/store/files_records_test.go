package store

import (
	"context"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

func setupPdf(tb testing.TB, s *Store) string {
	tb.Helper()
	record, err := s.CreateFile(context.Background(), admin, NewFile{Name: "a.pdf",
		Source: FileData{Content: "content-pdf", Type: "application/pdf", Digest: "digest", Size: 3}})
	require.NoError(tb, err)
	return record[columnID].(string)
}

func setupSentBy(by rules.Who) func(testing.TB, *Store) string {
	return func(tb testing.TB, s *Store) string {
		return setupFile(tb, s, by, false)
	}
}

func Test_Store_Apply_fileProblems(t *testing.T) {
	cases := []struct {
		name       string
		file       func(testing.TB, *Store) string
		by         rules.Who
		wantCode   string
		wantParams map[string]any
	}{
		{name: "a missing file", file: func(testing.TB, *Store) string { return "missing" }, by: admin,
			wantCode: schema.CodeUnknownRecord, wantParams: map[string]any{"table": schema.FilesTable}},
		{name: "a file sent by another user and held by nothing", file: setupSentBy(sender), by: editor,
			wantCode: schema.CodeUnknownRecord, wantParams: map[string]any{"table": schema.FilesTable}},
		{name: "a file of a type the field does not take", file: setupPdf, by: admin,
			wantCode: schema.CodeAccept, wantParams: map[string]any{"accept": []string{"image/*"}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			item := setupApplied(t, s, Write{Op: Create, Table: "items", Values: Record{"title": "a"}})[0][columnID].(string)

			problems := applyProblems(t, s, c.by, item, Record{"cover": c.file(t, s)})

			require.Len(t, problems, 1)
			assert.Equal(t, c.wantCode, problems[0].Code)
			assert.Equal(t, c.wantParams, problems[0].Params)
		})
	}
}

func Test_Store_Apply_fileKept(t *testing.T) {
	s := setupFilesStore(t)
	file := setupFile(t, s, admin, true)
	item := setupApplied(t, s, Write{Op: Create, Table: "items", Values: Record{"title": "a", "cover": file}})[0][columnID].(string)

	_, err := s.Apply(context.Background(), editor, []Write{{Op: Update, Table: "items", ID: item, Version: 1,
		Values: Record{"title": "b", "cover": file}}})

	require.NoError(t, err)
}

func Test_Store_List_fileIncluded(t *testing.T) {
	cases := []struct {
		name    string
		private bool
		want    bool
	}{
		{name: "a visitor reads a shown public file", want: true},
		{name: "a visitor reads no private file", private: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			file := setupFile(t, s, admin, c.private)
			setupApplied(t, s, Write{Op: Create, Table: "items", Values: Record{"title": "open", "cover": file}})

			page, err := s.List(context.Background(), "items", rules.Who{}, url.Values{"include": {"cover"}})

			require.NoError(t, err)
			if !c.want {
				assert.Empty(t, page.Included[schema.FilesTable])
				return
			}
			served := page.Included[schema.FilesTable][file]
			require.NotNil(t, served)
			assert.Equal(t, "a.png", served["name"])
			assert.NotContains(t, served, schema.FileContent)
			assert.NotContains(t, served, schema.FileSender)
		})
	}
}

func Test_Store_List_fileFilter(t *testing.T) {
	s := setupFilesStore(t)
	file := setupFile(t, s, admin, false)
	setupApplied(t, s,
		Write{Op: Create, Table: "items", Values: Record{"title": "a", "docs": []string{file}}},
		Write{Op: Create, Table: "items", Values: Record{"title": "b"}})

	page, err := s.List(context.Background(), "items", admin, setupQuery(t, "filter[docs][has]=id:f", map[string]string{"f": file}))

	require.NoError(t, err)
	require.Len(t, page.Items, 1)
	assert.Equal(t, "a", page.Items[0]["title"])
}

func Test_Store_FilesUnreachable(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T, s *Store) error
	}{
		{name: "a list", run: func(t *testing.T, s *Store) error {
			_, err := s.List(context.Background(), schema.FilesTable, admin, nil)
			return err
		}},
		{name: "a create in a write", run: func(t *testing.T, s *Store) error {
			return s.Write(context.Background(), func(tx *Tx) error {
				_, err := tx.Create(schema.FilesTable, Record{schema.FileName: "a.png"})
				return err
			})
		}},
		{name: "a drop of a change", run: func(t *testing.T, s *Store) error {
			_, err := s.Change(context.Background(), setupDrop(setupVersion(t, s), schema.FilesTable))
			return err
		}},
		{name: "a definition of a change", run: func(t *testing.T, s *Store) error {
			_, err := s.Change(context.Background(), setupPut(t, setupVersion(t, s), schema.FilesTable, fieldTitle))
			return err
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)

			assert.Error(t, c.run(t, s))
		})
	}
	t.Run("the description", func(t *testing.T) {
		s := setupFilesStore(t)

		assert.NotContains(t, setupDescribed(t, s).Tables, schema.FilesTable)
	})
}
