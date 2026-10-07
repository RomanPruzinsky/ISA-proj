package server

import (
	"xpruzir00/isa-proj/src/consts/limits"

	"github.com/miekg/dns"
)

// udpLimitted: Returns max UDP response size for client
func udpLimitted(udpSize uint16) int {
	return max(limits.EDNS_MIN_PAYLOAD, min(int(udpSize), limits.EDNS_MAX_PAYLOAD))
}

// headerOnlyResponse: Returns header-only `response` with TC set, bare OPT if `hasOpt`
func headerOnlyResponse(response []byte, hasOpt bool) []byte {
	var unpacked dns.Msg
	if err := unpacked.Unpack(response); err != nil {
		return nil
	}

	unpacked.Truncated = true
	unpacked.Answer = nil
	unpacked.Ns = nil
	unpacked.Extra = nil
	if hasOpt {
		unpacked.SetEdns0(limits.EDNS_MAX_PAYLOAD, false)
	}

	unpacked.Compress = false
	packed, err := unpacked.Pack()
	if err != nil {
		return nil
	}
	return packed
}
