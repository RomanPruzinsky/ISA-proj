/** This test file was generated with the help of an AI tool (Claude) */

package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const UPSTREAM = "https://cloudflare-dns.com/dns-query"

// writeTemp: Creates temporary file with `content` and returns its path
func writeTemp(t *testing.T, content string) string {
	path := filepath.Join(t.TempDir(), "file")
	err := os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// TestParseResult: Checks result code for different args
func TestParseResult(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want ArgsParsingResult
	}{
		{"minimal", []string{"-u", UPSTREAM}, ALL_GOOD},
		{"http UPSTREAM", []string{"-u", "http://localhost:8080/dns"}, ALL_GOOD},
		{"all options", []string{"-u", UPSTREAM, "-p", "5353", "-a", "127.0.0.1", "-w", "10", "--insecure"}, ALL_GOOD},
		{"any order", []string{"--insecure", "-w", "1", "-a", "::1", "-p", "1", "-u", UPSTREAM}, ALL_GOOD},
		{"port max", []string{"-u", UPSTREAM, "-p", "65535"}, ALL_GOOD},
		{"timeout max", []string{"-u", UPSTREAM, "-w", "3600"}, ALL_GOOD},
		{"ipv6 address", []string{"-u", UPSTREAM, "-a", "::"}, ALL_GOOD},

		{"help", []string{"-h"}, HELP_CALLED},
		{"long help", []string{"--help"}, HELP_CALLED},
		{"help wins over invalid", []string{"-p", "0", "-x", "-h"}, HELP_CALLED},

		{"no args", []string{}, ERROR},
		{"no UPSTREAM", []string{"-p", "53"}, ERROR},
		{"UPSTREAM no value", []string{"-u"}, ERROR},
		{"UPSTREAM ftp", []string{"-u", "ftp://example.com"}, ERROR},
		{"UPSTREAM no scheme", []string{"-u", "example.com"}, ERROR},
		{"UPSTREAM no host", []string{"-u", "https://"}, ERROR},
		{"UPSTREAM only port", []string{"-u", "https://:443/dns-query"}, ERROR},
		{"UPSTREAM opaque", []string{"-u", "http:example.com"}, ERROR},
		{"UPSTREAM repeated", []string{"-u", UPSTREAM, "-u", UPSTREAM}, ERROR},
		{"port repeated", []string{"-u", UPSTREAM, "-p", "1", "-p", "2"}, ERROR},
		{"port zero", []string{"-u", UPSTREAM, "-p", "0"}, ERROR},
		{"port too big", []string{"-u", UPSTREAM, "-p", "65536"}, ERROR},
		{"port negative", []string{"-u", UPSTREAM, "-p", "-1"}, ERROR},
		{"port text", []string{"-u", UPSTREAM, "-p", "abc"}, ERROR},
		{"port no value", []string{"-u", UPSTREAM, "-p"}, ERROR},
		{"address repeated", []string{"-u", UPSTREAM, "-a", "::1", "-a", "::1"}, ERROR},
		{"address hostname", []string{"-u", UPSTREAM, "-a", "localhost"}, ERROR},
		{"address brackets", []string{"-u", UPSTREAM, "-a", "[::1]"}, ERROR},
		{"address zone", []string{"-u", UPSTREAM, "-a", "fe80::1%eth0"}, ERROR},
		{"timeout repeated", []string{"-u", UPSTREAM, "-w", "1", "-w", "2"}, ERROR},
		{"timeout zero", []string{"-u", UPSTREAM, "-w", "0"}, ERROR},
		{"timeout too big", []string{"-u", UPSTREAM, "-w", "3601"}, ERROR},
		{"timeout text", []string{"-u", UPSTREAM, "-w", "1s"}, ERROR},
		{"unknown option", []string{"-u", UPSTREAM, "-x"}, ERROR},
		{"stray value", []string{"-u", UPSTREAM, "stray"}, ERROR},

		{"zone missing file", []string{"-u", UPSTREAM, "-z", "/nonexistent"}, FILE_ERROR},
		{"blocklist missing file", []string{"-u", UPSTREAM, "-b", "/nonexistent"}, FILE_ERROR},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, got := Parse(test.args)
			if got != test.want {
				t.Errorf("Parse(%v) = %v, want %v", test.args, got, test.want)
			}
		})
	}
}

// TestParseDefaults: Checks config of only mandatory args
func TestParseDefaults(t *testing.T) {
	config, result := Parse([]string{"-u", UPSTREAM})
	if result != ALL_GOOD {
		t.Fatalf("result = %v", result)
	}

	if config.Upstream.String() != UPSTREAM {
		t.Errorf("Upstream = %v", config.Upstream)
	}
	if config.Port != 53 {
		t.Errorf("Port = %d, want 53", config.Port)
	}
	if !config.UseAllAddresses() {
		t.Errorf("Address = %v, want all addresses", config.Address)
	}
	if config.Timeout != 3*time.Second {
		t.Errorf("Timeout = %v, want 3s", config.Timeout)
	}
	if config.Insecure {
		t.Errorf("Insecure = true, want false")
	}
}

// TestParseValues: Checks config of all options set
func TestParseValues(t *testing.T) {
	args := []string{"-u", UPSTREAM, "-p", "5353", "-a", "192.168.1.10", "-w", "10", "--insecure"}
	config, result := Parse(args)
	if result != ALL_GOOD {
		t.Fatalf("result = %v", result)
	}

	if config.Port != 5353 {
		t.Errorf("Port = %d, want 5353", config.Port)
	}
	if config.UseAllAddresses() || config.Address.String() != "192.168.1.10" {
		t.Errorf("Address = %v, want 192.168.1.10", config.Address)
	}
	if config.Timeout != 10*time.Second {
		t.Errorf("Timeout = %v, want 10s", config.Timeout)
	}
	if !config.Insecure {
		t.Errorf("Insecure = false, want true")
	}
}

// TestParseRepeatedFiles: Checks `-z` and `-b` can be repeated and are all loaded
func TestParseRepeatedFiles(t *testing.T) {
	zoneA := writeTemp(t, "$ORIGIN a.lan.\n$TTL 60\n@ IN SOA ns.a.lan. admin.a.lan. 1 1 1 1 1\n")
	zoneB := writeTemp(t, "$ORIGIN b.lan.\n$TTL 60\n@ IN SOA ns.b.lan. admin.b.lan. 1 1 1 1 1\n")
	blockA := writeTemp(t, "ads.example.com\n")
	blockB := writeTemp(t, "tracker.example.net\n")

	args := []string{"-u", UPSTREAM, "-z", zoneA, "-z", zoneB, "-b", blockA, "-b", blockB}
	config, result := Parse(args)
	if result != ALL_GOOD {
		t.Fatalf("result = %v", result)
	}

	for _, apex := range []string{"a.lan", "b.lan"} {
		loaded, found := config.Zones.GetLongest(apex)
		if !found || loaded.Apex != apex {
			t.Errorf("zone %s not loaded, got apex %q", apex, loaded.Apex)
		}
	}
	for _, name := range []string{"ads.example.com", "tracker.example.net"} {
		if _, found := config.Blocklist.GetLongest(name); !found {
			t.Errorf("name %s not blocked", name)
		}
	}
}

// TestParseBadFileContent: Checks bad zone or blocklist content gives file error
func TestParseBadFileContent(t *testing.T) {
	bad := writeTemp(t, "!!! nonsense\n")

	_, result := Parse([]string{"-u", UPSTREAM, "-z", bad})
	if result != FILE_ERROR {
		t.Errorf("bad zone: result = %v, want FILE_ERROR", result)
	}
	_, result = Parse([]string{"-u", UPSTREAM, "-b", bad})
	if result != FILE_ERROR {
		t.Errorf("bad blocklist: result = %v, want FILE_ERROR", result)
	}
}
