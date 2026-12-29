package gen

import "strings"

const apiBase = "/api"

// addresses rewrites what the client written by hand holds: the addresses of Amer under its prefix
// and, for a version of the API, those of the records, the batch and the real time.
func addresses(prefix, version string, deprecated bool) *strings.Replacer {
	api := prefix + apiBase
	served := api
	var pairs []string
	if version != "" {
		served += "/" + version
		pairs = []string{
			"'?as=visitor'", "'?version=" + version + "&as=visitor'",
			"(base, '')", "(base, '?version=" + version + "')",
		}
	}
	if deprecated {
		note := "/** @deprecated Version " + version + " of the API is deprecated. */\n"
		visitor, user := "export function createClient(", "export function createUserClient("
		pairs = append(pairs, visitor, note+visitor, user, note+user)
	}
	// The first pair matching at a place wins: the records and the batch before the rest.
	return strings.NewReplacer(append(pairs,
		"`/api/table/", "`"+served+"/table/",
		"'/api/batch'", "'"+served+"/batch'",
		"`/api/", "`"+api+"/",
		"'/api/", "'"+api+"/",
		"}/api/", "}"+api+"/",
		"}/ws", "}"+prefix+"/ws",
	)...)
}
