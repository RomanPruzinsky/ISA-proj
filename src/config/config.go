package config

import (
	"net/netip"
	"net/url"
	"time"
	"xpruzir00/isa-proj/src/config/zone"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/trie"
)

// Config: validated CLI arguments
type Config struct {
	// Upstream: `-u DOH_URL`, scheme is `http` or `https`
	Upstream *url.URL

	// Port: `-p PORT`, UDP and TCP
	Port uint16

	// Address: `-a ADDRESS`, zero value means all local addresses
	Address netip.Addr

	// Zones: parsed `-z ZONEFILE` files
	Zones *trie.Node[zone.Zone]

	// Blocklist: names from parsed `-b BLOCKLIST` files
	Blocklist *trie.Node[struct{}]

	// Timeout: `-w TIMEOUT` in seconds
	Timeout time.Duration

	// Insecure: `--insecure`, disables TLS certificate and hostname verification
	Insecure bool
}

var AllAddresses = netip.Addr{}

// UsesAllAddresses: Whether to use all addresses or pick specific ones
func (c Config) UseAllAddresses() bool {
	return c.Address == AllAddresses
}

// DefaultConfig: Initializes to default data
func DefaultConfig() Config {
	return Config{
		Upstream:  nil,
		Port:      limits.PORT_DEFAULT,
		Address:   AllAddresses,
		Zones:     nil,
		Blocklist: nil,
		Timeout:   limits.TIMEOUT_DEFAULT * time.Second,
		Insecure:  false,
	}
}
