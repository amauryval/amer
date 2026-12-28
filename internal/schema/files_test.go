package schema

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Generate_FileAccepted(t *testing.T) {
	cases := []struct {
		name string
		put  string
	}{
		{name: "a file taking any type", put: `{"fields":[{"name":"a","type":"file"}]}`},
		{name: "a file taking a family of types", put: `{"fields":[{"name":"a","type":"file","accept":["image/*"]}]}`},
		{name: "files taking two types", put: `{"fields":[{"name":"a","type":"files","accept":["image/png","application/pdf"]}]}`},
		{name: "a file taking any type", put: `{"fields":[{"name":"a","type":"file","accept":["*"]}]}`},
		{name: "files taking a family of links", put: `{"fields":[{"name":"a","type":"files","accept":["link/*"]}]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := setupInstance(t, setupItemsColumns())

			m, problems, err := Generate(in, Change{Table: "tags", Put: setupDefinition(t, c.put)})

			require.NoError(t, err)
			assert.Empty(t, problems)
			assert.NotNil(t, m)
		})
	}
}

func Test_Generate_FileProblems(t *testing.T) {
	cases := []struct {
		name  string
		table string
		put   string
		want  []Problem
	}{
		{name: "an accept list empty", put: `{"fields":[{"name":"a","type":"file","accept":[]}]}`,
			want: []Problem{{Path: "fields.a.accept", Code: CodeRequired}}},
		{name: "an accept type that is no type of file", put: `{"fields":[{"name":"a","type":"file","accept":["image"]}]}`,
			want: []Problem{{Path: "fields.a.accept", Code: CodePattern, Params: map[string]any{"pattern": mediaKind.String()}}}},
		{name: "an accept type named twice", put: `{"fields":[{"name":"a","type":"file","accept":["image/png","image/png"]}]}`,
			want: []Problem{{Path: "fields.a.accept", Code: CodeDuplicate}}},
		{name: "an accept with a wildcard type", put: `{"fields":[{"name":"a","type":"file","accept":["*/image"]}]}`,
			want: []Problem{{Path: "fields.a.accept", Code: CodePattern, Params: map[string]any{"pattern": mediaKind.String()}}}},
		{name: "an accept on a text", put: `{"fields":[{"name":"a","type":"text","accept":["image/png"]}]}`,
			want: []Problem{{Path: "fields.a.accept", Code: CodeUnknown}}},
		{name: "a table on a file", put: `{"fields":[{"name":"a","type":"file","table":"parents"}]}`,
			want: []Problem{{Path: "fields.a.table", Code: CodeUnknown}}},
		{name: "a table on files", put: `{"fields":[{"name":"a","type":"files","table":"parents"}]}`,
			want: []Problem{{Path: "fields.a.table", Code: CodeUnknown}}},
		{name: "an on_delete on a file", put: `{"fields":[{"name":"a","type":"file","on_delete":"cascade"}]}`,
			want: []Problem{{Path: "fields.a.on_delete", Code: CodeUnknown}}},
		{name: "a relation to the files", put: `{"fields":[{"name":"a","type":"relation","table":"_files"}]}`,
			want: []Problem{{Path: "fields.a.table", Code: CodeUnknown}}},
		{name: "a relation to the meta table", put: `{"fields":[{"name":"a","type":"relation","table":"_meta"}]}`,
			want: []Problem{{Path: "fields.a.table", Code: CodeUnknown}}},
		{name: "a required file added to an existing table", table: "items",
			put:  `{"fields":[{"name":"x","type":"file","required":true}]}`,
			want: []Problem{{Path: "fields.x.required", Code: CodeRequired}}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			table := c.table
			if table == "" {
				table = "tags"
			}
			in := setupInstance(t, setupItemsColumns())

			m, problems, err := Generate(in, Change{Table: table, Put: setupDefinition(t, c.put)})

			require.NoError(t, err)
			assert.Nil(t, m)
			assert.ElementsMatch(t, c.want, problems)
		})
	}
}

func Test_Generate_FileUnsupported(t *testing.T) {
	const coverBlock = `{"tables":{"items":{"fields":{"cover":{"type":"file"}}}}}`
	cases := []struct {
		name      string
		described bool
		edits     []func(*Definition)
		wantField string
	}{
		{name: "a text made a file", edits: []func(*Definition){editField("title", func(f *FieldDefinition) {
			f.Type = File
		})}, wantField: "title"},
		{name: "a relation made a file", edits: []func(*Definition){editField("parent_id", func(f *FieldDefinition) {
			f.Type, f.Table = File, ""
		})}, wantField: "parent_id"},
		{name: "a file made a text", described: true, edits: []func(*Definition){editField("cover", func(f *FieldDefinition) {
			f.Type = Text
		})}, wantField: "cover"},
		{name: "a file made a relation", described: true, edits: []func(*Definition){editField("cover", func(f *FieldDefinition) {
			f.Type, f.Table = Relation, "parents"
		})}, wantField: "cover"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			columns := setupItemsColumns()
			block := `{}`
			if c.described {
				columns["items"] = append(columns["items"], Column{Name: "cover", Declared: "TEXT", References: FilesTable})
				block = coverBlock
			}
			in := setupInstance(t, columns, block)

			m, problems, err := Generate(in, Change{Table: "items", Put: setupEdited(in, "items", c.edits...)})

			var unsupported *UnsupportedError
			require.ErrorAs(t, err, &unsupported)
			assert.Equal(t, "items", unsupported.Table)
			assert.Equal(t, c.wantField, unsupported.Field)
			assert.Nil(t, m)
			assert.Empty(t, problems)
		})
	}
}

func Test_Field_Takes(t *testing.T) {
	cases := []struct {
		name      string
		accept    []string
		mediaType string
		want      bool
	}{
		{name: "any type when none is named", mediaType: "application/pdf", want: true},
		{name: "the type named", accept: []string{"image/png"}, mediaType: "image/png", want: true},
		{name: "another subtype than the one named", accept: []string{"image/png"}, mediaType: "image/jpeg"},
		{name: "any subtype of a family", accept: []string{"image/*"}, mediaType: "image/jpeg", want: true},
		{name: "a type starting like a family", accept: []string{"image/*"}, mediaType: "imagex/png"},
		{name: "one of several types", accept: []string{"application/pdf", "image/*"}, mediaType: "image/gif", want: true},
		{name: "no link when none is named", mediaType: "link/page"},
		{name: "any type of content", accept: []string{"*"}, mediaType: "image/png", want: true},
		{name: "any type of link", accept: []string{"*"}, mediaType: "link/page", want: true},
		{name: "a family of links", accept: []string{"link/*"}, mediaType: "link/video", want: true},
		{name: "a content in a family of links", accept: []string{"link/*"}, mediaType: "image/png"},
		{name: "a link in a family of images", accept: []string{"image/*"}, mediaType: "link/image"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			field := &Field{Type: File, Accept: c.accept}

			assert.Equal(t, c.want, field.Takes(c.mediaType))
		})
	}
}

func Test_DecodeDefinition_fileRoundTrip(t *testing.T) {
	decoded := setupDefinition(t, `{"fields":[{"name":"cover","type":"file","required":true,"accept":["image/*"]},`+
		`{"name":"docs","type":"files","accept":["application/pdf"]}]}`)

	encoded, err := json.Marshal(decoded)
	require.NoError(t, err)

	assert.Equal(t, decoded, setupDefinition(t, string(encoded)))
}
