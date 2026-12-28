package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

func (s *server) writeJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	s.writeKept(w, r, status, body, "no-store")
}

// writeKept answers in JSON, saying how the browser may keep it.
func (s *server) writeKept(w http.ResponseWriter, r *http.Request, status int, body any, kept string) {
	content, err := json.Marshal(body)
	if err != nil {
		s.logFailure(r, slog.LevelError, "encode the answer", err)
		status, content = http.StatusInternalServerError, []byte(`{"code":"`+codeInternal+`"}`)
	}
	header := w.Header()
	header.Del("Content-Length")
	header.Del("Content-Encoding")
	header.Set("Content-Type", "application/json")
	header.Set("Cache-Control", kept)
	w.WriteHeader(status)
	if _, err := w.Write(content); err != nil {
		s.logFailure(r, slog.LevelDebug, "write the answer", err)
	}
}
