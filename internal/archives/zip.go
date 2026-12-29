package archives

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"

	"github.com/amauryval/amer/internal/store"
)

type archivePlan struct {
	manifest manifest
	database string
	contents []store.Content
}

// size is what the archive holds, before the database is compressed.
func (p archivePlan) size() int64 {
	total := p.manifest.DatabaseBytes
	for _, content := range p.contents {
		total += content.Size
	}
	return total
}

func (p archivePlan) write(ctx context.Context, w io.Writer, contents Contents, tell Tell) error {
	meter := &meter{ctx: ctx, step: stepArchive, total: p.size(), tell: tell}
	archive := zip.NewWriter(w)
	if err := p.writeManifest(archive); err != nil {
		return err
	}
	err := writeEntry(archive, p.header(databaseEntry, zip.Deflate), meter, func() (io.ReadCloser, error) {
		return os.Open(p.database)
	})
	if err != nil {
		return err
	}
	for _, content := range p.contents {
		header := p.header(path.Join(contentsFolder, content.ID), zip.Store)
		err := writeEntry(archive, header, meter, func() (io.ReadCloser, error) { return contents.Open(content.ID) })
		if err != nil {
			return err
		}
	}
	if err := archive.Close(); err != nil {
		return fmt.Errorf("end the archive: %w", err)
	}
	return nil
}

func (p archivePlan) header(name string, method uint16) *zip.FileHeader {
	return &zip.FileHeader{Name: name, Method: method, Modified: p.manifest.MadeAt}
}

func (p archivePlan) writeManifest(archive *zip.Writer) error {
	entry, err := archive.CreateHeader(p.header(manifestEntry, zip.Deflate))
	if err == nil {
		err = json.NewEncoder(entry).Encode(p.manifest)
	}
	if err != nil {
		return fmt.Errorf("write the manifest: %w", err)
	}
	return nil
}

func writeEntry(archive *zip.Writer, header *zip.FileHeader, meter *meter,
	open func() (io.ReadCloser, error),
) (err error) {
	source, err := open()
	if err != nil {
		return fmt.Errorf("open %s: %w", header.Name, err)
	}
	defer func() { err = errors.Join(err, source.Close()) }()
	entry, err := archive.CreateHeader(header)
	if err == nil {
		_, err = io.Copy(entry, meter.reader(source))
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", header.Name, err)
	}
	return nil
}
