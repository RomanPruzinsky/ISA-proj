/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"bytes"
	"testing"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/verdict"

	"github.com/miekg/dns"
)

// TestBuiltResponseHeader: Local, blocked and SERVFAIL responses have required header, question and OPT
func TestBuiltResponseHeader(t *testing.T) {
	s := serverOf(zoneConfig(t, NO_UPSTREAM, TEST_ZONE, "ads.example.com"))
	tests := []struct {
		qname   string
		verdict verdict.Verdict
	}{
		{"RoUtEr.home.lan.", verdict.LOCAL},
		{"printer.HOME.lan.", verdict.LOCAL},
		{"www.ADS.example.com.", verdict.BLOCKED},
		{"www.Example.com.", verdict.FORWARDED},
	}

	for _, test := range tests {
		for _, withOpt := range []bool{false, true} {
			query := newQuery(test.qname, dns.TypeA)
			query.Id = 0x1234
			query.RecursionDesired = withOpt
			query.CheckingDisabled = !withOpt
			query.AuthenticatedData = true
			query.Zero = true
			if withOpt {
				query.SetEdns0(4096, false)
			}
			raw, _ := query.Pack()

			result, response := ask(t, s, query)

			if result.verdict != test.verdict {
				t.Fatalf("%s: got %s", test.qname, result.verdict)
			}
			if response.Id != 0x1234 || !response.Response || response.Opcode != dns.OpcodeQuery {
				t.Errorf("%s: ID %#x, QR %v, OPCODE %d", test.qname, response.Id, response.Response, response.Opcode)
			}
			if response.RecursionDesired != withOpt || response.CheckingDisabled != !withOpt {
				t.Errorf("%s: RD or CD not copied", test.qname)
			}
			if !response.RecursionAvailable || response.AuthenticatedData || response.Zero {
				t.Errorf("%s: RA %v, AD %v, Z %v", test.qname, response.RecursionAvailable, response.AuthenticatedData, response.Zero)
			}
			if response.Authoritative != (test.verdict == verdict.LOCAL) {
				t.Errorf("%s: AA %v", test.qname, response.Authoritative)
			}

			_, questionEnd, _ := parseQuestion(raw)
			if !bytes.Equal(result.response[12:questionEnd], raw[12:questionEnd]) {
				t.Errorf("%s: question not copied byte-for-byte", test.qname)
			}

			opt := response.IsEdns0()
			if !withOpt && opt != nil {
				t.Errorf("%s: unexpected OPT", test.qname)
			}
			if withOpt && (opt == nil || opt.Version() != 0 || len(opt.Option) != 0 || opt.UDPSize() < limits.EDNS_MAX_PAYLOAD) {
				t.Errorf("%s: bad OPT %v", test.qname, opt)
			}
		}
	}
}
