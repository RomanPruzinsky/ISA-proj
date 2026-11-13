package limits

import "github.com/miekg/dns"

const (
	// HEADER_OCTETS: size of header
	HEADER_OCTETS = 12

	// MIN_MESSAGE_OCTETS: shorter than this is `dropped`
	MIN_MESSAGE_OCTETS = 12

	// MAX_MESSAGE_OCTETS: longest valid DNS message, also size of UDP read buffer
	MAX_MESSAGE_OCTETS = 65535

	// MAX_LABEL_OCTETS: label length octet 64..191 does not parse
	MAX_LABEL_OCTETS = 63

	// OPCODE_QUERY: `OPCODE` ≠ `QUERY` → `invalid`, `NOTIMP`
	OPCODE_QUERY = dns.OpcodeQuery

	// OPCODE_MASK: 4 OPCODE bits of header octet 2 after shift
	OPCODE_MASK = 0b1111

	// RCODE_MASK: 4 RCODE bits of header octet 3
	RCODE_MASK = 0b1111

	// CLASS_IN: `QCLASS` ≠ `IN` (including `ANY`) → `invalid`, `NOTIMP`
	CLASS_IN = dns.ClassINET

	// ADDITIONAL_SECTION_INDEX: index of additional section in answer, authority, additional
	ADDITIONAL_SECTION_INDEX = 2

	// CLASS_OFFSET: TYPE 2, for `OPT` holds client's UDP payload size
	CLASS_OFFSET = 2

	// RDLENGTH_OFFSET: TYPE 2 + CLASS 2 + TTL 4
	RDLENGTH_OFFSET = 8

	// OWNER_AFTERPARAMS_SIZE: TYPE 2 + CLASS 2 + TTL 4 + RDLENGTH 2
	OWNER_AFTERPARAMS_SIZE = 10

	// MAX_CNAME_HOPS: Local CNAME chain is followed at most this many times
	MAX_CNAME_HOPS = 8

	// HEADER_CONTENTTYPE: Header name CONTENT_TYPE
	HEADER_CONTENTTYPE = "Content-Type"

	// HEADER_ACCEPT: Header name ACCEPT
	HEADER_ACCEPT = "Accept"

	// MEDIATYPE_DNSMESSAGE: Header value app/DNS-MESSAGE
	MEDIATYPE_DNSMESSAGE = "application/dns-message"

	// HTTP_STATUS_SUCCESS_MIN: Start range of allowed codes
	HTTP_STATUS_SUCCESS_MIN = 200

	// HTTP_STATUS_SUCCESS_MAX: End range of allowed codes
	HTTP_STATUS_SUCCESS_MAX = 299
)
