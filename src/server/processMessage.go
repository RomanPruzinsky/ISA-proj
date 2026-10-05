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

// processedMessageResult: `response` is nil when nothing is sent, `qname` + `qtype` need `parsed`
type processedMessageResult struct {
	response []byte
	parsed   bool
	verdict  verdict.Verdict
	rcode    rcode.Rcode
	qname    string
	qtype    qtype.Type
}

// processMessage: Runs message processing checks on `message` received from `client`
func processMessage(s *Server, message []byte, client netip.AddrPort) processedMessageResult {
	// 1. shorter than 12 octets → `dropped`
	if len(message) < limits.MinMessageOctets {
		return makeDroppedResult()
	}

	// 2. `QR` = 1 → `dropped`
	m2 := message[2]
	if helpers.IsBitSet(m2, 7) {
		return makeDroppedResult()
	}

	// 3. `OPCODE` ≠ `QUERY` → `invalid`, `NOTIMP`
	if helpers.GetOpcode(m2) != limits.OPCODE_QUERY {
		return makeUnparsedResult(message, rcode.NOT_IMP)
	}

	// 4. `QDCOUNT` ≠ 1 → `invalid`, `FORMERR` (RFC 9619; `QDCOUNT` = 0 by this specification)
	if helpers.Uint16At(message, 4) != 1 {
		return makeUnparsedResult(message, rcode.FORM_ERR)
	}

	// 5. the question does not parse → `invalid`, `FORMERR`
	question, ancountStart, ok := parseQuestion(message)
	if !ok {
		return makeUnparsedResult(message, rcode.FORM_ERR)
	}

	// 6. the remaining sections cannot be skipped, more than one `OPT` record, or an `OPT` outside
	// the additional section or with a non-root owner → `invalid`, `FORMERR`
	hasOpt, ok := validateSectionsAndGetOpt(message, ancountStart)
	if !ok {
		return makeInvalidResult(message, rcode.FORM_ERR, question, true, false)
	}

	// 7. `QCLASS` ≠ `IN` (including `ANY`) → `invalid`, `NOTIMP`
	if question.Qclass != limits.CLASS_IN {
		return makeInvalidResult(message, rcode.NOT_IMP, question, true, hasOpt)
	}

	// 8. `QTYPE` = `AXFR` or `IXFR` → `invalid`, `REFUSED`
	if question.Qtype == uint16(qtype.AXFR) || question.Qtype == uint16(qtype.IXFR) {
		return makeInvalidResult(message, rcode.REFUSED, question, true, hasOpt)
	}

	// 9. otherwise `local`, `blocked`, or `forwarded`
	decideRouting(s.gifnoc, question.Name)
	// TODO: routing (local / blocked / forwarded)
	return makeDroppedResult()
}

// parseQuestion: Parses question of `message`, returns it with offset after it
func parseQuestion(message []byte) (dns.Question, int, bool) {
	messageLength := len(message)

	position := limits.HeaderOctets
	for position < messageLength && message[position] != 0 {
		if int(message[position]) > limits.MaxLabelOctets {
			return dns.Question{}, 0, false
		}
		position += 1 + int(message[position])
	}

	nameEnd := position + 1
	name, _, err := dns.UnpackDomainName(message[:nameEnd], limits.HeaderOctets)
	if err != nil || nameEnd+4 > messageLength {
		return dns.Question{}, 0, false
	}

	question := dns.Question{
		Name:   name,
		Qtype:  helpers.Uint16At(message, nameEnd),
		Qclass: helpers.Uint16At(message, nameEnd+2),
	}
	return question, nameEnd + 4, true
}

// validateSectionsAndGetOpt: Validates records after `position` in `message`, returns whether has `OPT`
func validateSectionsAndGetOpt(message []byte, position int) (hasOpt bool, ok bool) {
	sections := [3]uint16{
		helpers.Uint16At(message, 6),  // ANSWER
		helpers.Uint16At(message, 8),  // AUTHORITY
		helpers.Uint16At(message, 10), // ADDITIONAL
	}

	for i, count := range sections {
		for range count {
			owner, typeStart, err := dns.UnpackDomainName(message, position)
			if err != nil || typeStart+limits.OWNER_AFTERPARAMS_SIZE > len(message) {
				return false, false
			}
			recordType := helpers.Uint16At(message, typeStart)
			if recordType == dns.TypeOPT {
				if hasOpt || i != limits.ADDITIONAL_SECTION_INDEX || owner != "." {
					return false, false
				}
				hasOpt = true
			}

			dataLength := int(helpers.Uint16At(message, typeStart+limits.RDLENGTH_OFFSET))
			position = typeStart + limits.OWNER_AFTERPARAMS_SIZE + dataLength
			if position > len(message) {
				return false, false
			}
		}
	}
	return hasOpt, true
}

// makeDroppedResult: Returns dropped result with no response
func makeDroppedResult() processedMessageResult {
	return processedMessageResult{verdict: verdict.DROPPED}
}

// makeUnparsedResult: Returns invalid result with `rc` for `message` rejected
func makeUnparsedResult(message []byte, rc rcode.Rcode) processedMessageResult {
	return makeInvalidResult(message, rc, dns.Question{}, false, false)
}

// makeInvalidResult: Returns invalid result, `question` is used only if `parsed`
func makeInvalidResult(
	message []byte,
	rc rcode.Rcode,
	question dns.Question,
	parsed bool,
	hasOpt bool,
) processedMessageResult {
	result := processedMessageResult{
		response: buildResponse(message, rc, question, parsed, hasOpt),
		parsed:   parsed,
		verdict:  verdict.INVALID,
		rcode:    rc,
	}
	if parsed {
		result.qname = question.Name
		result.qtype = qtype.Type(question.Qtype)
	}
	return result
}

// buildResponse: Builds response to `message` with `rc`, `question` if `parsed`, bare OPT if `hasOpt`
func buildResponse(
	message []byte,
	rc rcode.Rcode,
	question dns.Question,
	parsed bool,
	hasOpt bool,
) []byte {
	m2 := message[2]
	m3 := message[3]

	var reply dns.Msg
	reply.Id = helpers.Uint16At(message, 0)
	reply.RecursionDesired = helpers.IsBitSet(m2, 0)
	reply.Opcode = helpers.GetOpcode(m2)
	reply.CheckingDisabled = helpers.IsBitSet(m3, 4)
	reply.Response = true
	reply.RecursionAvailable = true
	reply.Rcode = int(rc)

	if parsed {
		reply.Question = []dns.Question{question}
	}
	if hasOpt {
		reply.SetEdns0(limits.EdnsMaxPayload, false)
	}

	reply.Compress = false
	response, err := reply.Pack()
	if err != nil {
		return nil
	}
	return response
}
