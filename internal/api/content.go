package api

import (
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/amauryval/amer/internal/rules"
	"github.com/amauryval/amer/internal/schema"
	"github.com/amauryval/amer/internal/store"
)

const (
	paramDigest   = "v"
	paramDownload = "download"

	keptByAll    = "public, max-age=31536000, immutable"
	keptAskAgain = "private, no-cache"

	contentPolicy = "default-src 'none'; img-src 'self'; media-src 'self'; object-src 'self'; " +
		"style-src 'unsafe-inline'"
	typePDF  = "application/pdf"
	typeText = "text/plain"
)

type contentQuery struct {
	digest   string
	download bool
}

// fileContent serves the content of a file to who may open it.
//
//	@Summary	The content of a file, by ranges
//	@Tags		amer
//	@Param		id			path	string	true	"File id"
//	@Param		v			query	string	false	"Its digest, for a public file to be kept a year"
//	@Param		download	query	bool	false	"Download it whatever its type"
//	@Param		as			query	string	false	"Answer as to visitor, user or admin"
//	@Produce	octet-stream
//	@Success	200	"the content"
//	@Success	206	"the ranges asked"
//	@Success	304	"the content already held"
//	@Failure	400	{object}	Problem
//	@Failure	401	{object}	Problem
//	@Failure	403	{object}	Problem
//	@Failure	404	{object}	Problem
//	@Failure	405	{object}	Problem
//	@Failure	412	"the content is another one"
//	@Failure	416	"no such range"
//	@Failure	500	{object}	Problem
//	@Failure	503	{object}	Problem
//	@x-access	"rules"
//	@Router		/files/{id} [get]
func (s *server) fileContent(w http.ResponseWriter, r *http.Request) {
	query, who, err := contentRequest(r)
	if err != nil {
		s.failKept(w, r, err, keptAskAgain)
		return
	}
	id := r.PathValue("id")
	found, err := s.files.FindFile(r.Context(), id, who)
	if err != nil {
		s.failKept(w, r, err, keptAskAgain)
		return
	}
	if found.Link {
		s.failKept(w, r, store.RefusedKind(), keptAskAgain)
		return
	}
	content, err := s.contents.Open(found.Content)
	if errors.Is(err, fs.ErrNotExist) {
		s.logFailure(r, slog.LevelError, "the content of a file is gone", err, "file", id, "content", found.Content)
		err = store.ErrNotFound
	}
	if err != nil {
		s.failKept(w, r, err, keptAskAgain)
		return
	}
	defer func() {
		if err := content.Close(); err != nil {
			s.logFailure(r, slog.LevelWarn, "close a content", err, "content", found.Content)
		}
	}()
	describeContent(w.Header(), found, query)
	http.ServeContent(refusalWriter{w}, r, "", time.Time{}, content)
}

func contentRequest(r *http.Request) (contentQuery, rules.Who, error) {
	var p problems
	var query contentQuery
	params, err := p.query(r, rules.ParamAs, paramDigest, paramDownload)
	if err != nil {
		return query, rules.Who{}, err
	}
	as := p.asParam(params)
	query.digest, _ = p.single(params, paramDigest)
	query.download = p.boolParam(params, paramDownload)
	if err := p.err(); err != nil {
		return query, rules.Who{}, err
	}
	who, err := readsAs(r, as)
	return query, who, err
}

func (p *problems) asParam(params url.Values) []string {
	as, present := p.single(params, rules.ParamAs)
	if present && !slices.Contains([]string{rules.AsAdmin, rules.AsUser, rules.AsVisitor}, as) {
		p.Add(rules.ParamAs, schema.CodeUnknown, nil)
	}
	return params[rules.ParamAs]
}

// describeContent sets the headers of a content: what it is, what it may do and how long it is kept.
func describeContent(header http.Header, found store.FoundFile, query contentQuery) {
	mediaType, _ := found.Record[schema.FileType].(string)
	digest, _ := found.Record[schema.FileDigest].(string)
	name, _ := found.Record[schema.FileName].(string)

	served := mediaType
	if mediaType == typeText {
		served += "; charset=utf-8"
	}
	header.Set("Content-Type", served)
	disposition := "attachment"
	if !query.download && shown(mediaType) {
		disposition = "inline"
	}
	header.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": name}))
	policy := contentPolicy
	if mediaType != typePDF {
		// The browsers' reader of PDF does not open under a sandbox.
		policy += "; sandbox"
	}
	header.Set("Content-Security-Policy", policy)
	header.Set("ETag", `"`+digest+`"`)
	kept := keptAskAgain
	// A session renewed by this answer is never handed to a shared cache.
	if query.digest == digest && found.Public && header.Get("Set-Cookie") == "" {
		kept = keptByAll
	}
	header.Set("Cache-Control", kept)
}

// shown reports whether a browser may show the type without running what it holds.
func shown(mediaType string) bool {
	kind, _, _ := strings.Cut(mediaType, "/")
	switch kind {
	case "image":
		return mediaType != "image/svg+xml"
	case "audio", "video":
		return true
	default:
		return mediaType == typePDF || mediaType == typeText
	}
}

// refusalWriter keeps a refused range or condition from being held by a cache.
type refusalWriter struct{ http.ResponseWriter }

func (w refusalWriter) WriteHeader(status int) {
	if status >= http.StatusBadRequest {
		w.Header().Set("Cache-Control", keptAskAgain)
	}
	w.ResponseWriter.WriteHeader(status)
}

// ReadFrom lets the content be sent by the kernel, as without this writer.
func (w refusalWriter) ReadFrom(content io.Reader) (int64, error) {
	return io.Copy(w.ResponseWriter, content)
}
