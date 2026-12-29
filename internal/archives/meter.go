package archives

import (
	"context"
	"io"
)

// meter tells the bytes read of a step and stops the reading once its context is done.
type meter struct {
	ctx         context.Context
	step        string
	done, total int64
	tell        Tell
}

func (m *meter) reader(source io.Reader) io.Reader {
	return &metered{source: source, meter: m}
}

func (m *meter) add(read int) {
	m.done += int64(read)
	if m.tell != nil {
		m.tell(m.step, m.done, m.total)
	}
}

type metered struct {
	source io.Reader
	meter  *meter
}

func (r *metered) Read(p []byte) (int, error) {
	if err := r.meter.ctx.Err(); err != nil {
		return 0, err
	}
	n, err := r.source.Read(p)
	r.meter.add(n)
	return n, err
}
