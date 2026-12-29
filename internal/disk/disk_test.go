package disk

import (
	"errors"
	"math"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupReading(free uint64, known bool, err error) Reading {
	return func(string) (uint64, bool, error) { return free, known, err }
}

func Test_NewRoom(t *testing.T) {
	cases := []struct {
		name    string
		reading Reading
		size    int64
		wantErr error
	}{
		{name: "the disk answers when no reading is given", size: 0},
		{name: "the given reading is the one asked", reading: setupReading(0, true, nil), size: 1, wantErr: ErrFull},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewRoom(t.TempDir(), c.reading).Take(c.size)

			if c.wantErr != nil {
				require.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func Test_Room_Take(t *testing.T) {
	cases := []struct {
		name    string
		free    uint64
		unknown bool
		size    int64
		wantErr error
	}{
		{name: "the exact room", free: Reserve + 100, size: 100},
		{name: "one byte more than the room", free: Reserve + 100, size: 101, wantErr: ErrFull},
		{name: "a negative size counts as nothing", free: Reserve, size: -5},
		{name: "a size past the disk", free: Reserve + 100, size: math.MaxInt64, wantErr: ErrFull},
		{name: "a disk that cannot say refuses nothing", free: 0, unknown: true, size: math.MaxInt64},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			room := NewRoom(t.TempDir(), setupReading(c.free, !c.unknown, nil))

			release, err := room.Take(c.size)

			if c.wantErr != nil {
				require.ErrorIs(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.NotNil(t, release)
		})
	}
}

func Test_Room_Take_held(t *testing.T) {
	room := NewRoom(t.TempDir(), setupReading(Reserve+100, true, nil))
	release, err := room.Take(60)
	require.NoError(t, err)

	_, err = room.Take(60)

	require.ErrorIs(t, err, ErrFull)
	assert.EqualError(t, err, "disk_full: 1073741924 bytes free, 1073741944 needed")
	release()
	_, err = room.Take(60)
	require.NoError(t, err)
}

func Test_Room_Take_release(t *testing.T) {
	room := NewRoom(t.TempDir(), setupReading(Reserve+200, true, nil))
	first, err := room.Take(60)
	require.NoError(t, err)
	_, err = room.Take(60)
	require.NoError(t, err)

	first()
	first()

	_, err = room.Take(141)
	assert.ErrorIs(t, err, ErrFull)
	_, err = room.Take(140)
	assert.NoError(t, err)
}

func Test_Room_Take_failingReading(t *testing.T) {
	boom := errors.New("the disk is gone")
	calls := 0
	room := NewRoom(t.TempDir(), func(string) (uint64, bool, error) {
		calls++
		if calls == 1 {
			return 0, false, boom
		}
		return Reserve + 100, true, nil
	})

	_, err := room.Take(60)

	require.ErrorIs(t, err, boom)
	assert.False(t, errors.Is(err, ErrFull))
	assert.True(t, strings.HasPrefix(err.Error(), "read the free space: "), err.Error())
	_, err = room.Take(100)
	assert.NoError(t, err)
}

func Test_Room_Take_overflow(t *testing.T) {
	room := NewRoom(t.TempDir(), setupReading(math.MaxUint64, true, nil))
	granted := 0

	for range 3 {
		_, err := room.Take(math.MaxInt64)
		if err != nil {
			require.ErrorIs(t, err, ErrFull)
			continue
		}
		granted++
	}

	assert.Equal(t, 1, granted)
}

func Test_Room_Take_concurrent(t *testing.T) {
	room := NewRoom(t.TempDir(), setupReading(Reserve+200, true, nil))
	var granted atomic.Int64
	var wg sync.WaitGroup

	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := room.Take(10); err == nil {
				granted.Add(1)
			}
		}()
	}
	wg.Wait()

	assert.Equal(t, int64(20), granted.Load())
}

func Test_Free(t *testing.T) {
	cases := []struct {
		name    string
		missing bool
		wantErr bool
	}{
		{name: "an existing directory"},
		{name: "a missing directory", missing: true, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if c.missing {
				dir = filepath.Join(dir, "missing")
			}

			free, known, err := Free(dir)

			if c.wantErr {
				assert.Error(t, err)
				assert.False(t, known)
				return
			}
			require.NoError(t, err)
			assert.True(t, known)
			assert.Positive(t, free)
		})
	}
}
