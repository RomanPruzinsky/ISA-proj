package rcode

import (
	"strconv"

	"github.com/miekg/dns"
)

// Rcode: RCODE sent to client
type Rcode int

const (
	// NoError: good
	NoError Rcode = dns.RcodeSuccess

	// FormErr: rejected in steps 3–8 of Message processing
	FormErr Rcode = dns.RcodeFormatError

	// ServFail: query would have been sent to the upstream
	ServFail Rcode = dns.RcodeServerFailure

	// NxDomain: blocked / non existent
	NxDomain Rcode = dns.RcodeNameError

	// NotImp: rejected in steps 3–8 of Message processing
	NotImp Rcode = dns.RcodeNotImplemented

	// Refused: rejected in steps 3–8 of Message processing
	Refused Rcode = dns.RcodeRefused
)

// String: returns IANA or "RCODE<n>" if unregistered
func (r Rcode) String() string {
	if s, ok := dns.RcodeToString[int(r)]; ok {
		return s
	}
	return "RCODE" + strconv.Itoa(int(r))
}
