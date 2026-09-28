package config

import (
	"net/netip"
	"net/url"
	"time"
	"xpruzir00/isa-proj/src/consts/limits"
)

// Config: validated CLI arguments
type Config struct {
	// Upstream: `-u DOH_URL`, scheme is `http` or `https`
	Upstream *url.URL

	// Port: `-p PORT`, UDP and TCP
	Port uint16

	// Address: `-a ADDRESS`, zero value means all local addresses
	Address netip.Addr

	// ZoneFiles: `-z ZONEFILE`
	ZoneFiles []string

	// Blocklists: `-b BLOCKLIST`
	Blocklists []string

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
		Upstream:   nil,
		Port:       limits.PortDefault,
		Address:    AllAddresses,
		ZoneFiles:  nil,
		Blocklists: nil,
		Timeout:    limits.TimeoutDefault * time.Second,
		Insecure:   false,
	}
}
