package qtype

import "github.com/miekg/dns"

// Type: QTYPE
type Type uint16

const (
	// Soa: mandatory zone record type
	Soa Type = Type(dns.TypeSOA)

	// Ns: mandatory zone record type
	Ns Type = Type(dns.TypeNS)

	// A: mandatory zone record type
	A Type = Type(dns.TypeA)

	// Aaaa: mandatory zone record type
	Aaaa Type = Type(dns.TypeAAAA)

	// Cname: mandatory zone record type, also decides the CNAME chain rule
	Cname Type = Type(dns.TypeCNAME)

	// Mx: mandatory zone record type
	Mx Type = Type(dns.TypeMX)

	// Any: `ANY` MUST return every record set of the name
	Any Type = Type(dns.TypeANY)

	// Axfr: `QTYPE` = `AXFR` or `IXFR` → `invalid`, `REFUSED`
	Axfr Type = Type(dns.TypeAXFR)

	// Ixfr: `QTYPE` = `AXFR` or `IXFR` → `invalid`, `REFUSED`
	Ixfr Type = Type(dns.TypeIXFR)
)
