package api

import (
	"context"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/amauryval/amer/internal/archives"
	"github.com/amauryval/amer/internal/jobs"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	paramLabel = "label"
	labelLimit = 100
)

// Archives keeps the archives of the instance, and asks for their restore.
type Archives interface {
	List(ctx context.Context) (archives.Listing, error)
	Exists(ctx context.Context, name string) error
	Content(ctx context.Context, name string) (archives.Download, error)
	Pin(ctx context.Context, name, label string) error
	Unpin(ctx context.Context, name string) error
	Remove(ctx context.Context, name string) error
	AskRestore(name string) error
}

// ArchivesInfo is the archives, latest first.
type ArchivesInfo struct {
	Retention    *ArchiveRetention `json:"retention,omitempty"`
	Archives     []ArchiveInfo     `json:"archives"`
	Storage      bool              `json:"storage"`
	StorageError bool              `json:"storage_error"`
	NextAt       *string           `json:"next_at"`
}

// ArchiveRetention is the policy used at the next rotation.
type ArchiveRetention struct {
	Days   int `json:"days"`
	Weeks  int `json:"weeks"`
	Others int `json:"others"`
}

// ArchiveInfo is one archive.
type ArchiveInfo struct {
	Name      string `json:"name"`
	MadeAt    string `json:"made_at"`
	Reason    string `json:"reason"`
	Bytes     int64  `json:"bytes"`
	Pinned    bool   `json:"pinned"`
	Label     string `json:"label"`
	OnDisk    bool   `json:"on_disk"`
	OnStorage bool   `json:"on_storage"`
}

func (s *server) archiveRoutes() []Route {
	get, post, remove := http.MethodGet, http.MethodPost, http.MethodDelete
	all, one, pin := "/api/archives", "/api/archives/{name}", "/api/archives/{name}/pin"
	return []Route{
		{Method: get, Pattern: all, Access: AccessAdmin, handle: s.listArchives},
		{Method: post, Pattern: all, Access: AccessAdmin, handle: s.askArchive},
		{Method: remove, Pattern: one, Access: AccessAdmin, handle: s.removeArchive},
		{Method: get, Pattern: one + "/content", Access: AccessAdmin, handle: s.archiveContent},
		{Method: http.MethodPut, Pattern: pin, Access: AccessAdmin, handle: s.pinArchive},
		{Method: remove, Pattern: pin, Access: AccessAdmin, handle: s.unpinArchive},
		{Method: post, Pattern: one + "/restore", Access: AccessAdmin, handle: s.restoreArchive},
	}
}

// listArchives serves the archives.
//
//	@Summary	The archives, latest first
//	@Tags		amer
//	@Produce	json
//	@Success	200	{object}	ArchivesInfo
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/archives [get]
func (s *server) listArchives(w http.ResponseWriter, r *http.Request) {
	listing, err := s.archives.List(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	next, err := s.nextArchive(r.Context())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	info := ArchivesInfo{Archives: make([]ArchiveInfo, 0, len(listing.Archives)),
		Storage: listing.Storage, StorageError: listing.StorageError, NextAt: instant(next)}
	if s.settings != nil {
		values := s.settings.Current()
		info.Retention = &ArchiveRetention{Days: values.ArchiveKeepDays, Weeks: values.ArchiveKeepWeeks, Others: values.ArchiveKeepOthers}
	}
	for _, a := range listing.Archives {
		info.Archives = append(info.Archives, ArchiveInfo{
			Name: a.Name, MadeAt: a.MadeAt.UTC().Format(store.InstantLayout), Reason: a.Reason, Bytes: a.Bytes,
			Pinned: a.Pinned, Label: a.Label, OnDisk: a.OnDisk, OnStorage: a.OnStorage,
		})
	}
	s.writeJSON(w, r, http.StatusOK, info)
}

// nextArchive is when the archive of the night is due.
func (s *server) nextArchive(ctx context.Context) (time.Time, error) {
	states, err := s.jobs.List(ctx)
	if err != nil {
		return time.Time{}, err
	}
	at := slices.IndexFunc(states, func(state jobs.State) bool { return state.Name == jobs.ArchiveJob })
	if at < 0 {
		return time.Time{}, nil
	}
	return states[at].Next, nil
}

// askArchive asks for an archive, without waiting for it.
//
//	@Summary	Ask for an archive
//	@Tags		amer
//	@Produce	json
//	@Success	204
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/archives [post]
func (s *server) askArchive(w http.ResponseWriter, r *http.Request) {
	s.answerJob(w, r, s.jobs.Start(jobs.ArchiveJob, store.StartedByAdministrator))
}

// archiveContent downloads an archive in clear.
//
//	@Summary	Download an archive
//	@Tags		amer
//	@Param		name	path	string	true	"Archive name"
//	@Produce	octet-stream
//	@Success	200	"the archive"
//	@Success	206	"the ranges asked, of one on the disk"
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	416	"no such range"
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/archives/{name}/content [get]
func (s *server) archiveContent(w http.ResponseWriter, r *http.Request) {
	download, err := s.archives.Content(r.Context(), r.PathValue("name"))
	if err != nil {
		s.fail(w, r, err)
		return
	}
	defer func() {
		if err := download.Close(); err != nil {
			s.logFailure(r, slog.LevelWarn, "close an archive", err)
		}
	}()
	header := w.Header()
	header.Set("Content-Type", "application/zip")
	header.Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": download.Name}))
	header.Set("Cache-Control", "no-store")
	if download.File != nil {
		http.ServeContent(w, r, "", time.Time{}, download.File)
		return
	}
	if r.Method == http.MethodHead {
		return
	}
	if _, err := io.Copy(w, download.Stream); err != nil {
		s.logFailure(r, slog.LevelError, "send an archive from the storage", err)
		// The answer has begun: cutting it is the only way to say it is not whole.
		panic(http.ErrAbortHandler)
	}
}

// pinArchive pins an archive with its label, or changes the label.
//
//	@Summary	Pin an archive
//	@Tags		amer
//	@Param		name	path	string	true	"Archive name"
//	@Param		label	body	object	true	"{label}, 100 characters at most"
//	@Accept		json
//	@Produce	json
//	@Success	204
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	413	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/archives/{name}/pin [put]
func (s *server) pinArchive(w http.ResponseWriter, r *http.Request) {
	label, err := pinLabel(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerJob(w, r, s.archives.Pin(r.Context(), r.PathValue("name"), label))
}

func pinLabel(r *http.Request) (string, error) {
	values, err := writtenBody(r)
	if err != nil {
		return "", err
	}
	var p problems
	for key := range values {
		if key != paramLabel {
			p.Unknown(key)
		}
	}
	if _, present := values[paramLabel]; !present {
		p.Add(paramLabel, schema.CodeRequired, nil)
	}
	label := bodyValue[string](&p, values, paramLabel, wantedString)
	if label != nil && utf8.RuneCountInString(*label) > labelLimit {
		p.Add(paramLabel, schema.CodeMax, map[string]any{keyMax: labelLimit})
	}
	if err := p.err(); err != nil {
		return "", err
	}
	return *label, nil
}

// unpinArchive lets the retention remove an archive again.
//
//	@Summary	Unpin an archive
//	@Tags		amer
//	@Param		name	path	string	true	"Archive name"
//	@Produce	json
//	@Success	204
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/archives/{name}/pin [delete]
func (s *server) unpinArchive(w http.ResponseWriter, r *http.Request) {
	s.answerJob(w, r, s.archives.Unpin(r.Context(), r.PathValue("name")))
}

// removeArchive removes an archive from the disk and the storage.
//
//	@Summary	Remove an archive
//	@Tags		amer
//	@Param		name	path	string	true	"Archive name"
//	@Produce	json
//	@Success	204
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/archives/{name} [delete]
func (s *server) removeArchive(w http.ResponseWriter, r *http.Request) {
	s.answerJob(w, r, s.archives.Remove(r.Context(), r.PathValue("name")))
}

// restoreArchive asks for the restore of an archive, without waiting for it.
//
//	@Summary	Restore an archive
//	@Tags		amer
//	@Param		name	path	string	true	"Archive name"
//	@Produce	json
//	@Success	204
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	409	{object}	Problem
//	@Failure	429	{object}	Problem
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"admin"
//	@Router		/archives/{name}/restore [post]
func (s *server) restoreArchive(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if err := s.archives.Exists(r.Context(), name); err != nil {
		s.fail(w, r, err)
		return
	}
	s.answerJob(w, r, s.archives.AskRestore(name))
}
