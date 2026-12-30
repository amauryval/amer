package store

import "github.com/amauryval/amer/internal/schema"

// FileSource is what a file is: a content, or a link.
type FileSource interface {
	record() Record
}

// FileData is a content kept on the disk, under its identifier, and what was found in it. Width and
// Height are 0 for what is no image read.
type FileData struct {
	Content, Type, Digest string
	Size, Width, Height   int64
}

// Link is the address of a page or of a video elsewhere, and the type it tells.
type Link struct {
	URL, Type string
}

// NewFile is a file sent.
type NewFile struct {
	Name    string
	Private bool
	Source  FileSource
}

// FileEdit is what changes of a file, nil being kept. A source is of the kind of the one in place.
// Columns corrects the types of the columns of a data file, a nil one giving back the type found.
type FileEdit struct {
	Name    *string
	Private *bool
	Source  FileSource
	Columns map[string]*schema.Type
}

// FoundFile is a file someone may open: its served fields, the identifier of its content, which a
// link has not, the types corrected of its columns, and whether a visitor may open it too.
type FoundFile struct {
	Record  Record
	Content string
	Columns map[string]schema.Type
	Link    bool
	Public  bool
}

// RefusedKind is the refusal of what a link does not take from a content, or a content from a link.
func RefusedKind() error {
	return &InvalidError{Problems: []schema.Problem{{Path: schema.FileURL, Code: schema.CodeReadOnly}}}
}

func (d FileData) record() Record {
	orNull := func(size int64) any {
		if size == 0 {
			return nil
		}
		return size
	}
	return Record{schema.FileContent: d.Content, schema.FileType: d.Type, schema.FileDigest: d.Digest,
		schema.FileSize: d.Size, schema.FileWidth: orNull(d.Width), schema.FileHeight: orNull(d.Height),
		// Another content forgets the types corrected.
		schema.FileColumns: nil}
}

func (l Link) record() Record {
	return Record{schema.FileURL: l.URL, schema.FileType: l.Type}
}
