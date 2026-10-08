/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"net/netip"
	"testing"
)

// TestNormalizeClient: Checks IPv4-mapped becomes IPv4 and IPv6 zone is removed
func TestNormalizeClient(t *testing.T) {
	cases := map[string]string{
		"127.0.0.1:53":              "127.0.0.1:53",
		"[::ffff:192.168.1.10]:53":  "192.168.1.10:53",
		"[fd00::10]:53412":          "[fd00::10]:53412",
		"[fe80::1%eth0]:53412":      "[fe80::1]:53412",
		"[::ffff:192.168.1.10%x]:5": "192.168.1.10:5",
	}
	for input, want := range cases {
		got := normalizeClient(netip.MustParseAddrPort(input)).String()
		if got != want {
			t.Errorf("normalizeClient(%s) = %s, want %s", input, got, want)
		}
	}
}
