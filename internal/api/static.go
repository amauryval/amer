package api

import (
	"io/fs"
	"path"
	"strings"
)

// What the admin and the front of a project are served with alike.
const (
	indexFile    = "index.html"
	assetsFolder = "assets/"
	keptChecked  = "no-cache"
)

func isFile(files fs.FS, name string) bool {
	info, err := fs.Stat(files, name)
	return err == nil && info.Mode().IsRegular()
}

// fileFor is the file answering a path: that of the name, else the index for one without extension,
// which the front's router reads.
func fileFor(files fs.FS, name string) (string, bool) {
	if isFile(files, name) {
		return name, true
	}
	if path.Ext(name) != "" {
		return "", false
	}
	return indexFile, isFile(files, indexFile)
}

// keptFor is how a browser keeps a file: what is under assets/ is named by its content.
func keptFor(name string) string {
	if strings.HasPrefix(name, assetsFolder) {
		return keptByAll
	}
	return keptChecked
}
