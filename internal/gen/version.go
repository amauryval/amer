package gen

import "github.com/amauryval/amer/internal/schema"

// VersionOpenAPI is OpenAPI of a version of the API under the prefix, contract being the tables as it
// gives them.
func VersionOpenAPI(contract *schema.Schema, name, prefix string, schemaVersion int,
	served map[string]Address,
) ([]byte, error) {
	return openAPI(prefix+apiBase+"/"+name, contract, schemaVersion, served)
}

// VersionTypeScript is TypeScript of a version of the API, contract being the tables as it gives them.
func VersionTypeScript(contract *schema.Schema, name string, added Added) []byte {
	return typeScript(contract, added, name)
}
