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

// holdFailure runs a handler that is not of the API but holds back its failure, whose status it
// returns, 0 when it answered: a failure is told as every other one of the API.
func holdFailure(handler http.Handler, w http.ResponseWriter, r *http.Request) int {
	answer := &failureWriter{ResponseWriter: w}
	handler.ServeHTTP(answer, r)
	return answer.failure
}

type failureWriter struct {
	http.ResponseWriter
	failure int
}

// Unwrap lets the handler hijack the connection.
func (w *failureWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

func (w *failureWriter) WriteHeader(status int) {
	if status >= http.StatusBadRequest {
		w.failure = status
		return
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *failureWriter) Write(content []byte) (int, error) {
	if w.failure != 0 {
		return len(content), nil
	}
	return w.ResponseWriter.Write(content)
}
