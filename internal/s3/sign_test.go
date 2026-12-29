package s3

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_sign(t *testing.T) {
	const host = "https://examplebucket.s3.amazonaws.com"
	at := time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
	settings := Settings{Bucket: "examplebucket", Region: "us-east-1", AccessKey: testAccess, SecretKey: testSecret}
	cases := []struct {
		name          string
		method        string
		target        string
		headers       map[string]string
		body          string
		wantSignature string
	}{
		{
			name:          "get with a range",
			method:        http.MethodGet,
			target:        host + "/test.txt",
			headers:       map[string]string{"Range": "bytes=0-9"},
			wantSignature: "f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41",
		},
		{
			name:   "put with an escaped key",
			method: http.MethodPut,
			target: host + "/test%24file.text",
			headers: map[string]string{
				"Date":                "Fri, 24 May 2013 00:00:00 GMT",
				"X-Amz-Storage-Class": "REDUCED_REDUNDANCY",
			},
			body:          "Welcome to Amazon S3.",
			wantSignature: "98ad721746da40c64f1a55b78f14c238d841ea1380cd77a1b5971af0ece108bd",
		},
		{
			name:          "lifecycle subresource",
			method:        http.MethodGet,
			target:        host + "/?lifecycle=",
			wantSignature: "fea454ca298b7da1c68078a5d1bdbfbbe0d65c699e0f91ac7a200a0136783543",
		},
		{
			name:          "list with a prefix",
			method:        http.MethodGet,
			target:        host + "/?max-keys=2&prefix=J",
			wantSignature: "34b48302e7b5fa45bde8084f4b7868a86f0a534bc59db6670ed5711ef69dc6f7",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			request := setupRequest(t, c.method, c.target, c.headers, c.body)
			sign(request, []byte(c.body), settings, at)
			assert.Contains(t, request.Header.Get("Authorization"), ",Signature="+c.wantSignature)
		})
	}
}

func setupRequest(t *testing.T, method, target string, headers map[string]string, body string) *http.Request {
	t.Helper()
	request, err := http.NewRequest(method, target, strings.NewReader(body))
	require.NoError(t, err)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	return request
}
