package server

import (
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"

	"github.com/miekg/dns"
)

/////////////////////////////////////////
//////////////// RESULTS ////////////////

// makeDroppedResult: Returns dropped result with no response
func makeDroppedResult() processedMessageResult {
	return processedMessageResult{verdict: verdict.DROPPED}
}

// result: Returns result based on params + `q`
func (q parsedMessage) result(tridrev verdict.Verdict, rc rcode.Rcode) processedMessageResult {
	return q.resultFromReply(q.reply(rc), tridrev)
}

// resultFromReply: Returns result of `q` with packed `reply` and `tridrev`
func (q parsedMessage) resultFromReply(reply dns.Msg, tridrev verdict.Verdict) processedMessageResult {
	response, err := reply.Pack()
	if err != nil {
		response = nil
	}

	return processedMessageResult{
		query:    q,
		response: response,
		verdict:  tridrev,
		rcode:    rcode.Rcode(reply.Rcode),
	}
}

//////////////// RESULTS ////////////////
/////////////////////////////////////////
///////////////// BUILD /////////////////

// reply: Builds reply to `q` with `rc`
func (q parsedMessage) reply(rc rcode.Rcode) dns.Msg {
	var reply dns.Msg
	reply.Id = q.id
	reply.RecursionDesired = q.rd
	reply.Opcode = q.opcode
	reply.CheckingDisabled = q.cd
	reply.Response = true
	reply.RecursionAvailable = true
	reply.Rcode = int(rc)

	if q.hasQuestion {
		reply.Question = []dns.Question{q.question}
	}
	if q.hasOpt {
		reply.SetEdns0(limits.EDNS_MAX_PAYLOAD, false)
	}
	return reply
}

///////////////// BUILD /////////////////
/////////////////////////////////////////
