package zone

import "xpruzir00/isa-proj/src/consts/qtype"

// recordLine: RR data from loaded line
type recordLine struct {
	owner string
	ttl   uint32
	qType qtype.Type
	rData []string
}

// parsingState: State of zone file being parsed
type parsingState struct {
	zone       *Zone
	lastOwner  string
	defaultTtl *uint32
}
