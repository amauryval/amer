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
	access := map[string]string{}
	for path, operations := range document.Paths {
		for method, operation := range operations {
			key := fmt.Sprintf("%s /api%s", strings.ToUpper(method), path)
			documented = append(documented, key)
			access[key] = operation.Access
			assert.Contains(t, []string{"public", "admin", "rules"}, operation.Access, "%s names no x-access", key)
		}
	}
	for _, route := range Routes() {
		if route.Records || !strings.HasPrefix(route.Pattern, "/api/") {
			continue
		}
		key := route.Method + " " + route.Pattern
		served = append(served, key)
		assert.Equal(t, access[key], string(route.Access), "%s x-access differs from the route", key)
	}

	assert.ElementsMatch(t, served, documented)
}
