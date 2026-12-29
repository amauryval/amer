package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/amauryval/amer"
)

// listArchives writes one line for each archive, those of the disk even when the storage cannot be
// read.
func listArchives(ctx context.Context, app *amer.App, output io.Writer) error {
	archives, failure := app.ListArchives(ctx)
	for _, archive := range archives {
		if _, err := fmt.Fprintln(output, archiveLine(archive)); err != nil {
			return errors.Join(failure, err)
		}
	}
	return failure
}

// archiveLine is the name, date, size, places and label of an archive.
func archiveLine(archive amer.Archive) string {
	var where []string
	if archive.OnDisk {
		where = append(where, "disk")
	}
	if archive.OnStorage {
		where = append(where, "storage")
	}
	line := fmt.Sprintf("%s  %s  %d bytes  %s", archive.Name, archive.MadeAt.Local().Format(time.DateTime),
		archive.Bytes, strings.Join(where, "+"))
	if archive.Pinned {
		line += fmt.Sprintf("  pinned %q", archive.Label)
	}
	return line
}
