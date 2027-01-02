package amer

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/amauryval/amer/internal/api"
)

// Page is what the head of a page of the front says, as text; an empty field leaves the index's own,
// and an Image starting with / is of this instance.
type Page = api.Page

// Page gives the head of the pages of the front at a path, as net/http writes it, "/notes/{id}", "/{$}"
// being the root alone. ErrNotFound answers 404 with the front. A fault is returned by Run.
func (a *App) Page(path string, head func(*http.Request) (Page, error)) {
	a.page(path, head, false)
}

// PrivatePage renders a page using the front's index and prevents storage in caches
// and indexing by crawlers. The callback decides whether the requested page exists.
func (a *App) PrivatePage(path string, head func(*http.Request) (Page, error)) {
	a.page(path, head, true)
}

func (a *App) page(path string, head func(*http.Request) (Page, error), private bool) {
	a.register("page "+path, func() error {
		if head == nil {
			return fmt.Errorf("page %q: nil", path)
		}
		parsed, err := api.ParseAddress(a.addresses, a.options.BasePath, http.MethodGet+" "+path)
		if err != nil {
			return fmt.Errorf("page %q: %w", path, err)
		}
		a.pages[parsed.Path] = head
		if private {
			if a.privatePages == nil {
				a.privatePages = make(map[string]bool)
			}
			a.privatePages[parsed.Path] = true
		}
		return nil
	})
}

func (a *App) checkFront() error {
	switch {
	case a.options.Front == nil && len(a.pages) > 0:
		return errors.New("a page is added without a front")
	case a.options.Front == nil || api.HasIndex(a.options.Front):
		return nil
	case a.options.Auth.Demo:
		a.options.Logger.Warn("The front is not built: running without it")
		return nil
	default:
		return errors.New("the front holds no index.html: build it first")
	}
}

// servedFront is the front served and the heads of its pages, none while it is not built.
func (a *App) servedFront() (fs.FS, map[string]api.PageFunc) {
	if a.options.Front == nil || !api.HasIndex(a.options.Front) {
		return nil, nil
	}
	return a.options.Front, a.pages
}
