package messageCheck

import "github.com/miekg/dns"

const (
	// OpcodeQuery: `OPCODE` ≠ `QUERY` → `invalid`, `NOTIMP`
	OpcodeQuery = dns.OpcodeQuery

	// ClassIn: `QCLASS` ≠ `IN` (including `ANY`) → `invalid`, `NOTIMP`
	ClassIn = dns.ClassINET
)
