package archives

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
	"uuid"

	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/version"
)

const stepArchive = "archive"

// Make writes an archive and returns its name.
func (a *Archives) Make(ctx context.Context, reason Reason, source Source, tell Tell) (string, error) {
	release, err := a.take(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	return a.make(ctx, reason, source, tell)
}

// make writes an archive. The turn is held.
func (a *Archives) make(ctx context.Context, reason Reason, source Source, tell Tell) (name string, err error) {
	if err := a.removeTemporary(); err != nil {
		return "", err
	}
	database := a.path(temporaryPrefix + uuid.NewV7().String() + ".db")
	defer func() { err = errors.Join(err, removeIfThere(database)) }()
	// Held before the copy: what it names is kept until the archive is whole.
	released := source.Contents.Hold()
	defer released()
	if err := a.copyDatabase(ctx, source, database); err != nil {
		return "", err
	}
	plan, err := a.planArchive(ctx, reason, database, source.Contents)
	if err != nil {
		return "", err
	}
	written, err := a.room.Take(plan.size())
	if err != nil {
		return "", err
	}
	defer written()
	name, err = a.freeName(reason, plan.manifest.MadeAt)
	if err != nil {
		return "", err
	}
	err = a.writeFile(name, func(w io.Writer) error {
		return plan.write(ctx, w, source.Contents, tell)
	})
	return name, err
}

// copyDatabase copies the database into path, its room held meanwhile.
func (a *Archives) copyDatabase(ctx context.Context, source Source, path string) error {
	release, err := a.roomForCopy()
	if err != nil {
		return err
	}
	defer release()
	return source.Snapshot(ctx, path)
}

// roomForCopy holds the room for the copy of the database, no larger than it and its log.
func (a *Archives) roomForCopy() (release func(), err error) {
	var size int64
	database := filepath.Join(a.workDir, store.DatabaseFile)
	for _, path := range []string{database, database + "-wal"} {
		info, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("measure the database: %w", err)
		}
		size += info.Size()
	}
	return a.room.Take(size)
}

func (a *Archives) planArchive(ctx context.Context, reason Reason, database string, contents Contents) (
	archivePlan, error,
) {
	found, err := store.Inspect(ctx, database, nil)
	if err != nil {
		return archivePlan{}, fmt.Errorf("read the copy of the database: %w", err)
	}
	size, digest, err := measure(database)
	if err != nil {
		return archivePlan{}, err
	}
	plan := archivePlan{database: database, manifest: manifest{
		Format: manifestFormat, MadeAt: time.Now().UTC().Truncate(time.Second), Reason: reason,
		Version: version.Version, SchemaVersion: found.SchemaVersion,
		DatabaseBytes: size, DatabaseDigest: digest,
	}}
	for _, content := range found.Contents {
		missing, err := isMissing(contents, content.ID)
		if err != nil {
			return archivePlan{}, err
		}
		if missing {
			a.logger.Warn("A content had disappeared, the archive goes without it", "content", content.ID)
			plan.manifest.Missing = append(plan.manifest.Missing, content.ID)
			continue
		}
		plan.contents = append(plan.contents, content)
	}
	return plan, nil
}

func isMissing(contents Contents, id string) (bool, error) {
	content, err := contents.Open(id)
	if errors.Is(err, fs.ErrNotExist) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return false, content.Close()
}

func measure(path string) (size int64, digest string, err error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, "", fmt.Errorf("open the copy of the database: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	hash := sha256.New()
	if size, err = io.Copy(hash, file); err != nil {
		return 0, "", fmt.Errorf("read the copy of the database: %w", err)
	}
	return size, hex.EncodeToString(hash.Sum(nil)), nil
}

// freeName is the first name of this reason and second no file has. The turn is held.
func (a *Archives) freeName(reason Reason, madeAt time.Time) (string, error) {
	for rank := 0; ; rank++ {
		if rank == 1 {
			rank = 2
		}
		name := Name{MadeAt: madeAt, Reason: reason, Rank: rank}.String()
		_, err := os.Stat(a.path(name))
		if errors.Is(err, fs.ErrNotExist) {
			return name, nil
		}
		if err != nil {
			return "", fmt.Errorf("name the archive: %w", err)
		}
	}
}
