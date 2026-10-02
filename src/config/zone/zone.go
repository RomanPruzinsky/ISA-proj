package zone

import (
	"fmt"
	"strings"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/helpers"
	"xpruzir00/isa-proj/src/trie"

	"github.com/miekg/dns"
)

/////////////////////////////////////////
//////////////// TYPES //////////////////

// Zone: Parsed zone file
type Zone struct {
	Apex    string
	Soa     *dns.SOA
	Records map[string][]dns.RR
}

//////////////// TYPES //////////////////
/////////////////////////////////////////
///////////////// MAIN //////////////////

// Load: Parses zone files `paths` into trie of zones by apex
func Load(allPaths []string) (*trie.Node[Zone], error) {
	zoned := trie.New[Zone]()

	for _, path := range allPaths {
		lines, err := helpers.LoadFile(path)
		if err != nil {
			return nil, err
		}

		state := &parsingState{zone: &Zone{Records: make(map[string][]dns.RR)}}

		for i, lineEntry := range lines {
			line := helpers.RemoveComment(lineEntry, ";")
			if isWhitespaceOnly(line) {
				continue
			}
			line, startsEmpty := lineStartsEmpty(line)

			err := state.parseLine(strings.Fields(line), startsEmpty)
			if err != nil {
				return nil, helpers.BuildErrorMessage(path, i+1, err.Error())
			}
		}
	}

	return zoned, nil
}

// parseLine: Parses non-empty line `params` into `p.zone`
func (p *parsingState) parseLine(params []string, startsEmpty bool) error {
	switch params[0] {
	case "$ORIGIN":
		if len(params) != 2 {
			return fmt.Errorf("$ORIGIN needs one value")
		}
		if p.zone.Apex != "" {
			return fmt.Errorf("$ORIGIN is already set")
		}
		origin, err := parseAbsoluteName(params[1])
		if err != nil {
			return err
		}
		p.zone.Apex = origin
	case "$TTL":
		if len(params) != 2 {
			return fmt.Errorf("$TTL needs one value")
		}
		ttl, err := parseTtl(params[1])
		if err != nil {
			return err
		}
		p.defaultTtl = &ttl
	default:
		return p.parseRecord(params, startsEmpty)
	}
	return nil
}

// parseRecord: Parses record line `params` into `p.zone`
func (p *parsingState) parseRecord(params []string, startsEmpty bool) error {
	var ownerString string
	if startsEmpty {
		if p.lastOwner == "" {
			return fmt.Errorf("first record has no owner")
		}
		ownerString = p.lastOwner
	} else {
		ownerString = params[0]
		params = params[1:]
	}

	ttl, qType, rData, err := parseTtlTypeRdata(params, p.defaultTtl)
	if err != nil {
		return err
	}

	owner, err := p.resolveRecordOwner(ownerString, qType)
	if err != nil {
		return err
	}

	p.lastOwner = ownerString
	return addRecord(p.zone, recordLine{owner: owner, ttl: ttl, qType: qType, rData: rData})
}

// resolveRecordOwner: Returns full owner of record, first record without $ORIGIN sets zone apex
func (p *parsingState) resolveRecordOwner(ownerString string, qType qtype.Type) (string, error) {
	if p.zone.Apex == "" {
		if qType != qtype.SOA {
			return "", fmt.Errorf("no SOA + no ORIGIN")
		}
		apex, err := parseAbsoluteName(ownerString)
		if err != nil {
			return "", err
		}
		p.zone.Apex = apex
	}

	owner := resolveOwner(ownerString, p.zone.Apex)
	if !isInZone(owner, p.zone.Apex) {
		return "", fmt.Errorf("owner `%s` is zone outsider", owner)
	}
	return owner, nil
}

///////////////// MAIN //////////////////
/////////////////////////////////////////
/////////////// VALIDATION //////////////

// validateZone: Checks `zone` has one SOA at apex, equal TTLs per owner and type, no CNAME clash
func validateZone(zone *Zone) error {
	panic("not implemented") //TODO: this
}

/////////////// VALIDATION //////////////
/////////////////////////////////////////
