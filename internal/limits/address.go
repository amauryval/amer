package limits

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

const (
	forwardedFor = "X-Forwarded-For"
	ipv6Group    = 64
)

// Proxies are the addresses and ranges of the proxies in front of an instance.
type Proxies []netip.Prefix

// ParseProxies reads addresses and ranges, as "10.0.0.1" or "172.20.0.0/24".
func ParseProxies(declared []string) (Proxies, error) {
	var proxies Proxies
	for _, text := range declared {
		prefix, err := parseProxy(strings.TrimSpace(text))
		if err != nil {
			return nil, fmt.Errorf("trusted proxy %q: neither an address nor a range", text)
		}
		proxies = append(proxies, prefix)
	}
	return proxies, nil
}

func parseProxy(text string) (netip.Prefix, error) {
	if !strings.Contains(text, "/") {
		address, err := netip.ParseAddr(text)
		if err != nil || address.Zone() != "" {
			return netip.Prefix{}, fmt.Errorf("not an address")
		}
		address = address.Unmap()
		return netip.PrefixFrom(address, address.BitLen()), nil
	}
	prefix, err := netip.ParsePrefix(text)
	if err != nil {
		return netip.Prefix{}, err
	}
	const mapped = 96
	if prefix.Addr().Is4In6() && prefix.Bits() >= mapped {
		prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-mapped)
	}
	return prefix.Masked(), nil
}

func (p Proxies) holds(address netip.Addr) bool {
	return slices.ContainsFunc(p, func(prefix netip.Prefix) bool { return prefix.Contains(address) })
}

// visitor is the address the request comes from; undeclared reports a proxy of this machine or of a
// private network that was not declared. ok is false when the connection has no address.
func (p Proxies) visitor(r *http.Request) (address netip.Addr, undeclared, ok bool) {
	remote, ok := remoteAddress(r.RemoteAddr)
	if !ok {
		return netip.Addr{}, false, false
	}
	forwarded := r.Header.Values(forwardedFor)
	if !p.holds(remote) {
		return remote, len(forwarded) > 0 && (remote.IsLoopback() || remote.IsPrivate()), true
	}
	return p.behind(remote, forwarded), false, true
}

// behind walks what the proxies forwarded from the right, to the first address that is not one.
func (p Proxies) behind(last netip.Addr, forwarded []string) netip.Addr {
	if len(forwarded) == 0 {
		return last
	}
	entries := strings.Split(strings.Join(forwarded, ","), ",")
	for _, entry := range slices.Backward(entries) {
		address, err := netip.ParseAddr(strings.TrimSpace(entry))
		if err != nil || address.Zone() != "" {
			return last
		}
		last = address.Unmap()
		if !p.holds(last) {
			return last
		}
	}
	return last
}

func remoteAddress(remote string) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	address, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return address.WithZone("").Unmap(), true
}

// keyOf is what an address counts as: an IPv6 one by its /64.
func keyOf(address netip.Addr) string {
	if address.Is4() {
		return address.String()
	}
	group, err := address.Prefix(ipv6Group)
	if err != nil {
		return address.String()
	}
	return group.String()
}
