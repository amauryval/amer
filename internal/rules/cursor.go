package rules

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"strconv"
)

const fingerprintBytes = 9

// cursor is where a page ended: the sort values of its last record, and the list it belongs to.
type cursor struct {
	List   string `json:"l"`
	Values []any  `json:"v"`
}

// fingerprint tells two lists apart: their table, visibility, filters and sort.
func (v *View) fingerprint(filters []clause, keys []key) string {
	parts := []string{v.table}
	for _, field := range v.fields {
		parts = append(parts, field.Name)
	}
	for _, conditions := range [][]clause{v.where, filters} {
		parts = append(parts, "")
		for _, c := range conditions {
			parts = append(parts, c.canonical())
		}
	}
	return digestOf(append(parts, orderBy(keys)))
}

// digestOf is the short digest of what a list is made of.
func digestOf(parts []string) string {
	content, err := json.Marshal(parts)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(content)
	return base64.RawURLEncoding.EncodeToString(sum[:fingerprintBytes])
}

func encodeCursor(c cursor) (string, error) {
	content, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(content), nil
}

// decodeCursor reads a cursor a caller sends back, false when it is not one.
func decodeCursor(text string) (cursor, bool) {
	var c cursor
	content, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return c, false
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.UseNumber()
	decoder.DisallowUnknownFields()
	if decoder.Decode(&c) != nil {
		return c, false
	}
	if _, err := decoder.Token(); err != io.EOF {
		return c, false
	}
	for i, value := range c.Values {
		var ok bool
		if c.Values[i], ok = cursorValue(value); !ok {
			return c, false
		}
	}
	return c, true
}

// cursorValue keeps what a column may hold, an integer keeping every digit.
func cursorValue(value any) (any, bool) {
	switch v := value.(type) {
	case nil, string:
		return v, true
	case json.Number:
		if integer, err := strconv.ParseInt(string(v), 10, 64); err == nil {
			return integer, true
		}
		number, err := strconv.ParseFloat(string(v), 64)
		return number, err == nil
	default:
		return nil, false
	}
}
