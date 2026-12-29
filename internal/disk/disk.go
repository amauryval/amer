// Package disk refuses what would leave too little room on the disk.
package disk

import (
	"errors"
	"fmt"
	"path/filepath"
)

// Reserve is the room that stays free on the disk of the work directory.
const Reserve = 1 << 30

// ErrFull refuses what would leave less than Reserve free; its message begins every failure of it.
var ErrFull = errors.New("disk_full")

// Reading tells the bytes free on the disk holding a directory, known being false where the system
// cannot say.
type Reading func(dir string) (free uint64, known bool, err error)

// Check refuses size bytes to be written under dir when they would leave less than Reserve free. A
// nil reading is Free; a disk that cannot be asked about refuses nothing.
func Check(reading Reading, dir string, size int64) error {
	if reading == nil {
		reading = Free
	}
	free, known, err := reading(filepath.Clean(dir))
	if err != nil {
		return fmt.Errorf("read the free space: %w", err)
	}
	needed := uint64(max(size, 0)) + Reserve
	if known && free < needed {
		return fmt.Errorf("%w: %d bytes free, %d needed", ErrFull, free, needed)
	}
	return nil
}
