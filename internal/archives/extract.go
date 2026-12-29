package archives

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// damagedSource marks the failures of the reading of an entry, apart from those of the disk.
type damagedSource struct{ io.Reader }

func (s damagedSource) Read(p []byte) (int, error) {
	n, err := s.Reader.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		err = &Refusal{Reason: Damaged, cause: err}
	}
	return n, err
}

// extract writes an entry on the disk, refused unless it has the size and the digest said.
func (u unpacking) extract(name, target string, size int64, digest string) (err error) {
	entry := u.entries[name]
	if entry == nil {
		return refuse(Damaged, "entry %q is missing", name)
	}
	if size < 0 || entry.UncompressedSize64 != uint64(size) {
		return refuse(Damaged, "entry %q has not its size", name)
	}
	return u.copyEntry(entry, filepath.Join(u.dir, target), size, digest)
}

func (u unpacking) copyEntry(entry *zip.File, target string, size int64, digest string) (err error) {
	content, err := entry.Open()
	if err != nil {
		return &Refusal{Reason: Damaged, cause: err}
	}
	defer func() { err = errors.Join(err, content.Close()) }()
	file, err := os.OpenFile(filepath.Clean(target), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	hash := sha256.New()
	source := u.meter.reader(damagedSource{io.LimitReader(content, size+1)})
	written, err := io.Copy(io.MultiWriter(file, hash), source)
	if err != nil {
		return err
	}
	if written != size || hex.EncodeToString(hash.Sum(nil)) != digest {
		return refuse(Damaged, "entry %q is not the content said", entry.Name)
	}
	return file.Sync()
}
