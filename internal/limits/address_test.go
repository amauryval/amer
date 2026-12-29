package limits

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func prefixesOf(proxies Proxies) []string {
	var texts []string
	for _, prefix := range proxies {
		texts = append(texts, prefix.String())
	}
	return texts
}

func Test_ParseProxies(t *testing.T) {
	cases := []struct {
		name     string
		declared []string
		want     []string
		wantErr  string
	}{
		{name: "nothing declared", declared: nil, want: nil},
		{name: "an IPv4 address", declared: []string{"10.0.0.1"}, want: []string{"10.0.0.1/32"}},
		{name: "a range with spaces around", declared: []string{" 172.20.0.0/24 "}, want: []string{"172.20.0.0/24"}},
		{name: "an IPv6 address", declared: []string{"::1"}, want: []string{"::1/128"}},
		{name: "an IPv6 range", declared: []string{"fd00::/8"}, want: []string{"fd00::/8"}},
		{name: "an IPv4-mapped address is the IPv4 one", declared: []string{"::ffff:10.0.0.1"}, want: []string{"10.0.0.1/32"}},
		{name: "an IPv4-mapped range is the IPv4 one", declared: []string{"::ffff:10.0.0.0/104"}, want: []string{"10.0.0.0/8"}},
		{name: "a range is masked", declared: []string{"10.1.2.3/8"}, want: []string{"10.0.0.0/8"}},
		{name: "an empty text", declared: []string{""}, wantErr: `trusted proxy ""`},
		{name: "a name", declared: []string{"proxy"}, wantErr: `trusted proxy "proxy"`},
		{name: "a prefix length beyond 32", declared: []string{"10.0.0.0/33"}, wantErr: `trusted proxy "10.0.0.0/33"`},
		{name: "an address with a zone", declared: []string{"fe80::1%eth0"}, wantErr: `trusted proxy "fe80::1%eth0"`},
		{name: "an address with a port", declared: []string{"10.0.0.1:80"}, wantErr: `trusted proxy "10.0.0.1:80"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			proxies, err := ParseProxies(c.declared)
			if c.wantErr != "" {
				require.ErrorContains(t, err, c.wantErr)
				assert.Nil(t, proxies)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, c.want, prefixesOf(proxies))
		})
	}
}
