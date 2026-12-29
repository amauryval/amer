// Package sealed encrypts a stream under a key of the settings, by pieces that can neither be changed,
// cut nor moved unseen (ADR-0030).
package sealed

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
)

// MinKey is the fewest bytes a key may have.
const MinKey = 32

const (
	mark         = "AMERSEAL"
	format       = 1
	saltSize     = 32
	derivedSize  = 32
	saltStart    = len(mark) + 1
	verifyStart  = saltStart + saltSize
	headSize     = verifyStart + derivedSize
	keyInfo      = "amer sealed 1 key"
	verifierInfo = "amer sealed 1 verifier"
)

// Mark is the first bytes of a sealed content.
var Mark = []byte(mark)

var (
	// ErrKey is the failure of a content sealed with another key.
	ErrKey = errors.New("sealed with another key")
	// ErrDamaged is the failure of a content changed, reordered, cut or followed by something.
	ErrDamaged = errors.New("sealed content is damaged")
)

// Seal returns the sealed form of the plain content, read as it is asked for.
func Seal(key string, plain io.Reader) (io.Reader, error) {
	head := make([]byte, headSize)
	copy(head, mark)
	head[len(mark)] = format
	rand.Read(head[saltStart:verifyStart])
	aead, verifier, err := derive(key, head[saltStart:verifyStart])
	if err != nil {
		return nil, err
	}
	copy(head[verifyStart:], verifier)
	sealer := func(dst, nonce, piece []byte) ([]byte, error) {
		return aead.Seal(dst, nonce, piece, head), nil
	}
	return newStream(plain, pieceSize, sealer, head), nil
}

// Open returns the plain form of a sealed content, once its head tells it was sealed with this key.
func Open(key string, content io.Reader) (io.Reader, error) {
	head := make([]byte, headSize)
	n, _, err := fill(content, head)
	if err != nil {
		return nil, err
	}
	if n < headSize || !bytes.HasPrefix(head, []byte(mark)) {
		return nil, fmt.Errorf("%w: no head of a sealed content", ErrDamaged)
	}
	if head[len(mark)] != format {
		return nil, fmt.Errorf("%w: unknown format %d", ErrDamaged, head[len(mark)])
	}
	aead, verifier, err := derive(key, head[saltStart:verifyStart])
	if err != nil {
		return nil, err
	}
	if !hmac.Equal(verifier, head[verifyStart:]) {
		return nil, ErrKey
	}
	opener := func(dst, nonce, piece []byte) ([]byte, error) {
		plain, err := aead.Open(dst, nonce, piece, head)
		if err != nil {
			return nil, ErrDamaged
		}
		return plain, nil
	}
	return newStream(content, pieceSize+aead.Overhead(), opener, nil), nil
}

func derive(key string, salt []byte) (cipher.AEAD, []byte, error) {
	if len(key) < MinKey {
		return nil, nil, fmt.Errorf("sealed: key of fewer than %d bytes", MinKey)
	}
	secret, err := hkdf.Key(sha256.New, []byte(key), salt, keyInfo, derivedSize)
	if err != nil {
		return nil, nil, fmt.Errorf("sealed: derive the key: %w", err)
	}
	verifier, err := hkdf.Key(sha256.New, []byte(key), salt, verifierInfo, derivedSize)
	if err != nil {
		return nil, nil, fmt.Errorf("sealed: derive the verifier: %w", err)
	}
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, nil, fmt.Errorf("sealed: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, fmt.Errorf("sealed: %w", err)
	}
	return aead, verifier, nil
}
