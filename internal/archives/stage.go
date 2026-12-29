package archives

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"uuid"

	"github.com/amauryval/amer/internal/disk"
	"github.com/amauryval/amer/internal/store"
)

const stepUnpack = "unpack"

// unpacking is one archive being unpacked into a directory, its entries by name.
type unpacking struct {
	entries map[string]*zip.File
	dir     string
	meter   *meter
}

// stage unpacks an archive aside, whole, each content being the one its record says.
func (a *Archives) stage(ctx context.Context, archive, dir string, series []store.Series, tell Tell) (err error) {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return &Refusal{Reason: Unreadable, cause: err}
	}
	defer func() { err = errors.Join(err, reader.Close()) }()
	written, err := readManifest(reader.File)
	if err != nil {
		return err
	}
	entries, err := indexEntries(reader.File)
	if err != nil {
		return err
	}
	release, err := a.room.Take(unpackedSize(entries))
	if err != nil {
		return err
	}
	defer release()
	u := unpacking{entries: entries, dir: dir,
		meter: &meter{ctx: ctx, step: stepUnpack, total: written.DatabaseBytes, tell: tell}}
	if err := os.MkdirAll(filepath.Join(dir, contentsFolder), 0o700); err != nil {
		return err
	}
	if err := u.extract(databaseEntry, store.DatabaseFile, written.DatabaseBytes, written.DatabaseDigest); err != nil {
		return err
	}
	found, err := store.Inspect(ctx, filepath.Join(dir, store.DatabaseFile), series)
	switch {
	case ctx.Err() != nil:
		return ctx.Err()
	case err != nil:
		return &Refusal{Reason: Damaged, cause: err}
	case found.Unknown:
		return refuse(Newer, "made by files of a component this binary does not have")
	}
	if err := u.extractContents(found.Contents, written.Missing); err != nil {
		return err
	}
	return errors.Join(disk.SyncDirectory(filepath.Join(dir, contentsFolder)), disk.SyncDirectory(dir))
}

func readManifest(files []*zip.File) (written manifest, err error) {
	if len(files) == 0 || files[0].Name != manifestEntry {
		return written, refuse(Unreadable, "no manifest at its head")
	}
	content, err := files[0].Open()
	if err != nil {
		return written, &Refusal{Reason: Unreadable, cause: err}
	}
	defer func() { err = errors.Join(err, content.Close()) }()
	if err := json.NewDecoder(io.LimitReader(content, manifestLimit)).Decode(&written); err != nil {
		return written, &Refusal{Reason: Unreadable, cause: err}
	}
	switch {
	case written.Format > manifestFormat:
		return written, refuse(Newer, "format %d", written.Format)
	case written.Format != manifestFormat:
		return written, refuse(Unreadable, "format %d", written.Format)
	}
	return written, nil
}

// unpackedSize is what the entries say they hold once unpacked, each then held to its own size.
func unpackedSize(entries map[string]*zip.File) int64 {
	var total uint64
	for _, entry := range entries {
		total += min(entry.UncompressedSize64, math.MaxInt64-total)
	}
	return int64(total)
}

// indexEntries refuses an entry that is not one of an archive, or given twice.
func indexEntries(files []*zip.File) (map[string]*zip.File, error) {
	entries := make(map[string]*zip.File, len(files))
	for _, file := range files {
		id := path.Base(file.Name)
		content := file.Name == path.Join(contentsFolder, id) && isID(id)
		if !content && file.Name != manifestEntry && file.Name != databaseEntry {
			return nil, refuse(Damaged, "unexpected entry %q", file.Name)
		}
		if _, twice := entries[file.Name]; twice {
			return nil, refuse(Damaged, "entry %q given twice", file.Name)
		}
		entries[file.Name] = file
	}
	return entries, nil
}

func isID(id string) bool {
	parsed, err := uuid.Parse(id)
	return err == nil && parsed.String() == id
}

// extractContents extracts what the records name, but what had disappeared when the archive was made.
func (u unpacking) extractContents(contents []store.Content, missing []string) error {
	gone := map[string]bool{}
	for _, id := range missing {
		gone[id] = true
	}
	for _, content := range contents {
		u.meter.total += content.Size
	}
	expected := map[string]bool{manifestEntry: true, databaseEntry: true}
	for _, content := range contents {
		if !isID(content.ID) {
			return refuse(Damaged, "%q is no content", content.ID)
		}
		entry := path.Join(contentsFolder, content.ID)
		if gone[content.ID] && u.entries[entry] == nil {
			continue
		}
		expected[entry] = true
		target := filepath.Join(contentsFolder, content.ID)
		if err := u.extract(entry, target, content.Size, content.Digest); err != nil {
			return err
		}
	}
	for name := range u.entries {
		if !expected[name] {
			return refuse(Damaged, "entry %q that no record names", name)
		}
	}
	return nil
}
