/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"xpruzir00/isa-proj/src/config"
	"xpruzir00/isa-proj/src/config/zone"
	"xpruzir00/isa-proj/src/consts/verdict"

	"github.com/miekg/dns"
)

// TEST_ZONE: Assignment example zone with SOA MINIMUM 300 and extra names for CNAME chains
const TEST_ZONE = `$ORIGIN home.lan.
$TTL 3600
@       IN SOA   ns1.home.lan. admin.home.lan. 2026091401 7200 3600 1209600 300
@       IN NS    ns1
@       IN MX    10 mail
ns1     IN A     192.168.1.1
router  IN A     192.168.1.1
router  IN AAAA  fd00:cafe::1
nas     120 IN A 192.168.1.20
mail    IN A     192.168.1.25
media   IN CNAME nas
ghost   IN CNAME printer
outside IN CNAME www.example.com.
loop1   IN CNAME loop2
loop2   IN CNAME loop1
x.deep  IN A     10.0.0.1
hop0    IN CNAME hop1
hop1    IN CNAME hop2
hop2    IN CNAME hop3
hop3    IN CNAME hop4
hop4    IN CNAME hop5
hop5    IN CNAME hop6
hop6    IN CNAME hop7
hop7    IN CNAME hop8
hop8    IN CNAME hop9
hop9    IN A     10.0.0.9
`

// zoneConfig: Config forwarding to `upstream` with `zoneContent` loaded and `blocked` names
func zoneConfig(t *testing.T, upstream string, zoneContent string, blocked ...string) config.Config {
	t.Helper()
	path := filepath.Join(t.TempDir(), "zone")
	if err := os.WriteFile(path, []byte(zoneContent), 0o644); err != nil {
		t.Fatal(err)
	}
	zones, err := zone.Load([]string{path})
	if err != nil {
		t.Fatal(err)
	}

	cfg := testConfig(t, upstream)
	cfg.Zones = zones
	for _, name := range blocked {
		cfg.Blocklist.Insert(name, struct{}{})
	}
	return cfg
}

// newQuery: Returns query for `name` and `qType`
func newQuery(name string, qType uint16) *dns.Msg {
	query := new(dns.Msg)
	query.SetQuestion(name, qType)
	return query
}

// ask: Processes `query` on `s`, returns result and unpacked response
func ask(t *testing.T, s *Server, query *dns.Msg) (processedMessageResult, *dns.Msg) {
	t.Helper()
	raw, err := query.Pack()
	if err != nil {
		t.Fatal(err)
	}
	result := processMessage(s, raw, testClient)
	response := new(dns.Msg)
	if err := response.Unpack(result.response); err != nil {
		t.Fatalf("bad response: %v", err)
	}
	return result, response
}

// types: Returns RR types of `records`
func types(records []dns.RR) []uint16 {
	var out []uint16
	for _, record := range records {
		out = append(out, record.Header().Rrtype)
	}
	return out
}

// localCase: Query for `name` and `qType`, expected RCODE, answer types and authority count
type localCase struct {
	name      string
	qType     uint16
	rcode     int
	answer    []uint16
	authority int
}

// checkLocal: Checks every case in `cases` is answered from zone as expected
func checkLocal(t *testing.T, s *Server, cases []localCase) {
	for _, test := range cases {
		t.Run(test.name+" "+dns.TypeToString[test.qType], func(t *testing.T) {
			result, response := ask(t, s, newQuery(test.name, test.qType))

			if result.verdict != verdict.LOCAL || response.Rcode != test.rcode {
				t.Fatalf("got %s %s", result.verdict, dns.RcodeToString[response.Rcode])
			}
			if !slices.Equal(types(response.Answer), test.answer) {
				t.Errorf("answer types %v, want %v", types(response.Answer), test.answer)
			}
			if len(response.Ns) != test.authority {
				t.Errorf("authority has %d records, want %d", len(response.Ns), test.authority)
			}
		})
	}
}

// TestLocalQueriedType: Records of queried type are in answer section
func TestLocalQueriedType(t *testing.T) {
	checkLocal(t, serverOf(zoneConfig(t, NO_UPSTREAM, TEST_ZONE)), []localCase{
		{"router.home.lan.", dns.TypeA, dns.RcodeSuccess, []uint16{dns.TypeA}, 0},
		{"router.home.lan.", dns.TypeAAAA, dns.RcodeSuccess, []uint16{dns.TypeAAAA}, 0},
		{"home.lan.", dns.TypeSOA, dns.RcodeSuccess, []uint16{dns.TypeSOA}, 0},
		{"home.lan.", dns.TypeNS, dns.RcodeSuccess, []uint16{dns.TypeNS}, 0},
		{"home.lan.", dns.TypeMX, dns.RcodeSuccess, []uint16{dns.TypeMX}, 0},
		{"media.home.lan.", dns.TypeCNAME, dns.RcodeSuccess, []uint16{dns.TypeCNAME}, 0},
	})
}

// TestLocalAny: `ANY` returns every record set of name
func TestLocalAny(t *testing.T) {
	checkLocal(t, serverOf(zoneConfig(t, NO_UPSTREAM, TEST_ZONE)), []localCase{
		{"router.home.lan.", dns.TypeANY, dns.RcodeSuccess, []uint16{dns.TypeA, dns.TypeAAAA}, 0},
		{"home.lan.", dns.TypeANY, dns.RcodeSuccess, []uint16{dns.TypeSOA, dns.TypeNS, dns.TypeMX}, 0},
		{"media.home.lan.", dns.TypeANY, dns.RcodeSuccess, []uint16{dns.TypeCNAME}, 0},
	})
}

// TestLocalCnameChain: CNAME is returned and chain followed, last name decides RCODE
func TestLocalCnameChain(t *testing.T) {
	checkLocal(t, serverOf(zoneConfig(t, NO_UPSTREAM, TEST_ZONE)), []localCase{
		{"media.home.lan.", dns.TypeA, dns.RcodeSuccess, []uint16{dns.TypeCNAME, dns.TypeA}, 0},
		{"media.home.lan.", dns.TypeMX, dns.RcodeSuccess, []uint16{dns.TypeCNAME}, 1},
		{"ghost.home.lan.", dns.TypeA, dns.RcodeNameError, []uint16{dns.TypeCNAME}, 1},
		{"outside.home.lan.", dns.TypeA, dns.RcodeSuccess, []uint16{dns.TypeCNAME}, 0},
		{"loop1.home.lan.", dns.TypeA, dns.RcodeSuccess, []uint16{dns.TypeCNAME, dns.TypeCNAME}, 0},
		{"hop1.home.lan.", dns.TypeA, dns.RcodeSuccess, append(slices.Repeat([]uint16{dns.TypeCNAME}, 8), dns.TypeA), 0},
		{"hop0.home.lan.", dns.TypeA, dns.RcodeSuccess, slices.Repeat([]uint16{dns.TypeCNAME}, 8), 1},
	})
}

// TestLocalNegative: Existing name without type gets NOERROR, missing name NXDOMAIN, both with SOA
func TestLocalNegative(t *testing.T) {
	s := serverOf(zoneConfig(t, NO_UPSTREAM, TEST_ZONE))
	checkLocal(t, s, []localCase{
		{"router.home.lan.", dns.TypeMX, dns.RcodeSuccess, nil, 1},
		{"deep.home.lan.", dns.TypeA, dns.RcodeSuccess, nil, 1},
		{"printer.home.lan.", dns.TypeA, dns.RcodeNameError, nil, 1},
	})

	_, response := ask(t, s, newQuery("printer.home.lan.", dns.TypeA))
	soa, ok := response.Ns[0].(*dns.SOA)
	if !ok || soa.Hdr.Name != "home.lan." {
		t.Fatalf("authority is not zone SOA: %v", response.Ns[0])
	}
	if soa.Hdr.Ttl != 300 {
		t.Errorf("SOA TTL = %d, want min(3600, 300)", soa.Hdr.Ttl)
	}
}

// TestLocalTtlUnchanged: Zone TTLs are returned unchanged
func TestLocalTtlUnchanged(t *testing.T) {
	s := serverOf(zoneConfig(t, NO_UPSTREAM, TEST_ZONE))

	for name, want := range map[string]uint32{"nas.home.lan.": 120, "router.home.lan.": 3600} {
		_, response := ask(t, s, newQuery(name, dns.TypeA))
		if len(response.Answer) != 1 || response.Answer[0].Header().Ttl != want {
			t.Errorf("%s: answer %v, want TTL %d", name, response.Answer, want)
		}
	}
}

// TestLocalNotBlockedOrForwarded: Names in zone are local even when blocklist covers them
func TestLocalNotBlockedOrForwarded(t *testing.T) {
	s := serverOf(zoneConfig(t, NO_UPSTREAM, TEST_ZONE, "lan", "router.home.lan"))

	for _, name := range []string{"router.home.lan.", "printer.home.lan."} {
		result, _ := ask(t, s, newQuery(name, dns.TypeA))
		if result.verdict != verdict.LOCAL {
			t.Errorf("%s: got %s", name, result.verdict)
		}
	}
}

// TestBlocked: Blocked name gets NXDOMAIN for any QTYPE with empty answer and authority
func TestBlocked(t *testing.T) {
	s := serverOf(zoneConfig(t, NO_UPSTREAM, TEST_ZONE, "ads.example.com"))

	for _, qType := range []uint16{dns.TypeA, dns.TypeAAAA, dns.TypeMX, dns.TypeSOA, dns.TypeANY, dns.TypeHTTPS} {
		for _, name := range []string{"ads.example.com.", "www.ads.example.com."} {
			result, response := ask(t, s, newQuery(name, qType))
			if result.verdict != verdict.BLOCKED || response.Rcode != dns.RcodeNameError {
				t.Errorf("%s %d: got %s %s", name, qType, result.verdict, dns.RcodeToString[response.Rcode])
			}
			if len(response.Answer) != 0 || len(response.Ns) != 0 {
				t.Errorf("%s %d: answer %v, authority %v", name, qType, response.Answer, response.Ns)
			}
		}
	}
}
