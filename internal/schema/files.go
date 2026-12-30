package schema

// FilesTable is the engine's table of the files, which the file fields point at.
const FilesTable = "_files"

// The columns of a file besides those of every record. content, the identifier of what the disk
// holds, and sender, who sent it, are never served. A file has a content or a url.
const (
	FileName    = "name"
	FileType    = "type"
	FileSize    = "size"
	FileDigest  = "digest"
	FilePrivate = "private"
	FileWidth   = "width"
	FileHeight  = "height"
	FileContent = "content"
	FileSender  = "sender"
	FileURL     = "url"
	FileColumns = "columns"
)

var fileRecords = newFileRecords()

func newFileRecords() *Table {
	table := &Table{Name: FilesTable, byName: map[string]*Field{}}
	for _, field := range []*Field{
		{Name: FileName, Type: Text, Required: true},
		{Name: FileType, Type: Text, Required: true},
		{Name: FileURL, Type: Text},
		{Name: FileSize, Type: Integer},
		{Name: FileDigest, Type: Text},
		{Name: FilePrivate, Type: Boolean, Required: true},
		{Name: FileWidth, Type: Integer},
		{Name: FileHeight, Type: Integer},
		{Name: FileContent},
		{Name: FileSender},
		{Name: FileColumns},
	} {
		table.add(field)
	}
	return table
}

// FileRecords is the table of the files; it is part of no schema.
func FileRecords() *Table {
	return fileRecords
}
