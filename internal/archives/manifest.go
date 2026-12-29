package archives

import "time"

const (
	manifestFormat = 1
	manifestEntry  = "manifest.json"
	databaseEntry  = "amer.db"
	contentsFolder = "files"
	// manifestLimit bounds what is read of a manifest.
	manifestLimit = 16 << 20
)

// manifest is the first entry of an archive.
type manifest struct {
	Format         int       `json:"format"`
	MadeAt         time.Time `json:"made_at"`
	Reason         Reason    `json:"reason"`
	Version        string    `json:"version"`
	SchemaVersion  int       `json:"schema_version"`
	DatabaseBytes  int64     `json:"database_bytes"`
	DatabaseDigest string    `json:"database_digest"`
	// Missing are the contents the database names that had disappeared.
	Missing []string `json:"missing,omitempty"`
}
