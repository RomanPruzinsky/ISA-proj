package qtype

import (
	"strconv"
	"strings"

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

func TypeToString(t Type) string {
	for _, registered := range ianaNames {
		if registered.value == t {
			return registered.name
		}
	}
	return "TYPE" + strconv.Itoa(int(t))
}

func StringToType(name string) (Type, bool) {
	for _, registered := range ianaNames {
		if strings.EqualFold(registered.name, name) {
			return registered.value, true
		}
	}
	return 0, false
}
