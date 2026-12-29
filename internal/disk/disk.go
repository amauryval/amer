// Package disk writes files whole and refuses what would leave too little room on the disk.
package disk

import (
	"errors"
	"fmt"
	"math"
	"math/bits"
	"path/filepath"
	"sync"
)

// Reserve is the room that stays free on the disk of the work directory.
const Reserve = 1 << 30

// ErrFull refuses what would leave less than Reserve free; its message begins every failure of it.
var ErrFull = errors.New("disk_full")

// Reading tells the bytes free on the disk holding a directory, known being false where the system
// cannot say.
type Reading func(dir string) (free uint64, known bool, err error)

// Room promises the free space of the disk holding a directory to the writes under way, so that
// together they leave Reserve free.
type Room struct {
	dir      string
	reading  Reading
	mu       sync.Mutex
	promised uint64
}

// NewRoom creates the room of the disk holding dir, a nil reading being Free.
func NewRoom(dir string, reading Reading) *Room {
	if reading == nil {
		reading = Free
	}
	return &Room{dir: filepath.Clean(dir), reading: reading}
}

// Take promises size bytes until release is called, ErrFull refusing what would leave less than
// Reserve free. A disk that cannot be asked about refuses nothing.
func (r *Room) Take(size int64) (release func(), err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	free, known, err := r.reading(r.dir)
	if err != nil {
		return nil, fmt.Errorf("read the free space: %w", err)
	}
	if !known {
		return func() {}, nil
	}
	taken := uint64(max(size, 0))
	// What a write under way has already written counts twice, which is on the safe side.
	needed, carry := bits.Add64(taken+Reserve, r.promised, 0)
	if carry != 0 {
		needed = math.MaxUint64
	}
	if carry != 0 || free < needed {
		return nil, fmt.Errorf("%w: %d bytes free, %d needed", ErrFull, free, needed)
	}
	r.promised += taken
	var once sync.Once
	return func() { once.Do(func() { r.giveBack(taken) }) }, nil
}

func (r *Room) giveBack(size uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.promised -= size
}
