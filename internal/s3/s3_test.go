package s3

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupSettings() Settings {
	return Settings{Endpoint: "https://s3.example.com", Bucket: "bk", AccessKey: testAccess, SecretKey: testSecret}
}

func Test_New(t *testing.T) {
	cases := []struct {
		name string
		edit func(s *Settings)
	}{
		{name: "another scheme", edit: func(s *Settings) { s.Endpoint = "ftp://s3.example.com" }},
		{name: "no host", edit: func(s *Settings) { s.Endpoint = "https://" }},
		{name: "a path", edit: func(s *Settings) { s.Endpoint = "https://s3.example.com/bucket" }},
		{name: "userinfo", edit: func(s *Settings) { s.Endpoint = "https://user:pass@s3.example.com" }},
		{name: "a query", edit: func(s *Settings) { s.Endpoint = "https://s3.example.com?x=1" }},
		{name: "a fragment", edit: func(s *Settings) { s.Endpoint = "https://s3.example.com#x" }},
		{name: "an empty bucket", edit: func(s *Settings) { s.Bucket = "" }},
		{name: "a bucket with a slash", edit: func(s *Settings) { s.Bucket = "a/b" }},
		{name: "an empty access key", edit: func(s *Settings) { s.AccessKey = "" }},
		{name: "an empty secret key", edit: func(s *Settings) { s.SecretKey = "" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			settings := setupSettings()
			c.edit(&settings)
			_, err := New(settings)
			require.Error(t, err)
			assert.NotContains(t, err.Error(), settings.Endpoint)
		})
	}
}

func Test_New_Defaults(t *testing.T) {
	cases := []struct {
		name       string
		region     string
		prefix     string
		wantRegion string
		wantPrefix string
	}{
		{name: "default region and no prefix", wantRegion: "us-east-1"},
		{name: "region kept", region: "eu-west-1", wantRegion: "eu-west-1"},
		{name: "prefix as a folder", prefix: "/p/", wantRegion: "us-east-1", wantPrefix: "p/"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			settings := setupSettings()
			settings.Region = c.region
			settings.Prefix = c.prefix
			b, err := New(settings)
			require.NoError(t, err)
			assert.Equal(t, c.wantRegion, b.settings.Region)
			assert.Equal(t, c.wantPrefix, b.settings.Prefix)
		})
	}
}
