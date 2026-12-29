package gen

import (
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

const apiBase = "/api"

// addresses rewrites what the client written by hand holds: the addresses of Amer under its prefix
// and, for a version or a named API, those of the records, the batch and the real time.
func addresses(prefix, ref string, deprecated bool) *strings.Replacer {
	api, version, _ := schema.ParseRef(ref)
	common, served, socket := prefix+apiBase, prefix+servedAt(ref), prefix
	if api != "" {
		socket += "/" + api
	}
	var pairs []string
	if version != "" {
		pairs = []string{
			"'?as=visitor'", "'?version=" + version + "&as=visitor'",
			"(base, '')", "(base, '?version=" + version + "')",
		}
	}
	if deprecated {
		name := version + " of the API"
		if api != "" {
			name += " " + api
		}
		note := "/** @deprecated Version " + name + " is deprecated. */\n"
		visitor, user := "export function createClient(", "export function createUserClient("
		pairs = append(pairs, visitor, note+visitor, user, note+user)
	}
	// The first pair matching at a place wins: the records and the batch before the rest.
	return strings.NewReplacer(append(pairs,
		"`/api/table/", "`"+served+"/table/",
		"'/api/batch'", "'"+served+"/batch'",
		"`/api/", "`"+common+"/",
		"'/api/", "'"+common+"/",
		"}/api/", "}"+common+"/",
		"}/ws", "}"+socket+"/ws",
	)...)
}
