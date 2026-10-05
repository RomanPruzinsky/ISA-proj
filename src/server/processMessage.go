package server

import (
	"encoding/binary"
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
	var msg dns.Msg
	msg.Unpack(message)

	return makeDroppedResult()
}

// makeDroppedResult: Returns dropped result with no response
func makeDroppedResult() processedMessageResult {
	return processedMessageResult{verdict: verdict.DROPPED}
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
	reply.Id = binary.BigEndian.Uint16(message[:2])
	reply.RecursionDesired = helpers.IsBitSet(m2, 0)
	reply.Opcode = int(m2>>3) & 0b0000_1111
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

	response, err := reply.Pack()
	if err != nil {
		return nil
	}
	return response
}
