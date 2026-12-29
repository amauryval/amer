package s3

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Bucket_Get_Errors(t *testing.T) {
	cases := []struct {
		name    string
		answer  answerFunc
		wantErr string
	}{
		{
			name:    "operation, status, code and message",
			answer:  override(http.MethodGet, "", http.StatusBadRequest, `<Error><Code>InvalidArgument</Code><Message>bad range</Message></Error>`),
			wantErr: "s3: get: status 400 InvalidArgument: bad range",
		},
		{
			name: "keys echoed by the storage are hidden",
			answer: override(http.MethodGet, "", http.StatusForbidden,
				`<Error><Code>SignatureDoesNotMatch</Code><Message>key `+testAccess+`, secret `+testSecret+`</Message></Error>`),
			wantErr: "s3: get: status 403 SignatureDoesNotMatch: key ***, secret ***",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, _ := setupBucket(t, c.answer)
			_, err := b.Get(context.Background(), "a")
			require.EqualError(t, err, c.wantErr)
		})
	}
}
