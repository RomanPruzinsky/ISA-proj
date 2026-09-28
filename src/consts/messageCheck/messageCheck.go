package messageCheck

import "github.com/miekg/dns"

const (
	// OPCODE_QUERY: `OPCODE` ≠ `QUERY` → `invalid`, `NOTIMP`
	OPCODE_QUERY = dns.OpcodeQuery

	// CLASS_IN: `QCLASS` ≠ `IN` (including `ANY`) → `invalid`, `NOTIMP`
	CLASS_IN = dns.ClassINET
)
