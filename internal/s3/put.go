package s3

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// Put writes the content as the object of that name, by parts when it is longer than one.
func (b *Bucket) Put(ctx context.Context, name string, content io.Reader) error {
	target, err := b.objectCall("put", http.MethodPut, name)
	if err != nil {
		return err
	}
	parts := &partReader{source: content, buffer: make([]byte, b.partSize+1)}
	first, last, err := parts.next()
	if err != nil {
		return err
	}
	if last {
		target.body = first
		return b.exchange(ctx, target, func(http.Header, []byte) error { return nil })
	}
	return b.putParts(ctx, target.key, first, parts)
}

// partReader cuts a content into parts held in one buffer, one byte longer than a part.
type partReader struct {
	source io.Reader
	buffer []byte
	held   int
}

// next returns the following part, valid until the next call, and whether it is the last.
// Only io.EOF ends the content: io.ErrUnexpectedEOF is a failure of the source.
func (p *partReader) next() (part []byte, last bool, err error) {
	size := len(p.buffer) - 1
	if p.held > size {
		p.buffer[0], p.held = p.buffer[size], 1
	}
	for p.held < len(p.buffer) {
		n, err := p.source.Read(p.buffer[p.held:])
		p.held += n
		if err == io.EOF {
			if p.held <= size {
				return p.buffer[:p.held], true, nil
			}
			break
		}
		if err != nil {
			return nil, false, fmt.Errorf("s3: put: read the content: %w", err)
		}
	}
	return p.buffer[:size], false, nil
}
