package api

import (
	"context"
	"net/http"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

type sharedFileKey struct{}

func (s *server) sharedFile(w http.ResponseWriter, r *http.Request) {
	writer := noStoreWriter{w}
	writer.Header().Set("Referrer-Policy", "no-referrer")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writer.Header().Set("Allow", "GET, HEAD")
		s.fail(writer, r, errMethodNotAllowed)
		return
	}
	r = r.WithContext(context.WithValue(r.Context(), sharedFileKey{}, r.PathValue("id")))
	switch {
	case r.PathValue("z") != "":
		s.tileLimited(s.readFileTile)(writer, r)
	case r.PathValue("column") != "":
		s.tileLimited(s.readFileTileSet)(writer, r)
	default:
		s.fileContent(writer, r)
	}
}

func (s *server) findContentFile(r *http.Request, who rules.Who) (store.FoundFile, error) {
	id := r.PathValue("id")
	sharedID, shared := r.Context().Value(sharedFileKey{}).(string)
	if !shared {
		return s.files.FindFile(r.Context(), id, who)
	}
	if id == "" || id != sharedID {
		return store.FoundFile{}, store.ErrNotFound
	}
	found, err := s.files.FindFile(r.Context(), id, rules.Who{Administrator: true})
	if err != nil {
		return store.FoundFile{}, err
	}
	if private, ok := found.Record[schema.FilePrivate].(bool); !ok || private || found.Link {
		return store.FoundFile{}, store.ErrNotFound
	}
	return found, nil
}

type noStoreWriter struct{ http.ResponseWriter }

func (w noStoreWriter) WriteHeader(status int) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.ResponseWriter.WriteHeader(status)
}

func (w noStoreWriter) Write(content []byte) (int, error) {
	w.Header().Set("Cache-Control", "private, no-store")
	return w.ResponseWriter.Write(content)
}
