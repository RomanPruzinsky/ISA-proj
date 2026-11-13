package server

import (
	"bytes"
	"encoding/binary"
	"xpruzir00/isa-proj/src/consts/limits"

	"github.com/miekg/dns"
)

// udpLimitted: Returns max UDP response size for client
func udpLimitted(udpSize uint16) int {
	return max(limits.EDNS_MIN_PAYLOAD, min(int(udpSize), limits.EDNS_MAX_PAYLOAD))
}

// headerOnlyResponse: Returns header and question of `response` with TC set, bare OPT if `hasOpt`
func headerOnlyResponse(response []byte, hasOpt bool) []byte {
	_, end, _ := parseQuestion(response)

	truncated := bytes.Clone(response[:end])
	truncated[2] |= 0b0000_0010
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
