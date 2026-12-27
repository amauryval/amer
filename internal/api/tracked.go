package api

import (
	"bufio"
	"net"
	"net/http"
)

// trackedWriter records whether a function began its answer.
type trackedWriter struct {
	http.ResponseWriter
	began bool
}

func (w *trackedWriter) WriteHeader(status int) {
	if status >= http.StatusOK || status == http.StatusSwitchingProtocols {
		w.began = true
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *trackedWriter) Write(content []byte) (int, error) {
	w.began = true
	return w.ResponseWriter.Write(content)
}

func (w *trackedWriter) Flush() {
	_ = w.FlushError()
}

func (w *trackedWriter) FlushError() error {
	w.began = true
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *trackedWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buffer, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.began = true
	}
	return conn, buffer, err
}

func (w *trackedWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}
