package api

import (
	"net/http"
	"time"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/store"
)

// RetentionPreview lists the copies removed by applying the policy to the current inventory.
type RetentionPreview struct {
	Disk         []string `json:"disk"`
	Storage      []string `json:"storage"`
	StorageError bool     `json:"storage_error"`
}

// SettingsInfo describes the server clock and disk reserve.
type SettingsInfo struct {
	TimeZone    string  `json:"time_zone"`
	DiskReserve uint64  `json:"disk_reserve"`
	DiskFree    *uint64 `json:"disk_free"`
}

// settingsInfo reports the server clock and disk reserve.
//
// @Summary Server clock and disk space
// @Tags amer
// @Produce json
// @Success 200 {object} SettingsInfo
// @Failure 401 {object} Problem
// @Failure 403 {object} Problem
// @Failure 405 {object} Problem
// @Failure 429 {object} Problem
// @Failure 503 {object} Problem
// @x-access "admin"
// @Router /settings/info [get]
func (s *server) settingsInfo(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	info := SettingsInfo{TimeZone: now.Location().String()}
	if info.TimeZone == "Local" {
		info.TimeZone, _ = now.Zone()
	}
	if s.diskInfo != nil {
		info.DiskReserve, info.DiskFree = s.diskInfo()
	}
	s.writeJSON(w, r, http.StatusOK, info)
}

// previewRetention applies proposed settings to the current archive inventory.
//
// @Summary Preview archive rotation
// @Tags amer
// @Param body body SettingsChange true "The proposed settings"
// @Accept json
// @Produce json
// @Success 200 {object} RetentionPreview
// @Failure 400 {object} Problem
// @Failure 401 {object} Problem
// @Failure 403 {object} Problem
// @Failure 405 {object} Problem
// @Failure 413 {object} Problem
// @Failure 429 {object} Problem
// @Failure 500 {object} Problem
// @Failure 503 {object} Problem
// @x-access "admin"
// @Router /settings/retention [post]
func (s *server) previewRetention(w http.ResponseWriter, r *http.Request) {
	patch, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if s.archives == nil || s.settings == nil {
		s.fail(w, r, store.ErrClosed)
		return
	}
	values, err := s.settings.Current().With(patch)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	listing, err := s.archives.List(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	policy := archives.Retention{Days: values.ArchiveKeepDays, Weeks: values.ArchiveKeepWeeks, Others: values.ArchiveKeepOthers}
	disk, storage := listing.Surplus(policy)
	preview := RetentionPreview{Disk: append([]string{}, disk...), Storage: append([]string{}, storage...), StorageError: listing.StorageError}
	s.writeJSON(w, r, http.StatusOK, preview)
}
