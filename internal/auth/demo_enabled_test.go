//go:build authdemo

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_New_demoBuilt(t *testing.T) {
	signIn, err := New(t.Context(), Settings{Demo: true}, true, "", noRoles, setupLogger())

	require.NoError(t, err)
	assert.Empty(t, signIn.ProviderOrigin())
	assert.Nil(t, signIn.Handlers().Callback)
}
