package rcode

import "github.com/miekg/dns"

const (
	// NoError: good
	NoError = dns.RcodeSuccess

	// FormErr: rejected in steps 3–8 of Message processing
	FormErr = dns.RcodeFormatError

	// ServFail: query would have been sent to the upstream
	ServFail = dns.RcodeServerFailure

	// NxDomain: blocked / non existent
	NxDomain = dns.RcodeNameError

	// NotImp: rejected in steps 3–8 of Message processing
	NotImp = dns.RcodeNotImplemented

	// Refused: rejected in steps 3–8 of Message processing
	Refused = dns.RcodeRefused
)
