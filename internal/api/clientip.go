// SPDX-License-Identifier: Apache-2.0

package api

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// ipv6Bucket is the prefix an IPv6 client counts as. One subscriber holds a /64, so counting
// single addresses would give a caller 2^64 budgets.
const ipv6Bucket = 64

// clientAddr resolves the address a call counts against. It is the peer of the connection. Only
// when the peer is in trusted does it read X-Forwarded-For: it walks the list from the right
// and takes the first address outside the trusted set. A list entry that is no address stops the
// walk at the last trusted hop, so a forged value never picks the client. The result is the
// bucket of the client: an IPv6 address stands for its /64.
func clientAddr(r *http.Request, trusted []netip.Prefix) netip.Addr {
	peer, ok := peerAddr(r.RemoteAddr)
	if !ok {
		return netip.Addr{}
	}
	client := peer
	if isTrusted(peer, trusted) {
		client = walkForwarded(peer, r.Header.Values("X-Forwarded-For"), trusted)
	}
	return bucket(client)
}

func peerAddr(remote string) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap().WithZone(""), true
}

func walkForwarded(peer netip.Addr, headers []string, trusted []netip.Prefix) netip.Addr {
	var hops []string
	for _, header := range headers {
		hops = append(hops, strings.Split(header, ",")...)
	}
	client := peer
	for i := len(hops) - 1; i >= 0; i-- {
		addr, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
		if err != nil {
			return client
		}
		addr = addr.Unmap().WithZone("")
		if !isTrusted(addr, trusted) {
			return addr
		}
		client = addr
	}
	return client
}

func isTrusted(addr netip.Addr, trusted []netip.Prefix) bool {
	for _, prefix := range trusted {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func bucket(addr netip.Addr) netip.Addr {
	if addr.Is6() {
		prefix, err := addr.Prefix(ipv6Bucket)
		if err == nil {
			return prefix.Addr()
		}
	}
	return addr
}

// peerTrusted reports whether the peer of a request is in the trusted set.
func peerTrusted(r *http.Request, trusted []netip.Prefix) bool {
	peer, ok := peerAddr(r.RemoteAddr)
	return ok && isTrusted(peer, trusted)
}
