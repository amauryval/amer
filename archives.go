package amer

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/s3"
	"github.com/amauryval/amer/internal/sealed"
)

const (
	defaultArchiveAt = "03:00"
	defaultRegion    = "us-east-1"
)

// Archives is how the archives are made and copied: At is the hour of the archive of the night,
// "15:04" in the server's time, 03:00 when empty. A storage is used once Endpoint is set, Key then
// being 32 characters at least: it encrypts the copies, and reads an encrypted archive.
type Archives struct {
	At, Key                  string
	Endpoint, Bucket, Region string
	Prefix                   string
	AccessKey, SecretKey     string
}

// ArchivesFromEnv reads the archives' settings from the ARCHIVE_ variables, and checks them.
func ArchivesFromEnv() (Archives, error) {
	settings := Archives{
		At:        cmp.Or(os.Getenv("ARCHIVE_AT"), defaultArchiveAt),
		Key:       os.Getenv("ARCHIVE_KEY"),
		Endpoint:  os.Getenv("ARCHIVE_S3_ENDPOINT"),
		Bucket:    os.Getenv("ARCHIVE_S3_BUCKET"),
		Region:    cmp.Or(os.Getenv("ARCHIVE_S3_REGION"), defaultRegion),
		Prefix:    os.Getenv("ARCHIVE_S3_PREFIX"),
		AccessKey: os.Getenv("ARCHIVE_S3_ACCESS_KEY"),
		SecretKey: os.Getenv("ARCHIVE_S3_SECRET_KEY"),
	}
	return settings, settings.check()
}

func (a Archives) at() string { return cmp.Or(a.At, defaultArchiveAt) }

// check refuses settings half given.
func (a Archives) check() error {
	if _, err := jobs.NewSchedule(0, a.at()); err != nil {
		return fmt.Errorf("archives: %w", err)
	}
	if a.Key != "" && len(a.Key) < sealed.MinKey || a.Key == "" && a.Endpoint != "" {
		return fmt.Errorf("archives: the key needs %d characters at least", sealed.MinKey)
	}
	_, err := a.storageBucket()
	return err
}

// storageBucket is the storage set, nil without one.
func (a Archives) storageBucket() (archives.Bucket, error) {
	if a.Endpoint == "" {
		return nil, nil
	}
	bucket, err := s3.New(s3.Settings{Endpoint: a.Endpoint, Bucket: a.Bucket, Region: a.Region, Prefix: a.Prefix,
		AccessKey: a.AccessKey, SecretKey: a.SecretKey})
	if err != nil {
		return nil, fmt.Errorf("archives: %w", err)
	}
	return bucket, nil
}

// Archive is one archive, on the disk, on the storage or both.
type Archive = archives.Info

// ListArchives lists the archives, latest first, whether or not an instance runs. A storage that
// cannot be read is an error, the archives of the disk being listed all the same.
func (a *App) ListArchives(ctx context.Context) ([]Archive, error) {
	if err := a.options.Archives.check(); err != nil {
		return nil, err
	}
	keeper, err := a.newArchives()
	if err != nil {
		return nil, err
	}
	listing, err := keeper.List(ctx)
	if err == nil && listing.StorageError {
		err = errors.New("the storage of the archives cannot be read")
	}
	return listing.Archives, err
}

func (a *App) newArchives() (*archives.Archives, error) {
	bucket, err := a.options.Archives.storageBucket()
	if err != nil {
		return nil, err
	}
	return archives.New(archives.Config{
		WorkDir: a.options.WorkDir, Key: a.options.Archives.Key, Bucket: bucket, Logger: a.options.Logger,
	})
}
