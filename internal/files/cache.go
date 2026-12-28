package files

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// cacheDirectory is that of the reduced images, which may be deleted at any time.
const cacheDirectory = "cache"

type inMemory struct{ *bytes.Reader }

func (inMemory) Close() error { return nil }

func (d *Dir) cachePath(id string, width int) string {
	return filepath.Join(d.cache, id+"-"+strconv.Itoa(width))
}

// cached opens a reduced image already made, its type read in it; what is neither is made again.
func (d *Dir) cached(id string, width int) (Image, bool) {
	file, err := os.Open(d.cachePath(id, width))
	if err != nil {
		return Image{}, false
	}
	head := make([]byte, sniffed)
	n, err := file.ReadAt(head, 0)
	mediaType := http.DetectContentType(head[:n])
	if (err == nil || errors.Is(err, io.EOF)) && (mediaType == typeJPEG || mediaType == typePNG) {
		return Image{Content: file, Type: mediaType}, true
	}
	// A file that cannot be used is written again, whatever its closing says.
	_ = file.Close()
	return Image{}, false
}

// keepReduced writes a reduced image whole, then names it.
func (d *Dir) keepReduced(id string, width int, encoded []byte) (err error) {
	if err := os.MkdirAll(d.cache, 0o700); err != nil {
		return fmt.Errorf("create the cache: %w", err)
	}
	file, err := os.CreateTemp(d.cache, temporaryPrefix+"*")
	if err != nil {
		return fmt.Errorf("create a reduced image: %w", err)
	}
	_, err = file.Write(encoded)
	if err = errors.Join(err, file.Close()); err == nil {
		err = os.Rename(file.Name(), d.cachePath(id, width))
	}
	if err != nil {
		return errors.Join(fmt.Errorf("write a reduced image: %w", err), os.Remove(file.Name()))
	}
	return nil
}

// cleanCache removes the reduced images of the contents no longer there, and what was left of an
// image being written before the instant.
func (d *Dir) cleanCache(before time.Time) error {
	entries, err := os.ReadDir(d.cache)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list the cache: %w", err)
	}
	var failures []error
	for _, entry := range entries {
		if err := d.removeStale(entry, before); err != nil && !errors.Is(err, fs.ErrNotExist) {
			failures = append(failures, fmt.Errorf("clean the cache: %w", err))
		}
	}
	return errors.Join(failures...)
}

func (d *Dir) removeStale(entry fs.DirEntry, before time.Time) error {
	name := entry.Name()
	if strings.HasPrefix(name, temporaryPrefix) {
		info, err := entry.Info()
		if err != nil || !info.ModTime().Before(before) {
			return err
		}
	} else if cut := strings.LastIndexByte(name, '-'); cut > 0 {
		if _, err := d.root.Stat(name[:cut]); !errors.Is(err, fs.ErrNotExist) {
			return err
		}
	}
	return os.Remove(filepath.Join(d.cache, name))
}
