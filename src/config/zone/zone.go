package zone

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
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
			if !utf8.ValidString(lineEntry) {
				return nil, helpers.BuildErrorMessage(path, i+1, "line is not valid UTF-8")
			}
			line := helpers.RemoveComment(lineEntry, ";")
			params := strings.Fields(line)
			if len(params) == 0 {
				continue
			}
			startsEmpty := unicode.IsSpace(rune(line[0]))

			err := state.parseLine(params, startsEmpty)
			if err != nil {
				return nil, helpers.BuildErrorMessage(path, i+1, err.Error())
			}
		}

		apex := state.zone.Apex
		if state.zone.Soa == nil {
			return nil, helpers.BuildErrorMessage(path, 0, "zone has no SOA")
		}
		if loaded, found := zoned.GetLongest(apex); found && loaded.Apex == apex {
			return nil, helpers.BuildErrorMessage(path, 0, fmt.Sprintf("zone `%s` is already loaded", apex))
		}
		zoned.Insert(apex, *state.zone)
	}

	return zoned, nil
}

// parseLine: Parses non-empty line `params` into `p.zone`
func (p *parsingState) parseLine(params []string, startsEmpty bool) error {
	switch strings.ToUpper(params[0]) {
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

///////////////// MAIN //////////////////
/////////////////////////////////////////
///////////////// PART //////////////////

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

///////////////// PART //////////////////
/////////////////////////////////////////
