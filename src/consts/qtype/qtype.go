package qtype

import (
	"strconv"

	"github.com/miekg/dns"
)

// Type: QTYPE
type Type uint16

const (
	// SOA: mandatory zone record type
	SOA Type = Type(dns.TypeSOA)

	// NS: mandatory zone record type
	NS Type = Type(dns.TypeNS)

	// A: mandatory zone record type
	A Type = Type(dns.TypeA)

	// AAAA: mandatory zone record type
	AAAA Type = Type(dns.TypeAAAA)

	// CNAME: mandatory zone record type, also decides CNAME chain rule
	CNAME Type = Type(dns.TypeCNAME)

	// MX: mandatory zone record type
	MX Type = Type(dns.TypeMX)

	// ANY: `ANY` MUST return every record set of name
	ANY Type = Type(dns.TypeANY)

	// AXFR: `QTYPE` = `AXFR` or `IXFR` → `invalid`, `REFUSED`
	AXFR Type = Type(dns.TypeAXFR)

	// IXFR: `QTYPE` = `AXFR` or `IXFR` → `invalid`, `REFUSED`
	IXFR Type = Type(dns.TypeIXFR)
)

// String: Returns IANA mnemonic of `t`, for example `A`, or `TYPE<n>` if it has none
func (t Type) String() string {
	name, registered := dns.TypeToString[uint16(t)]
	if !registered || t == Type(dns.TypeNone) || t == Type(dns.TypeReserved) {
		return "TYPE" + strconv.Itoa(int(t))
	}
	return name
}
