package limits

import "github.com/miekg/dns"

const (
	// HeaderOctets: size of header
	HeaderOctets = 12

	// MinMessageOctets: shorter than this is `dropped`
	MinMessageOctets = 12

	// MaxNameOctets: name longer than this does not parse
	MaxNameOctets = 255

	// MaxLabelOctets: label length octet 64..191 does not parse
	MaxLabelOctets = 63

	// OPCODE_QUERY: `OPCODE` ≠ `QUERY` → `invalid`, `NOTIMP`
	OPCODE_QUERY = dns.OpcodeQuery

	// CLASS_IN: `QCLASS` ≠ `IN` (including `ANY`) → `invalid`, `NOTIMP`
	CLASS_IN = dns.ClassINET

	// ADDITIONAL_SECTION_INDEX: index of additional section in answer, authority, additional
	ADDITIONAL_SECTION_INDEX = 2

	// RDLENGTH_OFFSET: TYPE 2 + CLASS 2 + TTL 4
	RDLENGTH_OFFSET = 8

	// OWNER_AFTERPARAMS_SIZE: TYPE 2 + CLASS 2 + TTL 4 + RDLENGTH 2
	OWNER_AFTERPARAMS_SIZE = 10

	// HEADER_CONTENTTYPE: Header name CONTENT_TYPE
	HEADER_CONTENTTYPE = "Content-Type"

	// HEADER_ACCEPT: Header name ACCEPT
	HEADER_ACCEPT = "Accept"

	// MEDIATYPE_DNSMESSAGE: Header value app/DNS-MESSAGE
	MEDIATYPE_DNSMESSAGE = "application/dns-message"
)
