package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

const filesRules = `/* amer {"tables":{` +
	`"items":{"api":true,"fields":{"title":{"type":"text"},` +
	`"cover":{"type":"file","accept":["image/*"]},"secret":{"type":"file"},"docs":{"type":"files"}},` +
	`"roles":{"editor":"write","viewer":"read"},"public":{"fields":["title","cover"],"where":{"title":"open"}}},` +
	`"parents":{"api":true,"fields":{"title":{"type":"text"},"doc":{"type":"file"}},"roles":{"editor":"read"}},` +
	`"notes":{"api":true,"fields":{"doc":{"type":"file"}},"roles":{"sender":"write"}},` +
	`"archive":{"api":false,"fields":{"doc":{"type":"file"}},"public":{"fields":["doc"]}},` +
	`"clips":{"api":true,"fields":{"title":{"type":"text"},"any":{"type":"file","accept":["*"]},` +
	`"video":{"type":"file","accept":["link/video"]},"links":{"type":"files","accept":["link/*"]},` +
	`"gallery":{"type":"files","accept":["*"]}},"roles":{"editor":"read"},` +
	`"public":{"fields":["title","any"],"where":{"title":"open"}}}}} */`

const (
	linkPage  = "link/page"
	linkVideo = "link/video"
)

var (
	sender = rules.Who{ID: "u1", Roles: []string{"sender"}}
	stray  = rules.Who{ID: "u2"}
)

func setupFilesOptions(tb testing.TB) Options {
	tb.Helper()
	return setupOptions(tb.TempDir(), setupSeries(
		setupTable("items", "title TEXT", "cover TEXT REFERENCES _files(id)", "secret TEXT REFERENCES _files(id)"),
		setupTable("parents", "title TEXT", "doc TEXT REFERENCES _files(id)"),
		setupTable("notes", "doc TEXT REFERENCES _files(id)"),
		setupTable("archive", "doc TEXT REFERENCES _files(id)"),
		setupTable("clips", "title TEXT", "any TEXT REFERENCES _files(id)", "video TEXT REFERENCES _files(id)"),
		filesRules))
}

func setupFilesStore(tb testing.TB) *Store {
	tb.Helper()
	return setupStore(tb, setupFilesOptions(tb))
}

func setupNewFile(name string, private bool) NewFile {
	return NewFile{Name: name, Private: private, Source: FileData{Content: "content-" + name, Type: "image/png", Digest: "digest", Size: 3}}
}

func setupNewLink(name string, private bool) NewFile {
	return NewFile{Name: name, Private: private, Source: Link{URL: "https://a.test/a.html", Type: linkPage}}
}

func setupFile(tb testing.TB, s *Store, by rules.Who, private bool) string {
	tb.Helper()
	return setupSent(tb, s, by, setupNewFile("a.png", private))
}

func setupSent(tb testing.TB, s *Store, by rules.Who, file NewFile) string {
	tb.Helper()
	record, err := s.CreateFile(context.Background(), by, file)
	require.NoError(tb, err)
	return record[columnID].(string)
}

func setupHeld(tb testing.TB, s *Store, holder, id string) string {
	tb.Helper()
	holds := map[string]Write{
		"open cover":   {Op: Create, Table: "items", Values: Record{"title": "open", "cover": id}},
		"closed cover": {Op: Create, Table: "items", Values: Record{"title": "closed", "cover": id}},
		"open secret":  {Op: Create, Table: "items", Values: Record{"title": "open", "secret": id}},
		"parent doc":   {Op: Create, Table: "parents", Values: Record{"title": "p", "doc": id}},
		"archive doc":  {Op: Create, Table: "archive", Values: Record{"doc": id}},
		"open any":     {Op: Create, Table: "clips", Values: Record{"title": "open", "any": id}},
		"closed any":   {Op: Create, Table: "clips", Values: Record{"title": "closed", "any": id}},
		"open gallery": {Op: Create, Table: "clips", Values: Record{"title": "open", "gallery": []string{id}}},
		"video":        {Op: Create, Table: "clips", Values: Record{"title": "v", "video": id}},
	}
	return setupApplied(tb, s, holds[holder])[0][columnID].(string)
}

func Test_Store_FindFile(t *testing.T) {
	cases := []struct {
		name       string
		sender     rules.Who
		private    bool
		holds      []string
		who        rules.Who
		link       bool
		wantFound  bool
		wantPublic bool
	}{
		{name: "the administrator opens a file held in a hidden field", who: admin, holds: []string{"open secret"}, wantFound: true},
		{name: "the administrator opens an unheld private file", who: admin, private: true, wantFound: true},
		{name: "a visitor opens a file through a shown field", holds: []string{"open cover"}, wantFound: true, wantPublic: true},
		{name: "a visitor opens no file through a hidden field", holds: []string{"open secret"}},
		{name: "a visitor opens no file of a record failing the where", holds: []string{"closed cover"}},
		{name: "a visitor opens no file of a table the api does not serve", holds: []string{"archive doc"}},
		{name: "a visitor opens no private file", private: true, holds: []string{"open cover"}},
		{name: "a role holder of the table opens its private file", who: editor, private: true, holds: []string{"closed cover"}, wantFound: true},
		{name: "a role reading the table opens its private file", who: editor, private: true, holds: []string{"parent doc"}, wantFound: true},
		{name: "a user without role opens a shown file as a visitor", who: stray, holds: []string{"open cover"}, wantFound: true, wantPublic: true},
		{name: "a file held by two records opens through the shown one", holds: []string{"parent doc", "open cover"}, wantFound: true, wantPublic: true},
		{name: "a file held only by a record not shown is closed to a visitor", holds: []string{"parent doc"}},
		{name: "the sender opens a private file unheld", sender: sender, private: true, who: sender, wantFound: true},
		{name: "the sender opens no file held by a record they cannot read", sender: sender, holds: []string{"parent doc"}, who: sender},
		{name: "the sender opens a held file through a shown field", sender: sender, holds: []string{"open cover"}, who: sender,
			wantFound: true, wantPublic: true},
		{name: "another sender opens no unheld file", sender: rules.Who{ID: "u2", Roles: []string{"sender"}}, private: true, who: sender},
		{name: "the administrator opens an unheld private link", who: admin, private: true, link: true, wantFound: true},
		{name: "a visitor opens a link through a shown field", holds: []string{"open any"}, link: true, wantFound: true, wantPublic: true},
		{name: "a visitor opens no link through a hidden field", holds: []string{"open gallery"}, link: true},
		{name: "a visitor opens no link of a record failing the where", holds: []string{"closed any"}, link: true},
		{name: "a visitor opens no private link", private: true, holds: []string{"open any"}, link: true},
		{name: "a role reading the table opens its private link", who: editor, private: true, holds: []string{"open gallery"},
			link: true, wantFound: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			by := admin
			if c.sender.SignedIn() {
				by = c.sender
			}
			file := setupNewFile("a.png", c.private)
			if c.link {
				file = setupNewLink("a.html", c.private)
			}
			id := setupSent(t, s, by, file)
			for _, holder := range c.holds {
				setupHeld(t, s, holder, id)
			}

			found, err := s.FindFile(context.Background(), id, c.who)

			if !c.wantFound {
				assert.ErrorIs(t, err, ErrNotFound)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, id, found.Record[columnID])
			assert.Equal(t, c.wantPublic, found.Public)
			assert.Equal(t, c.link, found.Link)
		})
	}
}

func Test_Store_MaySendFiles(t *testing.T) {
	viewer := rules.Who{Roles: []string{"viewer"}}
	cases := []struct {
		name string
		who  rules.Who
		want bool
	}{
		{name: "the administrator", who: admin, want: true},
		{name: "a role writing a table with a file field", who: editor, want: true},
		{name: "a role writing a table of files only", who: sender, want: true},
		{name: "a role only reading", who: viewer},
		{name: "a visitor", who: rules.Who{}},
		{name: "a user without role", who: stray},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)

			assert.Equal(t, c.want, s.MaySendFiles(c.who))
		})
	}
}

func Test_Store_CreateFile(t *testing.T) {
	viewer := rules.Who{Roles: []string{"viewer"}}
	cases := []struct {
		name    string
		by      rules.Who
		wantErr error
	}{
		{name: "the administrator", by: admin},
		{name: "a sender", by: sender},
		{name: "a visitor", by: rules.Who{}, wantErr: ErrForbidden},
		{name: "a role only reading", by: viewer, wantErr: ErrForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)

			record, err := s.CreateFile(context.Background(), c.by, setupNewFile("a.png", false))

			if c.wantErr != nil {
				assert.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.NotEmpty(t, record[columnID])
		})
	}
}

func Test_Store_UpdateFile(t *testing.T) {
	const renamed = "b.png"
	cases := []struct {
		name         string
		sender       rules.Who
		private      bool
		holds        []string
		by           rules.Who
		base         int64
		mediaType    string
		wantErr      error
		wantInvalid  bool
		wantConflict bool
	}{
		{name: "the sender while unheld", sender: sender, by: sender},
		{name: "the sender once held and openable", sender: sender, holds: []string{"open cover"}, by: sender, wantErr: ErrForbidden},
		{name: "the sender once held and not openable", sender: sender, holds: []string{"closed cover"}, by: sender, wantErr: ErrNotFound},
		{name: "a user who did not send it", sender: sender, by: stray, wantErr: ErrNotFound},
		{name: "the administrator once held", sender: sender, holds: []string{"closed cover"}, by: admin},
		{name: "a wrong version", by: admin, base: 99, wantConflict: true},
		{name: "a type a holder takes", holds: []string{"open cover"}, by: admin, mediaType: "image/jpeg"},
		{name: "a type a holder refuses", holds: []string{"open cover"}, by: admin, mediaType: "application/pdf", wantInvalid: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			created := admin
			if c.sender.SignedIn() {
				created = c.sender
			}
			id := setupFile(t, s, created, c.private)
			for _, holder := range c.holds {
				setupHeld(t, s, holder, id)
			}
			edit := FileEdit{Name: ptr(renamed)}
			if c.mediaType != "" {
				edit = FileEdit{Source: FileData{Content: "other", Type: c.mediaType, Digest: "other", Size: 4}}
			}

			updated, err := s.UpdateFile(context.Background(), c.by, id, c.base, edit)

			switch {
			case c.wantConflict:
				var conflict *ConflictError
				require.ErrorAs(t, err, &conflict)
				require.NotNil(t, conflict.Current)
				assert.NotContains(t, conflict.Current, schema.FileContent)
				assert.NotContains(t, conflict.Current, schema.FileSender)
			case c.wantInvalid:
				var invalid *InvalidError
				require.ErrorAs(t, err, &invalid)
				assert.Equal(t, []schema.Problem{{Path: schema.FileType, Code: schema.CodeAccept,
					Params: map[string]any{"accept": []string{"image/*"}}}}, invalid.Problems)
			case c.wantErr != nil:
				assert.ErrorIs(t, err, c.wantErr)
			default:
				require.NoError(t, err)
				assert.Equal(t, id, updated[columnID])
			}
		})
	}
}

func Test_Store_DeleteFile(t *testing.T) {
	cases := []struct {
		name          string
		sender        rules.Who
		holds         []string
		by            rules.Who
		wantErr       error
		wantReference bool
	}{
		{name: "the sender while unheld", sender: sender, by: sender},
		{name: "the sender once held and openable", sender: sender, holds: []string{"open cover"}, by: sender, wantErr: ErrForbidden},
		{name: "the sender once held and not openable", sender: sender, holds: []string{"closed cover"}, by: sender, wantErr: ErrNotFound},
		{name: "the administrator while unheld", by: admin},
		{name: "the administrator once held", holds: []string{"closed cover"}, by: admin, wantReference: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupFilesStore(t)
			created := admin
			if c.sender.SignedIn() {
				created = c.sender
			}
			id := setupFile(t, s, created, false)
			for _, holder := range c.holds {
				setupHeld(t, s, holder, id)
			}

			err := s.DeleteFile(context.Background(), c.by, id, 0)

			switch {
			case c.wantReference:
				var referenced *ReferencedError
				require.ErrorAs(t, err, &referenced)
			case c.wantErr != nil:
				assert.ErrorIs(t, err, c.wantErr)
			default:
				require.NoError(t, err)
			}
		})
	}
}

func ptr[T any](value T) *T {
	return &value
}
