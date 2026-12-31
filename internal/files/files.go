// Package files keeps the contents of the files on the disk, under identifiers of its own.
package files

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"
	"uuid"

	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/turns"
)

const temporaryPrefix = "tmp-"

// Directory is that of the contents in the work directory, CacheDirectory that of the
// reduced images, which may be deleted at any time.
const (
	Directory      = "files"
	CacheDirectory = "cache"
)

var (
	// ErrContent is a content sent that cannot be kept: cut short, unreadable or empty.
	ErrContent = errors.New("the content cannot be kept")
	// ErrEmpty is a content holding nothing.
	ErrEmpty = fmt.Errorf("%w: it is empty", ErrContent)
)

// Dir is the directory of the contents, with the cache of the reduced images.
type Dir struct {
	path  string
	root  *os.Root
	cache string
	slots *turns.Turns
	// transcoding is held, by content, while one is written in UTF-8.
	transcoding *turns.Turns
	// removal is held while contents are removed, and alone while none may be.
	removal sync.RWMutex
}

// Open creates the directory of the contents of a work directory and opens it.
func Open(workDir string) (*Dir, error) {
	path := filepath.Join(workDir, Directory)
	if err := os.MkdirAll(path, 0o700); err != nil {
		return nil, fmt.Errorf("create the directory of the files: %w", err)
	}
	if err := syncDirectory(os.Open(filepath.Clean(workDir))); err != nil {
		return nil, fmt.Errorf("sync the work directory: %w", err)
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, fmt.Errorf("open the directory of the files: %w", err)
	}
	absolute, err := filepath.Abs(workDir)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("locate the directory of the files: %w", err), root.Close())
	}
	return &Dir{
		path:  filepath.Join(absolute, Directory),
		root:  root,
		cache: filepath.Join(absolute, CacheDirectory),
		slots: turns.New(reductionsAtOnce, reductionsEach),

		transcoding: turns.New(transcodingsAtOnce, 1),
	}, nil
}

// Close releases the directory.
func (d *Dir) Close() error {
	return d.root.Close()
}

// Keep writes a content whole and on the disk, and tells what it found in it, the extension of the
// name telling apart what the content leaves open. On a failure nothing is left.
func (d *Dir) Keep(content io.Reader, name string) (data store.FileData, err error) {
	id := uuid.NewV7().String()
	written := temporaryPrefix + id
	file, err := d.root.OpenFile(written, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return store.FileData{}, fmt.Errorf("create a content: %w", err)
	}
	kept := false
	defer func() {
		if !kept {
			data, err = store.FileData{}, errors.Join(err, d.root.Remove(written))
		}
	}()
	data, err = fill(file, content, name)
	if err = errors.Join(err, file.Close()); err != nil {
		return data, err
	}
	if err = d.root.Rename(written, id); err != nil {
		return data, fmt.Errorf("name a content: %w", err)
	}
	written = id
	if err = syncDirectory(d.root.Open(".")); err != nil {
		return data, fmt.Errorf("sync the directory of the files: %w", err)
	}
	kept = true
	data.Content = id
	return data, nil
}

// Open opens the content of an identifier, fs.ErrNotExist when there is none.
func (d *Dir) Open(id string) (io.ReadSeekCloser, error) {
	if err := checkID(id); err != nil {
		return nil, err
	}
	file, err := d.root.Open(id)
	if err != nil {
		return nil, fmt.Errorf("open a content: %w", err)
	}
	return file, nil
}

// Root is the absolute path of the directory of the contents.
func (d *Dir) Root() string {
	return d.path
}

// Cache is the absolute path of the directory of what is made of the contents.
func (d *Dir) Cache() string {
	return d.cache
}

// Path is where the content of an identifier is, for who reads it by its name, fs.ErrNotExist when
// there is none.
func (d *Dir) Path(id string) (string, error) {
	if err := checkID(id); err != nil {
		return "", err
	}
	if _, err := d.root.Stat(id); err != nil {
		return "", fmt.Errorf("find a content: %w", err)
	}
	return filepath.Join(d.path, id), nil
}

// Hold waits for the removals under way and keeps any content until release is called.
func (d *Dir) Hold() (release func()) {
	d.removal.Lock()
	return d.removal.Unlock
}

// Remove removes the content of an identifier; one held is left to Clean.
func (d *Dir) Remove(id string) error {
	if err := checkID(id); err != nil {
		return err
	}
	if !d.removal.TryRLock() {
		return nil
	}
	defer d.removal.RUnlock()
	if err := d.root.Remove(id); err != nil {
		return fmt.Errorf("remove a content: %w", err)
	}
	return nil
}

// Clean removes what was last written before the instant and is not among the named contents, which
// are asked once the directory is read, so that nothing newly named is lost. Then it removes from the
// cache what belongs to a content no longer there. It skips its turn while the contents are held.
func (d *Dir) Clean(before time.Time, named func() ([]string, error)) error {
	if !d.removal.TryRLock() {
		return nil
	}
	defer d.removal.RUnlock()
	entries, err := fs.ReadDir(d.root.FS(), ".")
	if err != nil {
		return fmt.Errorf("list the contents: %w", err)
	}
	ids, err := named()
	if err != nil {
		return fmt.Errorf("list the contents named: %w", err)
	}
	kept := make(map[string]bool, len(ids))
	for _, id := range ids {
		kept[id] = true
	}
	var failures []error
	for _, entry := range entries {
		if !entry.IsDir() && !kept[entry.Name()] {
			failures = append(failures, d.removeOld(entry, before))
		}
	}
	return errors.Join(errors.Join(failures...), d.cleanCache(before))
}

func (d *Dir) removeOld(entry fs.DirEntry, before time.Time) error {
	info, err := entry.Info()
	if err == nil && info.ModTime().Before(before) {
		err = d.root.Remove(entry.Name())
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove a content no file names: %w", err)
	}
	return nil
}

func checkID(id string) error {
	if parsed, err := uuid.Parse(id); err != nil || parsed.String() != id {
		return fmt.Errorf("%q is no content: %w", id, fs.ErrNotExist)
	}
	return nil
}

func syncDirectory(dir *os.File, err error) error {
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

// source marks the failures of the reading, apart from those of the disk.
type source struct{ reader io.Reader }

func (s source) Read(p []byte) (int, error) {
	n, err := s.reader.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		err = fmt.Errorf("%w: %w", ErrContent, err)
	}
	return n, err
}

func fill(file *os.File, content io.Reader, name string) (store.FileData, error) {
	hash := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, hash), source{content})
	if err != nil {
		return store.FileData{}, fmt.Errorf("write a content: %w", err)
	}
	if size == 0 {
		return store.FileData{}, ErrEmpty
	}
	data := store.FileData{Size: size, Digest: hex.EncodeToString(hash.Sum(nil))}
	if err := inspect(file, name, &data); err != nil {
		return store.FileData{}, err
	}
	if err := file.Sync(); err != nil {
		return store.FileData{}, fmt.Errorf("sync a content: %w", err)
	}
	return data, nil
}
