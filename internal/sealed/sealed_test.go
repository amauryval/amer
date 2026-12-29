package sealed

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testKey     = "0123456789abcdef0123456789abcdef"
	sealedPiece = pieceSize + 16
)

var shortKeys = []string{"", strings.Repeat("k", MinKey-1)}

func setupPlain(size int) []byte {
	plain := make([]byte, size)
	for i := range plain {
		plain[i] = byte(i % 251)
	}
	return plain
}

func setupSealed(t *testing.T, plain []byte) []byte {
	t.Helper()
	reader, err := Seal(testKey, bytes.NewReader(plain))
	require.NoError(t, err)
	sealed, err := io.ReadAll(reader)
	require.NoError(t, err)
	return sealed
}

func openAll(key string, source io.Reader) ([]byte, error) {
	reader, err := Open(key, source)
	if err != nil {
		return nil, err
	}
	return io.ReadAll(reader)
}

func Test_Seal(t *testing.T) {
	cases := []struct {
		name    string
		size    int
		wantLen int
	}{
		{name: "empty", size: 0, wantLen: 89},
		{name: "one byte", size: 1, wantLen: 90},
		{name: "short of a piece", size: 65535, wantLen: 65624},
		{name: "one piece", size: 65536, wantLen: 65625},
		{name: "a piece and a byte", size: 65537, wantLen: 65642},
		{name: "two pieces", size: 131072, wantLen: 131177},
		{name: "two pieces and a tail", size: 200000, wantLen: 200137},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			plain := setupPlain(c.size)
			sealed := setupSealed(t, plain)
			assert.Len(t, sealed, c.wantLen)
			opened, err := openAll(testKey, bytes.NewReader(sealed))
			require.NoError(t, err)
			assert.True(t, bytes.Equal(plain, opened))
		})
	}
}

func Test_Seal_Fresh(t *testing.T) {
	plain := setupPlain(100)
	assert.NotEqual(t, setupSealed(t, plain), setupSealed(t, plain))
}

func Test_Seal_ShortKey(t *testing.T) {
	for _, key := range shortKeys {
		t.Run(fmt.Sprintf("%d bytes", len(key)), func(t *testing.T) {
			reader, err := Seal(key, bytes.NewReader(setupPlain(10)))
			require.Error(t, err)
			assert.Nil(t, reader)
			assert.NotErrorIs(t, err, ErrKey)
			assert.NotErrorIs(t, err, ErrDamaged)
		})
	}
}

func Test_Open_ShortKey(t *testing.T) {
	sealed := setupSealed(t, setupPlain(10))
	for _, key := range shortKeys {
		t.Run(fmt.Sprintf("%d bytes", len(key)), func(t *testing.T) {
			reader, err := Open(key, bytes.NewReader(sealed))
			require.Error(t, err)
			assert.Nil(t, reader)
			assert.NotErrorIs(t, err, ErrKey)
			assert.NotErrorIs(t, err, ErrDamaged)
		})
	}
}

func Test_Open_Key(t *testing.T) {
	cases := []struct {
		name    string
		key     string
		flip    int
		wantErr error
	}{
		{name: "another key", key: strings.Repeat("x", MinKey), wantErr: ErrKey},
		{name: "changed salt", key: testKey, flip: 9, wantErr: ErrKey},
		{name: "changed verifier", key: testKey, flip: 41, wantErr: ErrKey},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sealed := setupSealed(t, setupPlain(10))
			if c.flip > 0 {
				sealed[c.flip] ^= 0xff
			}
			reader, err := Open(c.key, bytes.NewReader(sealed))
			assert.ErrorIs(t, err, c.wantErr)
			assert.Nil(t, reader)
		})
	}
}

func Test_Open_Head(t *testing.T) {
	cases := []struct {
		name   string
		damage func(sealed []byte) []byte
	}{
		{name: "empty", damage: func([]byte) []byte { return nil }},
		{name: "short head", damage: func(s []byte) []byte { return s[:headSize-1] }},
		{name: "wrong mark", damage: func(s []byte) []byte { s[0] = 'X'; return s }},
		{name: "unknown format", damage: func(s []byte) []byte { s[len(Mark)] = format + 1; return s }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sealed := c.damage(setupSealed(t, setupPlain(10)))
			reader, err := Open(testKey, bytes.NewReader(sealed))
			assert.ErrorIs(t, err, ErrDamaged)
			assert.Nil(t, reader)
		})
	}
}

func Test_Seal_SourceError(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{name: "failure", err: errors.New("source failure")},
		{name: "unexpected end", err: io.ErrUnexpectedEOF},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := io.MultiReader(bytes.NewReader(setupPlain(100)), iotest.ErrReader(c.err))
			reader, err := Seal(testKey, source)
			require.NoError(t, err)
			_, err = io.ReadAll(reader)
			assert.ErrorIs(t, err, c.err)
		})
	}
}

func Test_Open_SourceError(t *testing.T) {
	sealed := setupSealed(t, setupPlain(200000))
	cases := []struct {
		name string
		cut  int
		err  error
	}{
		{name: "in the head", cut: 10, err: errors.New("source failure")},
		{name: "after the head", cut: headSize + sealedPiece + 10, err: io.ErrUnexpectedEOF},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			source := io.MultiReader(bytes.NewReader(sealed[:c.cut]), iotest.ErrReader(c.err))
			_, err := openAll(testKey, source)
			assert.ErrorIs(t, err, c.err)
			assert.NotErrorIs(t, err, ErrDamaged)
		})
	}
}

func Test_Seal_Readers(t *testing.T) {
	cases := []struct {
		name string
		wrap func(io.Reader) io.Reader
	}{
		{name: "whole reads", wrap: func(r io.Reader) io.Reader { return r }},
		{name: "one byte reads", wrap: iotest.OneByteReader},
		{name: "data with the last error", wrap: iotest.DataErrReader},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			plain := setupPlain(70000)
			reader, err := Seal(testKey, c.wrap(bytes.NewReader(plain)))
			require.NoError(t, err)
			sealed, err := io.ReadAll(reader)
			require.NoError(t, err)
			opened, err := openAll(testKey, c.wrap(bytes.NewReader(sealed)))
			require.NoError(t, err)
			assert.True(t, bytes.Equal(plain, opened))
		})
	}
}
