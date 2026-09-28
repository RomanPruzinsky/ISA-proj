package qtype

import "github.com/miekg/dns"

const (
	// Soa: mandatory zone record type
	Soa = dns.TypeSOA

	// Ns: mandatory zone record type
	Ns = dns.TypeNS

	// A: mandatory zone record type
	A = dns.TypeA

	// Aaaa: mandatory zone record type
	Aaaa = dns.TypeAAAA

	// Cname: mandatory zone record type, also decides the CNAME chain rule
	Cname = dns.TypeCNAME

	// Mx: mandatory zone record type
	Mx = dns.TypeMX

	// Any: `ANY` MUST return every record set of the name
	Any = dns.TypeANY

	// Axfr: `QTYPE` = `AXFR` or `IXFR` → `invalid`, `REFUSED`
	Axfr = dns.TypeAXFR

	// Ixfr: `QTYPE` = `AXFR` or `IXFR` → `invalid`, `REFUSED`
	Ixfr = dns.TypeIXFR
)
