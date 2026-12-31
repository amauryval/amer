package api

import (
	"net/http"
	"time"

	"github.com/amauryval/amer/internal/store"
	"github.com/amauryval/amer/internal/version"
)

// VersionInfo is the build identity.
type VersionInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"build_date"`
}

// StatusInfo is the state of the instance.
type StatusInfo struct {
	Version StatusVersion `json:"version"`
	Storage StorageInfo   `json:"storage"`
	Schema  SchemaInfo    `json:"schema"`
	Files   FilesInfo     `json:"files"`
	Real    RealtimeInfo  `json:"realtime"`
}

// StatusVersion is the build identity and the version of SQLite.
type StatusVersion struct {
	VersionInfo
	SQLite string `json:"sqlite"`
}

// StorageInfo is the size and the activity of the database.
type StorageInfo struct {
	DatabaseBytes      int64   `json:"database_bytes"`
	WALBytes           int64   `json:"wal_bytes"`
	Writes             uint64  `json:"writes"`
	Groups             uint64  `json:"groups"`
	MeanGroupSize      float64 `json:"mean_group_size"`
	CommitMedianMS     float64 `json:"commit_median_ms"`
	CommitP99MS        float64 `json:"commit_p99_ms"`
	WriterWaitMedianMS float64 `json:"writer_wait_median_ms"`
	WriterWaitP99MS    float64 `json:"writer_wait_p99_ms"`
}

// SchemaInfo is the version of the schema and the epoch of the database.
type SchemaInfo struct {
	Version int    `json:"version"`
	Epoch   string `json:"epoch"`
}

// FilesInfo is what the instance takes of the files.
type FilesInfo struct {
	MaxBytes int64 `json:"max_bytes"`
}

// RealtimeInfo is the real time connections open.
type RealtimeInfo struct {
	Connections int `json:"connections"`
}

func currentVersion() VersionInfo {
	return VersionInfo{Version: version.Version, Commit: version.Commit, BuildDate: version.BuildDate}
}

// version serves the build identity.
//
//	@Summary	The version, the commit and its date
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	VersionInfo
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@x-access	"public"
//	@Router		/version [get]
func (s *server) version(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, r, http.StatusOK, currentVersion())
}

// status serves the state of the storage and of the schema, and the largest file taken.
//
//	@Summary	The state of the storage and the schema
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	StatusInfo
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/status [get]
func (s *server) status(w http.ResponseWriter, r *http.Request) {
	status, err := s.state.Status(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, s.statusInfo(status))
}

func (s *server) statusInfo(status store.Status) StatusInfo {
	return StatusInfo{
		Version: StatusVersion{VersionInfo: currentVersion(), SQLite: status.SQLiteVersion},
		Storage: StorageInfo{
			DatabaseBytes:      status.DatabaseBytes,
			WALBytes:           status.WALBytes,
			Writes:             status.Writes,
			Groups:             status.Groups,
			MeanGroupSize:      status.MeanGroupSize,
			CommitMedianMS:     milliseconds(status.CommitMedian),
			CommitP99MS:        milliseconds(status.CommitP99),
			WriterWaitMedianMS: milliseconds(status.WriterWaitMedian),
			WriterWaitP99MS:    milliseconds(status.WriterWaitP99),
		},
		Schema: SchemaInfo{Version: status.SchemaVersion, Epoch: status.Epoch},
		Files:  FilesInfo{MaxBytes: s.maxFileBytes()},
		Real:   RealtimeInfo{Connections: s.hub.Connections()},
	}
}

func milliseconds(d time.Duration) float64 {
	return float64(d) / float64(time.Millisecond)
}
