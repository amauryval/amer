package amer_test

import (
	"maps"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
)

const (
	s3AccessValue = "s3-access-value"
	s3SecretValue = "s3-secret-value"
	shortKey      = "0123456789abcdef"
)

var archiveEnvKeys = []string{
	"ARCHIVE_AT", "ARCHIVE_KEY", "ARCHIVE_S3_ENDPOINT", "ARCHIVE_S3_BUCKET", "ARCHIVE_S3_REGION",
	"ARCHIVE_S3_PREFIX", "ARCHIVE_S3_ACCESS_KEY", "ARCHIVE_S3_SECRET_KEY",
}

var storageEnv = map[string]string{
	"ARCHIVE_KEY":           archiveKey,
	"ARCHIVE_S3_ENDPOINT":   "http://127.0.0.1:9000",
	"ARCHIVE_S3_BUCKET":     "archives",
	"ARCHIVE_S3_ACCESS_KEY": s3AccessValue,
	"ARCHIVE_S3_SECRET_KEY": s3SecretValue,
}

func withEnv(changes map[string]string) map[string]string {
	env := maps.Clone(storageEnv)
	maps.Copy(env, changes)
	return env
}

func setupArchiveEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range archiveEnvKeys {
		t.Setenv(key, env[key])
	}
}

func assertNoSecret(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	for _, secret := range []string{archiveKey, s3AccessValue, s3SecretValue, shortKey} {
		assert.NotContains(t, err.Error(), secret)
	}
}

func Test_ArchivesFromEnv(t *testing.T) {
	cases := []struct {
		name       string
		env        map[string]string
		wantErr    bool
		wantAt     string
		wantRegion string
	}{
		{name: "defaults", wantAt: "03:00", wantRegion: "us-east-1"},
		{name: "a storage", env: storageEnv, wantAt: "03:00", wantRegion: "us-east-1"},
		{name: "the hour and the region of the variables", env: withEnv(map[string]string{
			"ARCHIVE_AT": "02:30", "ARCHIVE_S3_REGION": "eu-west-3"}), wantAt: "02:30", wantRegion: "eu-west-3"},
		{name: "a bad hour", env: withEnv(map[string]string{"ARCHIVE_AT": "25:00"}), wantErr: true},
		{name: "an endpoint without bucket", env: withEnv(map[string]string{"ARCHIVE_S3_BUCKET": ""}), wantErr: true},
		{name: "an endpoint without access key", env: withEnv(map[string]string{"ARCHIVE_S3_ACCESS_KEY": ""}), wantErr: true},
		{name: "an endpoint without secret key", env: withEnv(map[string]string{"ARCHIVE_S3_SECRET_KEY": ""}), wantErr: true},
		{name: "an endpoint without ARCHIVE_KEY", env: withEnv(map[string]string{"ARCHIVE_KEY": ""}), wantErr: true},
		{name: "a key under 32 characters", env: withEnv(map[string]string{"ARCHIVE_KEY": shortKey}), wantErr: true},
		{name: "a key under 32 characters without storage", env: map[string]string{"ARCHIVE_KEY": shortKey}, wantErr: true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setupArchiveEnv(t, c.env)

			settings, err := amer.ArchivesFromEnv()

			if c.wantErr {
				assertNoSecret(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantAt, settings.At)
			assert.Equal(t, c.wantRegion, settings.Region)
		})
	}
}

func Test_App_archivesRefused(t *testing.T) {
	cases := []struct {
		name     string
		archives amer.Archives
	}{
		{name: "a bad hour", archives: amer.Archives{At: "25:00"}},
		{name: "an endpoint without bucket", archives: amer.Archives{Endpoint: "http://127.0.0.1:9000",
			Key: archiveKey, AccessKey: s3AccessValue, SecretKey: s3SecretValue}},
		{name: "an endpoint without keys", archives: amer.Archives{Endpoint: "http://127.0.0.1:9000",
			Bucket: "archives", Key: archiveKey}},
		{name: "an endpoint without ARCHIVE_KEY", archives: amer.Archives{Endpoint: "http://127.0.0.1:9000",
			Bucket: "archives", AccessKey: s3AccessValue, SecretKey: s3SecretValue}},
		{name: "a key under 32 characters without storage", archives: amer.Archives{Key: shortKey}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			options := setupNewOptions(t)
			options.Archives = c.archives
			app, _ := setupApp(t, options)

			assertNoSecret(t, app.Run(t.Context()))
			assertNoSecret(t, app.Restore(t.Context(), "a"))
		})
	}
}
