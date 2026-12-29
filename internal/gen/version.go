package gen

import "github.com/amauryval/amer/internal/schema"

// VersionOpenAPI is OpenAPI of a version of an API under the prefix, ref naming it as v1, shop or
// shop/v1 does, contract being the tables as it gives them.
func VersionOpenAPI(contract *schema.Schema, ref, prefix string, schemaVersion int,
	served map[string]Address,
) ([]byte, error) {
	return openAPI(prefix+servedAt(ref), contract, schemaVersion, served)
}

// VersionTypeScript is TypeScript of a version of an API, contract being the tables as it gives them.
func VersionTypeScript(contract *schema.Schema, ref string, added Added) []byte {
	return typeScript(contract, added, ref)
}

// servedAt is the path the records of a version are served under, without the prefix.
func servedAt(ref string) string {
	api, version, _ := schema.ParseRef(ref)
	path := apiBase
	if api != "" {
		path = "/" + api + apiBase
	}
	if version != "" {
		path += "/" + version
	}
	return path
}
