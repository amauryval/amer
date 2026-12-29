package s3

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	algorithm  = "AWS4-HMAC-SHA256"
	service    = "s3"
	terminator = "aws4_request"
	longDate   = "20060102T150405Z"
)

// sign adds the signature version 4 of the request, covering every header it holds, its host and
// the digest of its body. Its path and query must already be in their canonical encoding.
func sign(request *http.Request, body []byte, settings Settings, at time.Time) {
	payload := digest(body)
	date := at.UTC().Format(longDate)
	request.Header.Set("X-Amz-Date", date)
	request.Header.Set("X-Amz-Content-Sha256", payload)
	signed, headers := canonicalHeaders(request)
	canonical := strings.Join([]string{
		request.Method, request.URL.EscapedPath(), request.URL.RawQuery, headers, signed, payload,
	}, "\n")
	scope := strings.Join([]string{date[:8], settings.Region, service, terminator}, "/")
	toSign := strings.Join([]string{algorithm, date, scope, digest([]byte(canonical))}, "\n")
	key := []byte("AWS4" + settings.SecretKey)
	for _, part := range strings.Split(scope, "/") {
		key = mac(key, part)
	}
	request.Header.Set("Authorization", algorithm+
		" Credential="+settings.AccessKey+"/"+scope+
		",SignedHeaders="+signed+
		",Signature="+hex.EncodeToString(mac(key, toSign)))
}

func canonicalHeaders(request *http.Request) (signed, canonical string) {
	values := map[string]string{"host": request.URL.Host}
	for name, held := range request.Header {
		trimmed := make([]string, len(held))
		for i, value := range held {
			trimmed[i] = strings.Join(strings.Fields(value), " ")
		}
		values[strings.ToLower(name)] = strings.Join(trimmed, ",")
	}
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	var lines strings.Builder
	for _, name := range names {
		lines.WriteString(name + ":" + values[name] + "\n")
	}
	return strings.Join(names, ";"), lines.String()
}

// uriEncode escapes every byte but the unreserved ones, and the slash when it separates a path.
func uriEncode(value string, keepSlash bool) string {
	const digits = "0123456789ABCDEF"
	var encoded strings.Builder
	for i := range len(value) {
		c := value[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9',
			c == '-', c == '.', c == '_', c == '~', c == '/' && keepSlash:
			encoded.WriteByte(c)
		default:
			encoded.Write([]byte{'%', digits[c>>4], digits[c&0x0f]})
		}
	}
	return encoded.String()
}

// canonicalQuery encodes the parameters in the order the signature wants them.
func canonicalQuery(parameters map[string]string) string {
	pairs := make([][2]string, 0, len(parameters))
	for name, value := range parameters {
		pairs = append(pairs, [2]string{uriEncode(name, false), uriEncode(value, false)})
	}
	slices.SortFunc(pairs, func(a, b [2]string) int { return strings.Compare(a[0], b[0]) })
	joined := make([]string, len(pairs))
	for i, pair := range pairs {
		joined[i] = pair[0] + "=" + pair[1]
	}
	return strings.Join(joined, "&")
}

func digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func mac(key []byte, message string) []byte {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))
	return h.Sum(nil)
}
