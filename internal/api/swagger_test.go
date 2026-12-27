package api

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type swaggerDocument struct {
	Paths map[string]map[string]struct {
		Access string `json:"x-access"`
	} `json:"paths"`
}

func setupSwagger(t *testing.T) swaggerDocument {
	t.Helper()
	content, err := os.ReadFile("../../docs/swagger.json")
	require.NoError(t, err)
	var document swaggerDocument
	require.NoError(t, json.Unmarshal(content, &document))

	return document
}

func Test_Routes(t *testing.T) {
	document := setupSwagger(t)
	var documented, served []string
	for path, operations := range document.Paths {
		for method, operation := range operations {
			documented = append(documented, fmt.Sprintf("%s /api%s", strings.ToUpper(method), path))
			assert.Contains(t, []string{"public", "admin"}, operation.Access, "%s %s names no x-access", method, path)
		}
	}
	for _, route := range Routes() {
		served = append(served, route.Method+" "+route.Pattern)
	}

	assert.ElementsMatch(t, served, documented)
}
