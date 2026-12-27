package store

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ReadBlock(t *testing.T) {
	cases := []struct {
		name      string
		script    string
		wantBlock bool
		wantErr   string
	}{
		{name: "a script without block", script: "CREATE TABLE a (b TEXT);"},
		{name: "a block", script: `/* amer {"tables":{}} */`, wantBlock: true},
		{name: "two blocks", script: `/* amer {"tables":{}} */ /* amer {"functions":{}} */`, wantErr: "only one /* amer block is accepted"},
		{name: "text after the block", script: `/* amer {"tables":{}} */ SELECT 1;`, wantErr: "the /* amer block must be the last thing of the file"},
		{name: "an unterminated block", script: `/* amer {"tables":{}}`, wantErr: "the /* amer block is not closed"},
		{name: "a block in a string is ignored", script: `SELECT '/* amer';`},
		{name: "a block in a line comment is ignored", script: `-- /* amer {"tables":{}} */`},
		{name: "a block the decoder refuses", script: `/* amer {"nope":1} */`, wantErr: `/* amer block: unknown key "nope"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			block, err := readBlock(c.script)
			if c.wantErr != "" {
				assert.ErrorContains(t, err, c.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.wantBlock, block != nil)
		})
	}
}

func Test_Store_BlockRefused(t *testing.T) {
	series := setupComponent("a", setupTable("a_items", "title TEXT"), `/* amer {"nope":1} */`)
	_, err := Open(context.Background(), setupOptions(t.TempDir(), series))
	assert.ErrorContains(t, err, "0002_step.sql")
	assert.ErrorContains(t, err, `unknown key "nope"`)
}
