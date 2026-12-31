package api

import (
	"net"
	"net/http"
	"slices"
	"time"
)

const (
	// downloadStall is how long a piece may wait for who receives it, after which the answer is given up.
	downloadStall = time.Minute
	downloadPiece = 32 << 10
)

// download is an answer written as it is made, which lasts as long as it is received, until a time.
type download struct {
	w        http.ResponseWriter
	control  *http.ResponseController
	until    time.Time
	describe func(http.Header)
	begun    bool
}

func newDownload(w http.ResponseWriter, until time.Time, describe func(http.Header)) *download {
	return &download{w: w, control: http.NewResponseController(w), until: until, describe: describe}
}

func (d *download) begin() {
	if !d.begun {
		d.describe(d.w.Header())
		d.begun = true
	}
}

// Write sends the content, piece by piece, each having its own deadline.
func (d *download) Write(content []byte) (int, error) {
	d.begin()
	sent := 0
	for piece := range slices.Chunk(content, downloadPiece) {
		deadline := time.Now().Add(downloadStall)
		if d.until.Before(deadline) {
			deadline = d.until
		}
		// A writer without deadlines is left to the server's.
		_ = d.control.SetWriteDeadline(deadline)
		n, err := d.w.Write(piece)
		sent += n
		if err == nil {
			err = d.control.Flush()
		}
		if err != nil {
			return sent, err
		}
	}
	return sent, nil
}

// interrupt gives up a piece waiting for who receives it.
func (d *download) interrupt() {
	_ = d.control.SetWriteDeadline(time.Now())
}

// resume lets an answer interrupted be written again.
func (d *download) resume() {
	_ = d.control.SetWriteDeadline(time.Now().Add(downloadStall))
}

// end closes a whole answer, its deadline not being left to the next request of the connection.
func (d *download) end() {
	d.begin()
	_ = d.control.SetWriteDeadline(time.Time{})
}

// cut breaks the connection, so that what was sent does not pass for whole. Before HTTP/1.1 an end of
// connection is the end of the answer: it is reset.
func cut(w http.ResponseWriter, r *http.Request) {
	if !r.ProtoAtLeast(1, 1) {
		if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
			if tcp, ok := conn.(*net.TCPConn); ok {
				_ = tcp.SetLinger(0)
			}
			_ = conn.Close()
			return
		}
	}
	panic(http.ErrAbortHandler)
}
