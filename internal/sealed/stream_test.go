package sealed

import (
	"bytes"
	"io"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Open_Damaged(t *testing.T) {
	plain := setupPlain(200000)
	cases := []struct {
		name      string
		damage    func(sealed []byte) []byte
		wantPlain int
	}{
		{
			name:      "changed byte in the second piece",
			damage:    func(s []byte) []byte { s[headSize+sealedPiece+5] ^= 0xff; return s },
			wantPlain: pieceSize,
		},
		{
			name: "two pieces swapped",
			damage: func(s []byte) []byte {
				return slices.Concat(s[:headSize], s[headSize+sealedPiece:headSize+2*sealedPiece],
					s[headSize:headSize+sealedPiece], s[headSize+2*sealedPiece:])
			},
			wantPlain: 0,
		},
		{
			name:      "cut by one byte",
			damage:    func(s []byte) []byte { return s[:len(s)-1] },
			wantPlain: 3 * pieceSize,
		},
		{
			name:      "cut at a piece boundary",
			damage:    func(s []byte) []byte { return s[:headSize+sealedPiece] },
			wantPlain: 0,
		},
		{
			name:      "trailing byte",
			damage:    func(s []byte) []byte { return append(s, 0) },
			wantPlain: 3 * pieceSize,
		},
		{
			name: "two sealed contents together",
			damage: func(s []byte) []byte {
				return append(s, setupSealed(t, plain)...)
			},
			wantPlain: 3 * pieceSize,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sealed := c.damage(setupSealed(t, plain))
			reader, err := Open(testKey, bytes.NewReader(sealed))
			require.NoError(t, err)
			opened, err := io.ReadAll(reader)
			assert.ErrorIs(t, err, ErrDamaged)
			assert.NotErrorIs(t, err, io.EOF)
			assert.Equal(t, c.wantPlain, len(opened))
			assert.True(t, bytes.Equal(plain[:c.wantPlain], opened))
			_, again := reader.Read(make([]byte, 1))
			assert.ErrorIs(t, again, ErrDamaged)
		})
	}
}
