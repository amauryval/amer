package api

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/amauryval/amer/internal/files"
	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

// Files keeps the records of the files, within the rights of who asks.
type Files interface {
	MaySendFiles(who rules.Who) bool
	FindFile(ctx context.Context, id string, who rules.Who) (store.FoundFile, error)
	ListFiles(ctx context.Context, params url.Values) (store.Page, error)
	CreateFile(ctx context.Context, by rules.Who, file store.NewFile) (store.Record, error)
	UpdateFile(ctx context.Context, by rules.Who, id string, base int64, edit store.FileEdit) (store.Record, error)
	DeleteFile(ctx context.Context, by rules.Who, id string, base int64) error
}

// Contents keeps the contents of the files.
type Contents interface {
	Keep(content io.Reader, name string) (store.FileData, error)
	Open(id string) (io.ReadSeekCloser, error)
	Reduce(ctx context.Context, id string, width int) (files.Image, bool, error)
	Remove(id string) error
}

func (s *server) fileRoutes() []Route {
	get, files, file := http.MethodGet, "/api/files", "/api/files/{id}"
	return []Route{
		{Method: get, Pattern: files, Access: AccessAdmin, handle: s.listFiles},
		{Method: http.MethodPost, Pattern: files, Access: AccessRules, handle: s.signedIn(s.createFile),
			upload: true},
		{Method: http.MethodPost, Pattern: "/api/files/links", Access: AccessRules, handle: s.signedIn(s.createLink),
			sharesAddress: true},
		{Method: get, Pattern: file, Access: AccessRules, handle: s.fileContent},
		{Method: http.MethodPut, Pattern: file, Access: AccessRules, handle: s.signedIn(s.replaceFile),
			upload: true},
		{Method: http.MethodPatch, Pattern: file, Access: AccessRules, handle: s.signedIn(s.updateFile)},
		{Method: http.MethodDelete, Pattern: file, Access: AccessRules, handle: s.signedIn(s.deleteFile)},
	}
}

// listFiles serves a page of the files.
//
//	@Summary	A page of the files, filtered and sorted as records are
//	@Tags		amer
//	@Param		limit	query	int		false	"Size of the page"
//	@Param		sort	query	string	false	"Fields to sort by"
//	@Param		cursor	query	string	false	"The page to read"
//	@Produce	json
//	@Success	200	{object}	store.Page
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/files [get]
func (s *server) listFiles(w http.ResponseWriter, r *http.Request) {
	params, err := queryParams(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	page, err := s.files.ListFiles(r.Context(), params)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.addressFiles(page.Items...)
	s.writeJSON(w, r, http.StatusOK, page)
}

// createFile keeps a content sent and records its file.
//
//	@Summary	Send a file, its content being the body
//	@Tags		amer
//	@Param		name	query	string	true	"Name of the file, 1 to 255 characters"
//	@Param		private	query	bool	false	"Never opened by a visitor"
//	@Param		content	body	string	true	"The content itself"
//	@Accept		octet-stream
//	@Produce	json
//	@Success	201	{object}	store.Item
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@Failure	507	{object}	Problem
//	@x-access	"rules"
//	@Router		/files [post]
func (s *server) createFile(w http.ResponseWriter, r *http.Request, by rules.Who) {
	if !s.files.MaySendFiles(by) {
		s.fail(w, r, store.ErrForbidden)
		return
	}
	file, err := newFile(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	data, err := s.keep(r, file.Name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	file.Source = data
	created, err := s.files.CreateFile(r.Context(), by, file)
	if err != nil {
		s.drop(r, data.Content)
		s.fail(w, r, err)
		return
	}
	s.writeFile(w, r, http.StatusCreated, created)
}

// createLink records the address of a page or of a video as a file.
//
//	@Summary	Send a link, the address of a page or a video elsewhere
//	@Tags		amer
//	@Param		body	body	NewLink	true	"The url, the name, and private"
//	@Accept		json
//	@Produce	json
//	@Success	201	{object}	store.Item
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"rules"
//	@Router		/files/links [post]
func (s *server) createLink(w http.ResponseWriter, r *http.Request, by rules.Who) {
	if !s.files.MaySendFiles(by) {
		s.fail(w, r, store.ErrForbidden)
		return
	}
	file, err := newLink(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	created, err := s.files.CreateFile(r.Context(), by, file)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeFile(w, r, http.StatusCreated, created)
}

// replaceFile gives a file another content, its id being kept.
//
//	@Summary	Replace the content of a file by the body
//	@Tags		amer
//	@Param		id			path	string	true	"File id"
//	@Param		_version	query	int		true	"The version the change was made from"
//	@Param		content		body	string	true	"The content itself"
//	@Accept		octet-stream
//	@Produce	json
//	@Success	200	{object}	store.Item
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@Failure	507	{object}	Problem
//	@x-access	"rules"
//	@Router		/files/{id} [put]
func (s *server) replaceFile(w http.ResponseWriter, r *http.Request, by rules.Who) {
	if !s.files.MaySendFiles(by) {
		s.fail(w, r, store.ErrForbidden)
		return
	}
	version, err := queryVersion(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	id := r.PathValue("id")
	found, err := s.files.FindFile(r.Context(), id, by)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if found.Link {
		s.fail(w, r, store.RefusedKind())
		return
	}
	name, _ := found.Record[schema.FileName].(string)
	data, err := s.keep(r, name)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	updated, err := s.files.UpdateFile(r.Context(), by, id, version, store.FileEdit{Source: data})
	if err != nil {
		s.drop(r, data.Content)
		s.fail(w, r, err)
		return
	}
	s.writeFile(w, r, http.StatusOK, updated)
}

// updateFile renames a file, changes whether it is private, or the address of a link.
//
//	@Summary	Change the name of a file, whether it is private, the url of a link, or the types of a CSV
//	@Tags		amer
//	@Param		id		path	string		true	"File id"
//	@Param		body	body	FileChange	true	"The version, then the name, private, url or columns"
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	store.Item
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	422	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@Failure	507	{object}	Problem
//	@x-access	"rules"
//	@Router		/files/{id} [patch]
func (s *server) updateFile(w http.ResponseWriter, r *http.Request, by rules.Who) {
	version, edit, err := fileEdit(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if edit.Columns != nil {
		if err := s.checkColumns(r, by, edit.Columns); err != nil {
			s.fail(w, r, err)
			return
		}
	}
	updated, err := s.files.UpdateFile(r.Context(), by, r.PathValue("id"), version, edit)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeFile(w, r, http.StatusOK, updated)
}

// deleteFile removes a file no record holds.
//
//	@Summary	Delete a file no record holds
//	@Tags		amer
//	@Param		id			path	string	true	"File id"
//	@Param		_version	query	int		true	"The version the delete was decided from"
//	@Success	204
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"rules"
//	@Router		/files/{id} [delete]
func (s *server) deleteFile(w http.ResponseWriter, r *http.Request, by rules.Who) {
	version, err := queryVersion(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if err := s.files.DeleteFile(r.Context(), by, r.PathValue("id"), version); err != nil {
		s.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// keep writes the body on the disk; one announced over the limit, or over the room left, is not read.
func (s *server) keep(r *http.Request, name string) (store.FileData, error) {
	limit, size := s.maxFileBytes(), r.ContentLength
	if size > limit {
		return store.FileData{}, &http.MaxBytesError{Limit: limit}
	}
	if size < 0 {
		size = limit
	}
	release, err := s.room(size)
	if err != nil {
		return store.FileData{}, err
	}
	defer release()
	return s.contents.Keep(r.Body, name)
}

// drop removes a content the store refused to name.
func (s *server) drop(r *http.Request, content string) {
	if err := s.contents.Remove(content); err != nil {
		s.logFailure(r, slog.LevelError, "remove a content refused", err, "content", content)
	}
}
