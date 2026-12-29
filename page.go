package amer

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/amauryval/amer/internal/api"
)

// Page is what the head of a page of the front says, as text; an empty field leaves the index's own,
// and an Image starting with / is of this instance.
type Page = api.Page

// Page gives the head of the pages of the front at a path, as net/http writes it, "/notes/{id}", "/{$}"
// being the root alone. ErrNotFound answers 404 with the front. A fault is returned by Run.
func (a *App) Page(path string, head func(*http.Request) (Page, error)) {
	a.register("page "+path, func() error {
		if head == nil {
			return fmt.Errorf("page %q: nil", path)
		}
		parsed, err := api.ParseAddress(a.addresses, a.options.BasePath, http.MethodGet+" "+path)
		if err != nil {
			return fmt.Errorf("page %q: %w", path, err)
		}
		a.pages[parsed.Path] = head
		return nil
	})
}

func (a *App) checkFront() error {
	switch {
	case a.options.Front == nil && len(a.pages) > 0:
		return errors.New("a page is added without a front")
	case a.options.Front != nil && !api.HasIndex(a.options.Front):
		return errors.New("the front holds no index.html")
	}
	return nil
}
