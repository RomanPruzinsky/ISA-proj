package rcode

import (
	"strconv"

	"github.com/miekg/dns"
)

// Rcode: RCODE sent to client
type Rcode int

const (
	// NO_ERROR: good
	NO_ERROR Rcode = dns.RcodeSuccess

	// FORM_ERR: rejected in steps 3–8 of Message processing
	FORM_ERR Rcode = dns.RcodeFormatError

	// SERV_FAIL: query would have been sent to the upstream
	SERV_FAIL Rcode = dns.RcodeServerFailure

	// NX_DOMAIN: blocked / non existent
	NX_DOMAIN Rcode = dns.RcodeNameError

	// NOT_IMP: rejected in steps 3–8 of Message processing
	NOT_IMP Rcode = dns.RcodeNotImplemented

	// REFUSED: rejected in steps 3–8 of Message processing
	REFUSED Rcode = dns.RcodeRefused
)

// String: returns IANA or "RCODE<n>" if unregistered
func (r Rcode) String() string {
	if s, ok := dns.RcodeToString[int(r)]; ok {
		return s
	}
	return "RCODE" + strconv.Itoa(int(r))
}
