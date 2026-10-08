package server

import (
	"encoding/binary"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/helpers"

	"github.com/miekg/dns"
)

// udpLimitted: Returns max UDP response size for client
func udpLimitted(udpSize uint16) int {
	return max(limits.EDNS_MIN_PAYLOAD, min(int(udpSize), limits.EDNS_MAX_PAYLOAD))
}

// headerOnlyResponse: Returns header and question of `response` with TC set, bare OPT if `hasOpt`
func headerOnlyResponse(response []byte, hasOpt bool) []byte {
	end := limits.HEADER_OCTETS
	qdCount := uint16(0)
	if helpers.Uint16At(response, 4) == 1 {
		if _, questionEnd, ok := parseQuestion(response); ok {
			end = questionEnd
			qdCount = 1
		}
	}

	truncated := append([]byte{}, response[:end]...)
	truncated[2] |= 0b0000_0010
	binary.BigEndian.PutUint16(truncated[4:], qdCount)
	clear(truncated[6:limits.HEADER_OCTETS])

	if hasOpt {
		binary.BigEndian.PutUint16(truncated[10:], 1)
		truncated = append(truncated, 0)
		truncated = binary.BigEndian.AppendUint16(truncated, dns.TypeOPT)
		truncated = binary.BigEndian.AppendUint16(truncated, limits.EDNS_MAX_PAYLOAD)
		truncated = append(truncated, 0, 0, 0, 0, 0, 0)
	}
	return truncated
}
