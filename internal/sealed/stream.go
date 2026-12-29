package sealed

import (
	"encoding/binary"
	"io"
)

const (
	pieceSize = 64 << 10
	nonceSize = 12
)

// stream reads its source piece by piece and gives each one transformed, under a nonce holding
// its place and whether it is the last.
type stream struct {
	source    io.Reader
	transform func(dst, nonce, piece []byte) ([]byte, error)
	input     []byte
	held      int
	output    []byte
	pending   []byte
	counter   uint64
	err       error
}

func newStream(source io.Reader, size int, transform func(dst, nonce, piece []byte) ([]byte, error), head []byte) *stream {
	return &stream{source: source, transform: transform, input: make([]byte, size+1), pending: head}
}

// Read gives the transformed content, ending by io.EOF only after the last piece.
func (s *stream) Read(p []byte) (int, error) {
	for len(s.pending) == 0 {
		if s.err != nil {
			return 0, s.err
		}
		s.err = s.next()
	}
	n := copy(p, s.pending)
	s.pending = s.pending[n:]
	return n, nil
}

// next transforms one piece; one byte is read beyond it to tell whether it is the last.
func (s *stream) next() error {
	n, ended, err := fill(s.source, s.input[s.held:])
	if err != nil {
		return err
	}
	size := s.held + n
	last := ended && size < len(s.input)
	if !last {
		size = len(s.input) - 1
	}
	output, err := s.transform(s.output[:0], s.nonce(last), s.input[:size])
	if err != nil {
		return err
	}
	s.output, s.pending = output, output
	s.counter++
	if last {
		return io.EOF
	}
	s.input[0], s.held = s.input[size], 1
	return nil
}

func (s *stream) nonce(last bool) []byte {
	nonce := make([]byte, nonceSize)
	binary.BigEndian.PutUint64(nonce[nonceSize-9:], s.counter)
	if last {
		nonce[nonceSize-1] = 1
	}
	return nonce
}

// fill reads until the buffer is full or the source ends. Only io.EOF is an end: an
// io.ErrUnexpectedEOF of the source is a failure, unlike with io.ReadFull.
func fill(source io.Reader, buffer []byte) (n int, ended bool, err error) {
	for n < len(buffer) {
		read, err := source.Read(buffer[n:])
		n += read
		if err == io.EOF {
			return n, true, nil
		}
		if err != nil {
			return n, false, err
		}
	}
	return n, false, nil
}
