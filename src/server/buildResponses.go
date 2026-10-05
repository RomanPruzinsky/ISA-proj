package server

import (
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"
	"xpruzir00/isa-proj/src/helpers"

	"github.com/miekg/dns"
)

/////////////////////////////////////////
//////////////// RESULTS ////////////////

// makeDroppedResult: Returns dropped result with no response
func makeDroppedResult() processedMessageResult {
	return processedMessageResult{verdict: verdict.DROPPED}
}

// makeUnparsedResult: Returns invalid result with `rc` for `message` rejected
func makeUnparsedResult(message []byte, rc rcode.Rcode) processedMessageResult {
	return makeResult(message, verdict.INVALID, rc, dns.Question{}, false, false)
}

// makeInvalidResult: Returns invalid result with `rc` for parsed `question`
func makeInvalidResult(
	message []byte,
	rc rcode.Rcode,
	question dns.Question,
	hasOpt bool,
) processedMessageResult {
	return makeResult(message, verdict.INVALID, rc, question, true, hasOpt)
}

// makeParsedResult: Returns result with `tridrev` and `rc` for parsed `question`
func makeParsedResult(
	message []byte,
	tridrev verdict.Verdict,
	rc rcode.Rcode,
	question dns.Question,
	hasOpt bool,
) processedMessageResult {
	return makeResult(message, tridrev, rc, question, true, hasOpt)
}

//////////////// RESULTS ////////////////
/////////////////////////////////////////
///////////////// BUILD /////////////////

// makeResult: Returns result with `tridrev` and `rc`, `question` is used only if `parsed`
func makeResult(
	message []byte,
	tridrev verdict.Verdict,
	rc rcode.Rcode,
	question dns.Question,
	parsed bool,
	hasOpt bool,
) processedMessageResult {
	result := processedMessageResult{
		response: buildResponse(message, rc, question, parsed, hasOpt),
		parsed:   parsed,
		verdict:  tridrev,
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

///////////////// BUILD /////////////////
/////////////////////////////////////////
