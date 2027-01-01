package amer

import "net/http"

// ServeSharedFile serves an upload authorized by a project function for this request.
// The function must verify the share and its access to id before every call. Private
// files remain closed. GET and HEAD support the regular content parameters and ranges.
// A route with a column path parameter serves TileJSON and with z, x and y serves a tile.
// The TileJSON address is built from the project route. ErrClosed is returned while
// the instance is unavailable.
func (a *App) ServeSharedFile(w http.ResponseWriter, r *http.Request, id string) error {
	w.Header().Set("Cache-Control", "private, no-store")
	handler := a.sharedFiles.Load()
	if handler == nil {
		return ErrClosed
	}
	request := r.Clone(r.Context())
	request.SetPathValue("id", id)
	(*handler).ServeHTTP(w, request)
	return nil
}
