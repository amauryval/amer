package schema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Rules_Apply_roles(t *testing.T) {
	cases := []struct {
		name         string
		blocks       []string
		wantRoles    map[string]Right
		wantRealtime bool
	}{
		{
			name:      "an absent roles keeps what was said",
			blocks:    []string{`{"tables":{"items":{"roles":{"editor":"write"}}}}`, `{"tables":{"items":{"api":true}}}`},
			wantRoles: map[string]Right{"editor": RightWrite},
		},
		{
			name:      "a roles value replaces the whole map",
			blocks:    []string{`{"tables":{"items":{"roles":{"editor":"write"}}}}`, `{"tables":{"items":{"roles":{"viewer":"read"}}}}`},
			wantRoles: map[string]Right{"viewer": RightRead},
		},
		{
			name:      "a null roles withdraws the roles",
			blocks:    []string{`{"tables":{"items":{"roles":{"editor":"write"}}}}`, `{"tables":{"items":{"roles":null}}}`},
			wantRoles: nil,
		},
		{
			name:         "a realtime value replaces the earlier one",
			blocks:       []string{`{"tables":{"items":{"realtime":true}}}`, `{"tables":{"items":{"realtime":false}}}`},
			wantRealtime: false,
		},
		{
			name:         "an absent realtime keeps what was said",
			blocks:       []string{`{"tables":{"items":{"realtime":true}}}`, `{"tables":{"items":{"api":true}}}`},
			wantRealtime: true,
		},
		{
			name:         "a null realtime withdraws it",
			blocks:       []string{`{"tables":{"items":{"realtime":true}}}`, `{"tables":{"items":{"realtime":null}}}`},
			wantRealtime: false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := setupSchema(t, setupItemsColumns(), c.blocks...)

			assert.Equal(t, c.wantRoles, s.Tables["items"].Roles)
			assert.Equal(t, c.wantRealtime, s.Tables["items"].Realtime)
		})
	}
}

func Test_Rules_Drop_roles(t *testing.T) {
	rules := setupRules(t, `{"tables":{"items":{"roles":{"editor":"write"},"realtime":true}}}`)
	rules.Drop("items")
	rules.Apply(setupBlock(t, `{"tables":{"items":{"api":true}}}`))

	s, err := Resolve(rules, setupItemsColumns())
	require.NoError(t, err)
	assert.Empty(t, s.Tables["items"].Roles)
	assert.False(t, s.Tables["items"].Realtime)
}

func Test_DecodeBlock_roles(t *testing.T) {
	cases := []struct {
		name    string
		block   string
		wantErr string
	}{
		{name: "a read right", block: `{"tables":{"items":{"roles":{"editor":"read"}}}}`},
		{name: "a right other than read or write", block: `{"tables":{"items":{"roles":{"editor":"own"}}}}`, wantErr: "roles.editor"},
		{name: "an empty role name", block: `{"tables":{"items":{"roles":{"":"read"}}}}`, wantErr: "roles."},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := DecodeBlock([]byte(c.block))

			if c.wantErr == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.ErrorContains(t, err, c.wantErr)
		})
	}
}

func setupBlock(t *testing.T, block string) *Block {
	t.Helper()
	decoded, err := DecodeBlock([]byte(block))
	require.NoError(t, err)
	return decoded
}
