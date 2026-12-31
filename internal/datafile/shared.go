package datafile

import "context"

// ReadingWait is the time a reading has once begun.
const ReadingWait = readingWait

// Place takes one of the places of the readings of a whole file, for who reads one by itself. The
// context returned ends when the reader closes; release gives the place back.
func (r *Reader) Place(ctx context.Context) (context.Context, func(), error) {
	if !r.begin() {
		return nil, nil, ErrUnavailable
	}
	ctx, cancel := context.WithCancel(ctx)
	unhook := context.AfterFunc(r.base, cancel)
	leave := func() {
		unhook()
		cancel()
		r.running.Done()
	}
	select {
	case r.streams <- struct{}{}:
		return ctx, func() { <-r.streams; leave() }, nil
	case <-ctx.Done():
		err := r.givenUp(ctx.Err())
		leave()
		return nil, nil, err
	}
}

// Whole runs a question of the spatial extension over a whole file, which the question names, and
// visits its rows as Stream does, within the same places and time.
func (r *Reader) Whole(ctx context.Context, query string, width int, visit func(rank int64, row []any) error) error {
	return r.stream(ctx, r.spatial, query, width, visit)
}
