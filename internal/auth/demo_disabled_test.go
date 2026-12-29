//go:build !authdemo

package auth

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_New_demoRebuild(t *testing.T) {
	_, err := New(t.Context(), Settings{Demo: true}, true, "", noRoles, setupLogger())

	assert.EqualError(t, err, "sign-in: AUTH_DEMO simulates the sign-in and is left out of this binary: rebuild it with -tags authdemo")
}
