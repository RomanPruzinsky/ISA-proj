/** This test file was generated with the help of an AI tool (Claude) */

package zone

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"xpruzir00/isa-proj/src/consts/qtype"
)

const SOA = "@ IN SOA ns1.home.lan. admin.home.lan. 1 7200 3600 1209600 3600\n"

const HEADER = "$ORIGIN home.lan.\n$TTL 3600\n" + SOA

// writeTemp: Creates temporary file with `content` and returns its path
func writeTemp(t *testing.T, content string) string {
	path := filepath.Join(t.TempDir(), "zone")
	err := os.WriteFile(path, []byte(content), 0o644)
	if err != nil {
		t.Fatal(err)
	}
	return path
}

// TestLoadValid: Checks assignment example zone is parsed into records
func TestLoadValid(t *testing.T) {
	content := HEADER + strings.Join([]string{
		"@       IN NS    ns1",
		"@       IN MX    10 mail",
		"ns1     IN A     192.168.1.1",
		"router  IN A     192.168.1.1",
		"router  IN AAAA  fd00:cafe::1",
		"nas     IN A     192.168.1.20",
		"mail    IN A     192.168.1.25",
		"media   IN CNAME nas",
		"",
	}, "\n")

	zones, err := Load([]string{writeTemp(t, content)})
	if err != nil {
		t.Fatal(err)
	}

	z, found := zones.GetLongest("router.home.lan")
	if !found {
		t.Fatal("zone home.lan not found")
	}
	if z.Apex != "home.lan" {
		t.Errorf("Apex = %q, want home.lan", z.Apex)
	}
	if z.Soa == nil || z.Soa.Minttl != 3600 {
		t.Errorf("Soa = %v", z.Soa)
	}

	wantCounts := map[string]int{
		"home.lan":        3,
		"router.home.lan": 2,
		"nas.home.lan":    1,
		"media.home.lan":  1,
	}
	for owner, count := range wantCounts {
		if got := len(z.Records[owner]); got != count {
			t.Errorf("%s has %d records, want %d", owner, got, count)
		}
	}

	cname := z.Records["media.home.lan"][0].String()
	if !strings.Contains(cname, "nas.home.lan.") {
		t.Errorf("CNAME = %q, want target nas.home.lan.", cname)
	}
	if !z.Exists("home.lan") || !z.Exists("nas.home.lan") || z.Exists("nope.home.lan") {
		t.Errorf("Exists gives wrong answers")
	}
}

// TestLoadOwnerForms: Checks `@`, relative, absolute, repeated and case-insensitive owners
func TestLoadOwnerForms(t *testing.T) {
	content := HEADER + strings.Join([]string{
		"abs.home.lan. IN A 1.1.1.1",
		"REL IN A 1.1.1.2",
		"       IN A 1.1.1.3",
		"mixed.HOME.lan. 60 in a 1.1.1.4",
		"",
	}, "\n")

	zones, err := Load([]string{writeTemp(t, content)})
	if err != nil {
		t.Fatal(err)
	}
	z, _ := zones.GetLongest("home.lan")

	wantCounts := map[string]int{
		"abs.home.lan":   1,
		"rel.home.lan":   2,
		"mixed.home.lan": 1,
	}
	for owner, count := range wantCounts {
		if got := len(z.Records[owner]); got != count {
			t.Errorf("%s has %d records, want %d", owner, got, count)
		}
	}
	if ttl := z.Records["mixed.home.lan"][0].Header().Ttl; ttl != 60 {
		t.Errorf("explicit TTL = %d, want 60", ttl)
	}
	if ttl := z.Records["abs.home.lan"][0].Header().Ttl; ttl != 3600 {
		t.Errorf("default TTL = %d, want 3600", ttl)
	}
}

// TestLoadWithoutOrigin: Checks first SOA with absolute owner becomes origin
func TestLoadWithoutOrigin(t *testing.T) {
	content := "home.lan. 60 IN SOA ns1 admin 1 1 1 1 1\nwww 60 IN A 1.1.1.1\n"

	zones, err := Load([]string{writeTemp(t, content)})
	if err != nil {
		t.Fatal(err)
	}
	z, found := zones.GetLongest("www.home.lan")
	if !found || z.Apex != "home.lan" {
		t.Fatalf("zone not found or wrong apex: %v", z.Apex)
	}
	if len(z.Records["www.home.lan"]) != 1 {
		t.Errorf("www.home.lan record missing")
	}
}

// TestLoadComments: Checks comments, blank lines and CRLF are ignored
func TestLoadComments(t *testing.T) {
	content := "; comment\r\n\r\n$ORIGIN home.lan. ; origin\r\n$TTL 60\r\n" +
		"@ IN SOA ns1.home.lan. admin.home.lan. 1 1 1 1 1 ; soa\r\n\r\n" +
		"www IN A 1.1.1.1\r\n"

	zones, err := Load([]string{writeTemp(t, content)})
	if err != nil {
		t.Fatal(err)
	}
	z, _ := zones.GetLongest("home.lan")
	if len(z.Records["www.home.lan"]) != 1 {
		t.Errorf("www.home.lan record missing")
	}
}

// TestLoadSkipsUnsupportedType: Checks registered unsupported type is skipped but owner exists
func TestLoadSkipsUnsupportedType(t *testing.T) {
	content := HEADER + "geo IN LOC garbage\n"

	zones, err := Load([]string{writeTemp(t, content)})
	if err != nil {
		t.Fatal(err)
	}
	z, _ := zones.GetLongest("home.lan")
	if !z.Exists("geo.home.lan") {
		t.Errorf("geo.home.lan should exist")
	}
	for _, record := range z.Records["geo.home.lan"] {
		if qtype.Type(record.Header().Rrtype) == qtype.Type(29) {
			t.Errorf("LOC should be skipped")
		}
	}
}

// TestLoadSkipsTypeUnknownToMiekg: Checks registered types that miekg/dns cannot parse are skipped, owner exists
func TestLoadSkipsTypeUnknownToMiekg(t *testing.T) {
	content := HEADER + "old IN WKS 192.168.1.1 tcp 25\nnew IN UNECE garbage\n"

	zones, err := Load([]string{writeTemp(t, content)})
	if err != nil {
		t.Fatal(err)
	}
	z, _ := zones.GetLongest("home.lan")
	for _, owner := range []string{"old.home.lan", "new.home.lan"} {
		if !z.Exists(owner) || len(z.Records[owner]) != 0 {
			t.Errorf("%s should exist without records, has %v", owner, z.Records[owner])
		}
	}
}

// TestLoadNestedZones: Checks longest apex wins among nested zones
func TestLoadNestedZones(t *testing.T) {
	outer := writeTemp(t, "$ORIGIN lan.\n$TTL 60\n@ IN SOA ns.lan. a.lan. 1 1 1 1 1\n")
	inner := writeTemp(t, "$ORIGIN home.lan.\n$TTL 60\n"+SOA)

	zones, err := Load([]string{outer, inner})
	if err != nil {
		t.Fatal(err)
	}
	if z, _ := zones.GetLongest("www.home.lan"); z.Apex != "home.lan" {
		t.Errorf("Apex = %q, want home.lan", z.Apex)
	}
	if z, _ := zones.GetLongest("other.lan"); z.Apex != "lan" {
		t.Errorf("Apex = %q, want lan", z.Apex)
	}
}

// TestLoadErrors: Checks every forbidden zone content is rejected with `<file>:<line>:`
func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"no SOA", "$ORIGIN home.lan.\n$TTL 60\nwww IN A 1.1.1.1\n"},
		{"two SOA", HEADER + SOA},
		{"SOA owner not origin", "$ORIGIN home.lan.\n$TTL 60\nwww IN SOA ns. a. 1 1 1 1 1\n"},
		{"no origin and first not SOA", "$TTL 60\nwww.home.lan. IN A 1.1.1.1\n"},
		{"no origin and SOA relative", "home 60 IN SOA ns. a. 1 1 1 1 1\n"},
		{"relative origin", "$ORIGIN home.lan\n$TTL 60\n" + SOA},
		{"origin twice", HEADER + "$ORIGIN home.lan.\n"},
		{"origin no value", "$ORIGIN\n"},
		{"ttl directive no value", "$TTL\n"},
		{"ttl directive bad", "$TTL 1h\n"},
		{"owner outside zone", HEADER + "www.other.lan. IN A 1.1.1.1\n"},
		{"owner outside zone suffix only", HEADER + "www.xhome.lan. IN A 1.1.1.1\n"},
		{"no ttl and no $TTL", "$ORIGIN home.lan.\n@ IN SOA ns. a. 1 1 1 1 1\n"},
		{"ttl too big", HEADER + "www 2147483648 IN A 1.1.1.1\n"},
		{"ttl with unit", HEADER + "www 1h IN A 1.1.1.1\n"},
		{"unregistered type", HEADER + "www IN FOO bar\n"},
		{"no type", HEADER + "www IN\n"},
		{"bad A", HEADER + "www IN A 999.1.1.1\n"},
		{"bad AAAA", HEADER + "www IN AAAA 1.1.1.1\n"},
		{"A no rdata", HEADER + "www IN A\n"},
		{"MX preference too big", HEADER + "@ IN MX 65536 mail\n"},
		{"MX no preference", HEADER + "@ IN MX mail\n"},
		{"SOA missing fields", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. 1 1 1\n"},
		{"SOA minimum too big", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. 1 1 1 1 2147483648\n"},
		{"SOA refresh with unit", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. 1 2h 1 1 1\n"},
		{"SOA retry with unit", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. 1 1 30m 1 1\n"},
		{"SOA expire with unit", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. 1 1 1 1w 1\n"},
		{"SOA minimum with unit", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. 1 1 1 1 1h\n"},
		{"SOA refresh too big", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. 1 4294967296 1 1 1\n"},
		{"SOA serial negative", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. -1 1 1 1 1\n"},
		{"SOA parentheses", "$ORIGIN home.lan.\n$TTL 60\n@ IN SOA ns. a. ( 1 1 1 1 1 )\n"},
		{"different TTLs", HEADER + "www 60 IN A 1.1.1.1\nwww 61 IN A 1.1.1.2\n"},
		{"CNAME after other", HEADER + "www IN A 1.1.1.1\nwww IN CNAME other\n"},
		{"other after CNAME", HEADER + "www IN CNAME other\nwww IN A 1.1.1.1\n"},
		{"two CNAME", HEADER + "www IN CNAME a\nwww IN CNAME b\n"},
		{"first record no owner", "   $TTL 60\n"},
		{"first record no owner SOA", " 60 IN SOA ns. a. 1 1 1 1 1\n"},
		{"invalid UTF-8", HEADER + "b\xff\xfe IN A 1.1.1.1\n"},
		{"invalid UTF-8 in comment", HEADER + "www IN A 1.1.1.1 ; \xff\n"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeTemp(t, test.content)
			_, err := Load([]string{path})
			if err == nil {
				t.Fatalf("expected error")
			}
			if !strings.HasPrefix(err.Error(), path+":") {
				t.Errorf("error %q should start with %q", err, path+":")
			}
		})
	}
}

// TestLoadDifferentTtlsForDifferentTypes: Checks TTL clash only counts for same type
func TestLoadDifferentTtlsForDifferentTypes(t *testing.T) {
	content := HEADER + "www 60 IN A 1.1.1.1\nwww 120 IN AAAA ::1\n"

	_, err := Load([]string{writeTemp(t, content)})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// TestLoadSameApexTwice: Checks two zones with same apex are rejected
func TestLoadSameApexTwice(t *testing.T) {
	first := writeTemp(t, HEADER)
	second := writeTemp(t, HEADER)

	_, err := Load([]string{first, second})
	if err == nil {
		t.Errorf("expected error")
	}
}

// TestLoadMissingFile: Checks unreadable file is error
func TestLoadMissingFile(t *testing.T) {
	_, err := Load([]string{"/nonexistent"})
	if err == nil {
		t.Errorf("expected error")
	}
}
