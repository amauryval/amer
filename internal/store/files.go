package store

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"time"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
)

// FileData is a content kept on the disk, under its identifier, and what was found in it. Width and
// Height are 0 for what is no image read.
type FileData struct {
	Content, Type, Digest string
	Size, Width, Height   int64
}

// NewFile is a file sent.
type NewFile struct {
	Name    string
	Private bool
	Data    FileData
}

// FileEdit is what changes of a file, nil being kept.
type FileEdit struct {
	Name    *string
	Private *bool
	Data    *FileData
}

// FoundFile is a file someone may open: its served fields, the identifier of its content, and
// whether a visitor may open it too.
type FoundFile struct {
	Record  Record
	Content string
	Public  bool
}

func (d FileData) record() Record {
	orNull := func(size int64) any {
		if size == 0 {
			return nil
		}
		return size
	}
	return Record{schema.FileContent: d.Content, schema.FileType: d.Type, schema.FileDigest: d.Digest,
		schema.FileSize: d.Size, schema.FileWidth: orNull(d.Width), schema.FileHeight: orNull(d.Height)}
}

// MaySendFiles reports whether who may send files.
func (s *Store) MaySendFiles(who rules.Who) bool {
	current, _ := s.Current()
	return rules.SendsFiles(current, who)
}

// FindFile finds a file as who may open it, ErrNotFound when they may not.
func (s *Store) FindFile(ctx context.Context, id string, who rules.Who) (FoundFile, error) {
	var found FoundFile
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		view := rules.Files(current.schema, who)
		query, problems := view.One(id, nil)
		if problems != nil {
			return &InvalidError{Problems: problems}
		}
		rows, err := records{db: tx}.rows(ctx, view, query.Statement)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return ErrNotFound
		}
		found.Record = view.Record(rows[0])
		visitor := rules.Files(current.schema, rules.Who{}).Opens(id)
		open, err := readStrings(ctx, tx, visitor.SQL, visitor.Args...)
		if err != nil {
			return err
		}
		found.Public = len(open) > 0
		return tx.QueryRowContext(ctx, "SELECT content FROM "+quote(schema.FilesTable)+" WHERE id = ?", id).
			Scan(&found.Content)
	})
	return found, err
}

// ListFiles reads one page of the files, for the administrator.
func (s *Store) ListFiles(ctx context.Context, params url.Values) (Page, error) {
	var page Page
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, current *catalog) error {
		who := rules.Who{Administrator: true}
		var err error
		page, err = records{db: tx, schema: current.schema, view: rules.Files(current.schema, who), who: who}.
			page(ctx, params)
		return err
	})
	return page, err
}

// SweepFiles removes the files that nothing has held since before, by the passes made until now: each
// notes when it first finds a file held by nothing, and forgets it once a record holds it again.
func (s *Store) SweepFiles(ctx context.Context, now, before time.Time) error {
	return s.Write(ctx, func(tx *Tx) error {
		held := rules.Held(tx.catalog.schema)
		files := quote(schema.FilesTable)
		for _, step := range []rules.Statement{
			{SQL: "UPDATE " + files + " SET unheld_since = NULL WHERE unheld_since IS NOT NULL AND " + held.SQL, Args: held.Args},
			{SQL: "UPDATE " + files + " SET unheld_since = ? WHERE unheld_since IS NULL AND NOT " + held.SQL,
				Args: append([]any{formatInstant(now)}, held.Args...)},
			{SQL: "DELETE FROM " + files + " WHERE unheld_since < ?", Args: []any{formatInstant(before)}},
		} {
			if _, err := tx.exec(step.SQL, step.Args...); err != nil {
				return err
			}
		}
		return nil
	})
}

// FileContents lists the identifiers of the contents the files name.
func (s *Store) FileContents(ctx context.Context) ([]string, error) {
	var contents []string
	err := s.read(ctx, func(ctx context.Context, tx *sql.Tx, _ *catalog) error {
		var err error
		contents, err = readStrings(ctx, tx, "SELECT content FROM "+quote(schema.FilesTable))
		return err
	})
	return contents, err
}

// CreateFile records a file by sends, ErrForbidden when they may send none.
func (s *Store) CreateFile(ctx context.Context, by rules.Who, file NewFile) (Record, error) {
	var created Record
	err := s.Write(ctx, func(tx *Tx) error {
		if !rules.SendsFiles(tx.catalog.schema, by) {
			return ErrForbidden
		}
		record := file.Data.record()
		record[schema.FileName], record[schema.FilePrivate] = file.Name, file.Private
		record[schema.FileSender] = nil
		if by.ID != "" {
			record[schema.FileSender] = by.ID
		}
		stored, err := tx.create(tx.catalog.files, record, &writing{})
		if err == nil {
			created = rules.Files(tx.catalog.schema, rules.Who{Administrator: true}).Only(stored)
		}
		return err
	})
	return created, err
}

// UpdateFile changes a file by may change; a base other than 0 is the version expected.
func (s *Store) UpdateFile(ctx context.Context, by rules.Who, id string, base int64, edit FileEdit) (Record, error) {
	var updated Record
	err := s.Write(ctx, func(tx *Tx) error {
		var err error
		updated, err = tx.updateFile(by, id, base, edit)
		return err
	})
	return updated, err
}

// DeleteFile removes a file by may change, refused while a record holds it.
func (s *Store) DeleteFile(ctx context.Context, by rules.Who, id string, base int64) error {
	return s.Write(ctx, func(tx *Tx) error {
		current, err := tx.changeableFile(by, id, base)
		if err != nil {
			return err
		}
		return tx.erase(doomed{table: tx.catalog.files, id: id, before: current})
	})
}

func (t *Tx) updateFile(by rules.Who, id string, base int64, edit FileEdit) (Record, error) {
	current, err := t.changeableFile(by, id, base)
	if err != nil {
		return nil, err
	}
	record := Record{}
	if edit.Data != nil {
		if err := t.takenByHolders(id, edit.Data.Type); err != nil {
			return nil, err
		}
		record = edit.Data.record()
	}
	if edit.Name != nil {
		record[schema.FileName] = *edit.Name
	}
	if edit.Private != nil {
		record[schema.FilePrivate] = *edit.Private
	}
	stored, err := t.change(t.catalog.files, id, 0, record, &writing{})
	if err != nil {
		return nil, err
	}
	if err := t.signalHolders(current, stored); err != nil {
		return nil, err
	}
	return rules.Files(t.catalog.schema, rules.Who{Administrator: true}).Only(stored), nil
}

// changeableFile reads a file by may change: the administrator any, who sent it while nothing
// holds it.
func (t *Tx) changeableFile(by rules.Who, id string, base int64) (Record, error) {
	current, err := t.read(t.catalog.files, id)
	if err != nil {
		return nil, err
	}
	view := rules.Files(t.catalog.schema, by)
	if !by.Administrator {
		if err := t.sentAndUnheld(view, by, current); err != nil {
			return nil, err
		}
	}
	current, err = t.current(t.catalog.files, id, base)
	var conflict *ConflictError
	if errors.As(err, &conflict) {
		conflict.Current = view.Only(conflict.Current)
	}
	return current, err
}

func (t *Tx) sentAndUnheld(view *rules.View, by rules.Who, file Record) error {
	id, _ := file[columnID].(string)
	open, err := t.opens(view, id)
	if err != nil {
		return err
	}
	if !open {
		return ErrNotFound
	}
	if !by.SignedIn() || file[schema.FileSender] != by.ID {
		return ErrForbidden
	}
	for _, holding := range rules.Holdings(t.catalog.schema, id) {
		held, err := t.exists(holding.Held.SQL, holding.Held.Args...)
		if err != nil {
			return err
		}
		if held {
			return ErrForbidden
		}
	}
	return nil
}

// takenByHolders refuses a new type of content that a field holding the file does not take.
func (t *Tx) takenByHolders(id, mediaType string) error {
	for _, holding := range rules.Holdings(t.catalog.schema, id) {
		if holding.Field.Takes(mediaType) {
			continue
		}
		held, err := t.exists(holding.Held.SQL, holding.Held.Args...)
		if err != nil {
			return err
		}
		if held {
			return &InvalidError{Problems: []schema.Problem{holding.Field.AcceptProblem(schema.FileType)}}
		}
	}
	return nil
}

// signalHolders notes the tables holding a file changed, a visitor being told when they may open it
// through one before or after.
func (t *Tx) signalHolders(before, after Record) error {
	open := before[schema.FilePrivate] == false || after[schema.FilePrivate] == false
	id, _ := after[columnID].(string)
	for _, holding := range rules.Holdings(t.catalog.schema, id) {
		held, err := t.exists(holding.Held.SQL, holding.Held.Args...)
		if err != nil {
			return err
		}
		if !held {
			continue
		}
		shown := false
		if open && holding.Shown != nil {
			if shown, err = t.exists(holding.Shown.SQL, holding.Shown.Args...); err != nil {
				return err
			}
		}
		t.signal(holding.Table, shown)
	}
	return nil
}
