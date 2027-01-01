package api

import (
	"context"
	"net/http"

	"github.com/amauryval/amer/internal/settings"
)

// Settings keeps the settings of the administration.
type Settings interface {
	Current() settings.Values
	Change(ctx context.Context, patch map[string]any) (settings.Values, error)
}

// SettingsChange is the settings to change, any of them.
type SettingsChange struct {
	TileRate          *int    `json:"tile_rate,omitempty"`
	ExportRate        *int    `json:"export_rate,omitempty"`
	ExportConcurrent  *int    `json:"export_concurrent,omitempty"`
	SocketConcurrent  *int    `json:"socket_concurrent,omitempty"`
	ArchiveKeepDays   *int    `json:"archive_keep_days,omitempty"`
	ArchiveKeepWeeks  *int    `json:"archive_keep_weeks,omitempty"`
	ArchiveKeepOthers *int    `json:"archive_keep_others,omitempty"`
	UnheldDays        *int    `json:"unheld_days,omitempty"`
	JobHistory        *int    `json:"job_history,omitempty"`
	MapView           *string `json:"map_view,omitempty"`

	MaxFileMB    *int    `json:"max_file_mb,omitempty"`
	ArchiveEvery *int    `json:"archive_every,omitempty"`
	ArchiveAt    *string `json:"archive_at,omitempty"`
	RateLimit    *int    `json:"rate_limit,omitempty"`
	MapStyle     *string `json:"map_style,omitempty"`
}

func (s *server) settingsRoutes() []Route {
	path := "/api/settings"
	return []Route{
		{Method: http.MethodGet, Pattern: path + "/info", Access: AccessAdmin, handle: s.settingsInfo},
		{Method: http.MethodPost, Pattern: path + "/retention", Access: AccessAdmin, handle: s.previewRetention},
		{Method: http.MethodGet, Pattern: path, Access: AccessAdmin, handle: s.readSettings},
		{Method: http.MethodPatch, Pattern: path, Access: AccessAdmin, handle: s.changeSettings},
	}
}

// readSettings serves the settings of the administration.
//
//	@Summary	The settings of the administration
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	settings.Values
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/settings [get]
func (s *server) readSettings(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, r, http.StatusOK, s.settings.Current())
}

// changeSettings changes the settings named, all or none.
//
//	@Summary	Change settings of the administration
//	@Tags		amer
//	@Param		body	body	SettingsChange	true	"The settings to change"
//	@Accept		json
//	@Produce	json
//	@Success	200	{object}	settings.Values
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/settings [patch]
func (s *server) changeSettings(w http.ResponseWriter, r *http.Request) {
	patch, err := writtenBody(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	values, err := s.settings.Change(r.Context(), patch)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeJSON(w, r, http.StatusOK, values)
}
