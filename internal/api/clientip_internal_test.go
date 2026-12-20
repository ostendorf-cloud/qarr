// SPDX-License-Identifier: Apache-2.0

package api

import (
	"net/http"
	"net/netip"
	"testing"
)

func TestClientAddr(t *testing.T) {
	t.Parallel()

	proxies := []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("fd00::/8")}
	tests := []struct {
		name    string
		peer    string
		headers []string
		trusted []netip.Prefix
		want    string
	}{
		{"no proxy: the peer", "198.51.100.7:4000", nil, nil, "198.51.100.7"},
		{"no proxy: a forged header is not read", "198.51.100.7:4000", []string{"203.0.113.1"}, nil, "198.51.100.7"},
		{"an untrusted peer cannot forward", "198.51.100.7:4000", []string{"203.0.113.1"}, proxies, "198.51.100.7"},
		{"a trusted peer forwards", "10.1.2.3:4000", []string{"203.0.113.1"}, proxies, "203.0.113.1"},
		{
			"the first address from the right outside the set", "10.1.2.3:4000",
			[]string{"203.0.113.50, 203.0.113.1, 10.9.9.9"},
			proxies, "203.0.113.1",
		},
		{
			"a forged left entry is passed over", "10.1.2.3:4000",
			[]string{"1.1.1.1", "203.0.113.1"},
			proxies, "203.0.113.1",
		},
		{
			"two header lines count as one list", "10.1.2.3:4000",
			[]string{"203.0.113.1", "10.5.5.5"},
			proxies, "203.0.113.1",
		},
		{"only trusted hops: the leftmost", "10.1.2.3:4000", []string{"10.7.7.7, 10.8.8.8"}, proxies, "10.7.7.7"},
		{"no header: the proxy", "10.1.2.3:4000", nil, proxies, "10.1.2.3"},
		{"garbage on the right stops at the proxy", "10.1.2.3:4000", []string{"203.0.113.1, not-an-address"}, proxies, "10.1.2.3"},
		{"IPv4 in IPv6 form", "[::ffff:198.51.100.7]:4000", nil, nil, "198.51.100.7"},
		{"IPv6 counts as its /64", "[2001:db8:1:2:aaaa:bbbb:cccc:dddd]:4000", nil, nil, "2001:db8:1:2::"},
		{"IPv6 behind a proxy", "[fd00::1]:4000", []string{"2001:db8:1:2:1::1"}, proxies, "2001:db8:1:2::"},
		{"no port", "198.51.100.7", nil, nil, "198.51.100.7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
			if err != nil {
				t.Fatal(err)
			}
			r.RemoteAddr = tt.peer
			for _, value := range tt.headers {
				r.Header.Add("X-Forwarded-For", value)
			}
			if got := clientAddr(r, tt.trusted); got.String() != tt.want {
				t.Fatalf("clientAddr = %v, want %s", got, tt.want)
			}
		})
	}
}

func TestClientAddr_unknownPeer(t *testing.T) {
	t.Parallel()

	r, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody)
	r.RemoteAddr = "@"
	if got := clientAddr(r, nil); got.IsValid() {
		t.Fatalf("clientAddr = %v, want the zero address", got)
	}
}
