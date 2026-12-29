package gen

import (
	"strings"

	"github.com/amauryval/amer/internal/schema"
)

const apiBase = "/api"

// VersionOpenAPI is OpenAPI of a version of the API, contract being the tables as it gives them.
func VersionOpenAPI(contract *schema.Schema, name string, schemaVersion int, served map[string]Address) (
	[]byte, error,
) {
	return openAPI(apiBase+"/"+name, contract, schemaVersion, served)
}

// VersionTypeScript is TypeScript of a version of the API, contract being the tables as it gives them.
func VersionTypeScript(contract *schema.Schema, name string, added Added) []byte {
	client := versionAddresses(name).Replace(string(TypeScript(contract, added)))
	if contract.Deprecated {
		client = deprecatedClients(name).Replace(client)
	}
	return []byte(client)
}

// deprecatedClients tells editors that what creates the clients of a version is deprecated.
func deprecatedClients(name string) *strings.Replacer {
	note := "/** @deprecated Version " + name + " of the API is deprecated. */\n"
	visitor, user := "export function createClient(", "export function createUserClient("
	return strings.NewReplacer(visitor, note+visitor, user, note+user)
}

// versionAddresses rewrites the addresses of the client which a version has: the records, the batch
// and the real time. The rest has none.
func versionAddresses(name string) *strings.Replacer {
	base := apiBase + "/" + name
	return strings.NewReplacer(
		"`/api/t/", "`"+base+"/t/",
		"'/api/batch'", "'"+base+"/batch'",
		"'?as=visitor'", "'?version="+name+"&as=visitor'",
		"(base, '')", "(base, '?version="+name+"')",
	)
}
