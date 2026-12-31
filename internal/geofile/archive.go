package geofile

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/amauryval/amer/internal/datafile"
)

const (
	maxEntries = 10_000
	maxLayers  = 100
	// opened is the name of the files taken out, whatever the archive calls them.
	opened    = "layer"
	shpSuffix = ".shp"
	dbfSuffix = ".dbf"
	cpgSuffix = ".cpg"
)

// kept are the files of a Shapefile, nothing else being taken out of an archive.
var kept = []string{shpSuffix, ".shx", dbfSuffix, ".prj", cpgSuffix}

// archives opens the zipped Shapefiles, by the files of one layer at a time, in directories of its own.
type archives struct {
	work     string
	room     datafile.Room
	maxBytes func() int64
}

// shape is one Shapefile of an archive: its name and its files by their suffix.
type shape struct {
	name  string
	files map[string]*zip.File
}

// holdsShapefile reports whether an archive can be read and holds a .shp.
func (a *archives) holdsShapefile(file string) bool {
	archive, err := zip.OpenReader(file)
	if err != nil {
		return false
	}
	// Only read, so that closing loses nothing.
	defer func() { _ = archive.Close() }()
	return slices.ContainsFunc(archive.File, func(e *zip.File) bool { return suffixOf(e) == shpSuffix })
}

// suffixOf is that of an entry that may be taken out, "" for any other.
func suffixOf(entry *zip.File) string {
	name := strings.ReplaceAll(entry.Name, `\`, "/")
	suffix := strings.ToLower(path.Ext(name))
	switch {
	case !entry.Mode().IsRegular(), strings.HasPrefix(path.Base(name), "._"), !slices.Contains(kept, suffix):
		return ""
	}
	return suffix
}

// shapes lists the Shapefiles of an archive in its order, what they would take being bounded.
func (a *archives) shapes(archive *zip.Reader) ([]shape, error) {
	if len(archive.File) > maxEntries {
		return nil, errors.New("too many entries in the archive")
	}
	limit := a.maxBytes()
	var total uint64
	beside := map[string]map[string]*zip.File{}
	var mains []string
	for _, entry := range archive.File {
		suffix := suffixOf(entry)
		if suffix == "" {
			continue
		}
		if total += entry.UncompressedSize64; entry.UncompressedSize64 > uint64(limit) || total > uint64(limit) {
			return nil, tooLarge(limit)
		}
		name := strings.ReplaceAll(entry.Name, `\`, "/")
		key := strings.ToLower(name[:len(name)-len(suffix)])
		if beside[key] == nil {
			beside[key] = map[string]*zip.File{}
		}
		beside[key][suffix] = entry
		if suffix == shpSuffix {
			mains = append(mains, key)
		}
	}
	return named(mains, beside)
}

func named(mains []string, beside map[string]map[string]*zip.File) ([]shape, error) {
	if len(mains) == 0 || len(mains) > maxLayers {
		return nil, fmt.Errorf("%d Shapefiles in the archive", len(mains))
	}
	taken := names{}
	shapes := make([]shape, len(mains))
	for i, key := range mains {
		main := strings.ReplaceAll(beside[key][shpSuffix].Name, `\`, "/")
		shapes[i] = shape{name: taken.unique(stem(path.Base(main))), files: beside[key]}
	}
	return shapes, nil
}

// take writes the files of a Shapefile in a new directory, in the room of the disk, and gives the
// path of its .shp. The directory is removed by leave.
func (a *archives) take(ctx context.Context, one shape) (main string, leave func() error, err error) {
	var size uint64
	for _, entry := range one.files {
		size += entry.UncompressedSize64
	}
	release, err := a.room(int64(size))
	if err != nil {
		return "", nil, err
	}
	if err := os.MkdirAll(a.work, 0o700); err != nil {
		release()
		return "", nil, fmt.Errorf("create the directory of the imports: %w", err)
	}
	directory, err := os.MkdirTemp(a.work, "")
	if err != nil {
		release()
		return "", nil, fmt.Errorf("create a directory of import: %w", err)
	}
	leave = func() error {
		defer release()
		return os.RemoveAll(directory)
	}
	for suffix, entry := range one.files {
		if err := write(ctx, filepath.Join(directory, opened+suffix), entry); err != nil {
			return "", nil, errors.Join(err, leave())
		}
	}
	return filepath.Join(directory, opened+shpSuffix), leave, nil
}

// write takes one entry out; more bytes than it declares end it.
func write(ctx context.Context, to string, entry *zip.File) (err error) {
	in, err := entry.Open()
	if err != nil {
		return fmt.Errorf("open an entry of the archive: %w", err)
	}
	defer func() { err = errors.Join(err, in.Close()) }()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fs.FileMode(0o600)) //nolint:gosec // our names
	if err != nil {
		return fmt.Errorf("create a file taken out: %w", err)
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	declared := int64(entry.UncompressedSize64) //nolint:gosec // bounded by shapes
	written, err := io.Copy(out, &givenUp{ctx: ctx, in: io.LimitReader(in, declared+1)})
	if err == nil && written != declared {
		err = errors.New("an entry is not of the size declared")
	}
	return err
}

// givenUp ends a reading with its context.
type givenUp struct {
	ctx context.Context
	in  io.Reader
}

func (g *givenUp) Read(p []byte) (int, error) {
	if err := g.ctx.Err(); err != nil {
		return 0, err
	}
	return g.in.Read(p)
}
