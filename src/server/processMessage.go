package server

import (
	"net/netip"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"
	"xpruzir00/isa-proj/src/helpers"

	"github.com/miekg/dns"
)

type processedMessageResult struct {
	query    parsedMessage
	response []byte
	verdict  verdict.Verdict
	rcode    rcode.Rcode
}

// processMessage: Runs message processing checks on `message` received from `client`
func processMessage(s *Server, message []byte, client netip.AddrPort) processedMessageResult {
	// 1. shorter than 12 octets → `dropped`
	if len(message) < limits.MIN_MESSAGE_OCTETS {
		return makeDroppedResult()
	}
	q := newParsedMessage(message)

	// 2. `QR` = 1 → `dropped`
	if q.qr {
		return makeDroppedResult()
	}

	// 3. `OPCODE` ≠ `QUERY` → `invalid`, `NOTIMP`
	if q.opcode != limits.OPCODE_QUERY {
		return q.result(verdict.INVALID, rcode.NOT_IMP)
	}

	// 4. `QDCOUNT` ≠ 1 → `invalid`, `FORMERR` (RFC 9619; `QDCOUNT` = 0 by this specification)
	if helpers.Uint16At(message, 4) != 1 {
		return q.result(verdict.INVALID, rcode.FORM_ERR)
	}

	// 5. question does not parse → `invalid`, `FORMERR`
	question, ancountStart, ok := parseQuestion(message)
	if !ok {
		return q.result(verdict.INVALID, rcode.FORM_ERR)
	}
	q.question = question
	q.hasQuestion = true

	// 6. remaining sections cannot be skipped, more than one `OPT` record, or `OPT` outside
	// additional section or with non-root owner → `invalid`, `FORMERR`
	hasOpt, udpSize, ok := validateSectionsAndGetUdpsizeAndOpt(message, ancountStart)
	if !ok {
		return q.result(verdict.INVALID, rcode.FORM_ERR)
	}
	q.hasOpt = hasOpt
	q.udpSize = udpSize

	// 7. `QCLASS` ≠ `IN` (including `ANY`) → `invalid`, `NOTIMP`
	if question.Qclass != limits.CLASS_IN {
		return q.result(verdict.INVALID, rcode.NOT_IMP)
	}

	// 8. `QTYPE` = `AXFR` or `IXFR` → `invalid`, `REFUSED`
	if question.Qtype == uint16(qtype.AXFR) || question.Qtype == uint16(qtype.IXFR) {
		return q.result(verdict.INVALID, rcode.REFUSED)
	}

	// 9. otherwise `local`, `blocked`, or `forwarded`
	searchedName := helpers.LowercasedLastdotless(question.Name)
	if foundZone, found := s.gifnoc.Zones.GetLongest(searchedName); found {
		return buildLocalResult(s, q, foundZone)
	}

	if _, found := s.gifnoc.Blocklist.GetLongest(searchedName); found {
		return q.result(verdict.BLOCKED, rcode.NX_DOMAIN)
	}

	return forwardQuery(s, q)
}

// parseQuestion: Parses question of `message`, returns it with offset after it
func parseQuestion(message []byte) (dns.Question, int, bool) {
	messageLength := len(message)

	position := limits.HEADER_OCTETS
	for position < messageLength && message[position] != 0 {
		if int(message[position]) > limits.MAX_LABEL_OCTETS {
			return dns.Question{}, 0, false
		}
		position += 1 + int(message[position])
	}

	nameEnd := position + 1
	if nameEnd+4 > messageLength {
		return dns.Question{}, 0, false
	}

	name, _, err := dns.UnpackDomainName(message[:nameEnd], limits.HEADER_OCTETS)
	if err != nil {
		return dns.Question{}, 0, false
	}

	question := dns.Question{
		Name:   name,
		Qtype:  helpers.Uint16At(message, nameEnd),
		Qclass: helpers.Uint16At(message, nameEnd+2),
	}
	return question, nameEnd + 4, true
}

// validateSectionsAndGetUdpsizeAndOpt: Validates records after `position` in `message`, returns whether has
// `OPT` and its payload size
func validateSectionsAndGetUdpsizeAndOpt(message []byte, position int) (hasOpt bool, udpSize uint16, ok bool) {
	sections := [3]uint16{
		helpers.Uint16At(message, 6),  // ANSWER
		helpers.Uint16At(message, 8),  // AUTHORITY
		helpers.Uint16At(message, 10), // ADDITIONAL
	}

	for i, count := range sections {
		for range count {
			owner, typeStart, err := dns.UnpackDomainName(message, position)
			if err != nil || typeStart+limits.OWNER_AFTERPARAMS_SIZE > len(message) {
				return false, 0, false
			}
			recordType := helpers.Uint16At(message, typeStart)
			if recordType == dns.TypeOPT {
				if hasOpt || i != limits.ADDITIONAL_SECTION_INDEX || owner != "." {
					return false, 0, false
				}
				hasOpt = true
				udpSize = helpers.Uint16At(message, typeStart+limits.CLASS_OFFSET)
			}

			dataLength := int(helpers.Uint16At(message, typeStart+limits.RDLENGTH_OFFSET))
			position = typeStart + limits.OWNER_AFTERPARAMS_SIZE + dataLength
			if position > len(message) {
				return false, 0, false
			}
		}
	}
	return hasOpt, udpSize, true
}
