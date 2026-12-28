package outgoing

import (
	"net/netip"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_isPublic(t *testing.T) {
	cases := []struct {
		address    string
		wantPublic bool
	}{
		{address: "0.0.0.0"},
		{address: "0.1.2.3"},
		{address: "10.0.0.1"},
		{address: "100.64.0.1"},
		{address: "127.0.0.1"},
		{address: "169.254.169.254"},
		{address: "172.16.0.1"},
		{address: "172.31.255.255"},
		{address: "192.0.0.1"},
		{address: "192.0.2.1"},
		{address: "192.88.99.1"},
		{address: "192.168.1.1"},
		{address: "198.18.0.1"},
		{address: "198.19.255.255"},
		{address: "198.51.100.1"},
		{address: "203.0.113.1"},
		{address: "224.0.0.1"},
		{address: "240.0.0.1"},
		{address: "255.255.255.255"},
		{address: "::"},
		{address: "::1"},
		{address: "fe80::1"},
		{address: "fe80::1%eth0"},
		{address: "fc00::1"},
		{address: "fd00::1"},
		{address: "fec0::1"},
		{address: "ff02::1"},
		{address: "::7f00:1"},
		{address: "::ffff:127.0.0.1"},
		{address: "::ffff:10.0.0.1"},
		{address: "64:ff9b::808:808"},
		{address: "64:ff9b:1::1"},
		{address: "2002:808:808::1"},
		{address: "2001::1"},
		{address: "2001:2::1"},
		{address: "2001:db8::1"},
		{address: "3fff::1"},
		{address: "100::1"},
		{address: "2606:4700::1%eth0"},
		{address: ""},
		{address: "8.8.8.8", wantPublic: true},
		{address: "1.1.1.1", wantPublic: true},
		{address: "100.63.255.255", wantPublic: true},
		{address: "100.128.0.0", wantPublic: true},
		{address: "172.32.0.1", wantPublic: true},
		{address: "198.20.0.1", wantPublic: true},
		{address: "2606:4700:4700::1111", wantPublic: true},
		{address: "2a00:1450::1", wantPublic: true},
		{address: "::ffff:8.8.8.8", wantPublic: true},
	}
	for _, c := range cases {
		t.Run(c.address, func(t *testing.T) {
			assert.Equal(t, c.wantPublic, isPublic(setupAddress(c.address)))
		})
	}
}

func setupAddress(address string) netip.Addr {
	if address == "" {
		return netip.Addr{}
	}
	return netip.MustParseAddr(address)
}
