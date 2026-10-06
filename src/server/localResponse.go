package server

import (
	"slices"
	"xpruzir00/isa-proj/src/config/zone"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/consts/rcode"
	"xpruzir00/isa-proj/src/consts/verdict"
	"xpruzir00/isa-proj/src/helpers"

	"github.com/miekg/dns"
)

// buildLocalResult: Answers `question` from `foundZone`
func buildLocalResult(
	s *Server,
	message []byte,
	question dns.Question,
	hasOpt bool,
	foundZone zone.Zone,
) processedMessageResult {
	searchedName := helpers.LowercasedLastdotless(question.Name)
	currentZone := foundZone
	var answers []dns.RR
	var visited []string

	foundFinalDestination := true
	qtypeIsAny := question.Qtype == uint16(qtype.ANY)
	qtypeIsCname := question.Qtype == uint16(qtype.CNAME)

	if !qtypeIsCname && !qtypeIsAny {
		for hop := range limits.MAX_CNAME_HOPS + 1 {
			cname := findCname(currentZone.Records[searchedName])
			if cname == nil {
				break
			}
			if hop == limits.MAX_CNAME_HOPS {
				foundFinalDestination = false
				break
			}

			answers = append(answers, cname)
			visited = append(visited, searchedName)

			target := helpers.LowercasedLastdotless(cname.Target)
			nextZone, foundTargetZone := s.gifnoc.Zones.GetLongest(target)
			if slices.Contains(visited, target) || !foundTargetZone {
				foundFinalDestination = false
				break
			}

			searchedName = target
			currentZone = nextZone
		}
	}

	foundAnswer := false
	for _, record := range currentZone.Records[searchedName] {
		if qtypeIsAny || record.Header().Rrtype == question.Qtype {
			foundAnswer = true
			answers = append(answers, record)
		}
	}

	rc := rcode.NO_ERROR
	var authority []dns.RR
	if foundFinalDestination && !foundAnswer {
		if !currentZone.Exists(searchedName) {
			rc = rcode.NX_DOMAIN
		}

		soa := *currentZone.Soa
		soa.Hdr.Ttl = min(soa.Hdr.Ttl, soa.Minttl)
		authority = append(authority, &soa)
	}

	reply := buildReply(message, rc, question, true, hasOpt)
	reply.Authoritative = true
	reply.Answer = answers
	reply.Ns = authority

	return makeResultFromReply(reply, verdict.LOCAL, rc, question, true)
}

// findCname: Returns first CNAME of `records`, nil if there is none
func findCname(records []dns.RR) *dns.CNAME {
	for _, record := range records {
		if cname, ok := record.(*dns.CNAME); ok {
			return cname
		}
	}
	return nil
}
