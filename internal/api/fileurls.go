package api

import (
	"net/http"
	"net/url"

	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Every file answered goes out through here, with the url of its content; a link has its own.

// addressFiles gives each content its url, under the prefix and without the domain.
func (s *server) addressFiles(records ...store.Record) {
	for _, file := range records {
		digest, content := file[schema.FileDigest].(string)
		id, known := file[schema.ColumnID].(string)
		if content && known {
			file[schema.FileURL] = s.base + "/api/files/" + url.PathEscape(id) + "?v=" + url.QueryEscape(digest)
		}
	}
}

// addressIncluded gives their url to the files a read includes.
func (s *server) addressIncluded(answer any) {
	var included store.Included
	switch read := answer.(type) {
	case store.Page:
		included = read.Included
	case store.Item:
		included = read.Included
	}
	for _, file := range included[schema.FilesTable] {
		s.addressFiles(file)
	}
}

// writeFile answers one file.
func (s *server) writeFile(w http.ResponseWriter, r *http.Request, status int, file store.Record) {
	s.addressFiles(file)
	s.writeJSON(w, r, status, store.Item{Item: file})
}
