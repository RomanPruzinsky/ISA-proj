package zone

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/helpers"

	"github.com/miekg/dns"
)

/////////////////////////////////////////
/////////////// LINE PARSE //////////////

// parseTtl: Parses `value` as TTL in 0..2147483647
func parseTtl(value string) (uint32, error) {
	number, err := strconv.ParseUint(value, limits.TtlBase, limits.TtlBits)
	if err != nil {
		return 0, fmt.Errorf("invalid TTL `%s`", value)
	}
	return uint32(number), nil
}

// parseAbsoluteName: Parses `value` as absolute name, returns it lowercase without trailing dot
func parseAbsoluteName(value string) (string, error) {
	if !strings.HasSuffix(value, ".") {
		return "", fmt.Errorf("name `%s` is not absolute", value)
	}
	return strings.ToLower(helpers.RemoveTrailingDot(value)), nil
}

// parseTtlTypeRdata: Parses TTL TYPE RDATA from `params`
func parseTtlTypeRdata(params []string, defaultTtl *uint32) (uint32, qtype.Type, []string, error) {
	var ttl uint32
	if len(params) > 0 && helpers.IsDigitsOnly(params[0]) {
		parsed, err := parseTtl(params[0])
		if err != nil {
			return 0, 0, nil, err
		}
		ttl = parsed
		params = params[1:]
	} else if defaultTtl != nil {
		ttl = *defaultTtl
	} else {
		return 0, 0, nil, fmt.Errorf("record no TTL und no $TTL is set")
	}

	if len(params) > 0 && strings.EqualFold(params[0], "IN") {
		params = params[1:]
	}

	if len(params) == 0 {
		return 0, 0, nil, fmt.Errorf("record no type")
	}
	parsedType, registered := dns.StringToType[strings.ToUpper(params[0])]
	if !registered {
		return 0, 0, nil, fmt.Errorf("type `%s` non existent", params[0])
	}

	return ttl, qtype.Type(parsedType), params[1:], nil
}

// addRecord: Builds RR from `record` and stores it into `zone`, error if it has bad rdata or SOA clash
func addRecord(zone *Zone, record recordLine) error {
	text := fmt.Sprintf(
		"$ORIGIN %s\n%s %d IN %s %s",
		helpers.AddTrailingDot(zone.Apex),
		helpers.AddTrailingDot(record.owner),
		record.ttl,
		record.qType,
		strings.Join(record.rData, " "),
	)
	rr, err := dns.NewRR(text)
	if err != nil {
		return fmt.Errorf("invalid %s record: %s", record.qType, err)
	}

	if soa, ok := rr.(*dns.SOA); ok {
		if zone.Soa != nil {
			return fmt.Errorf("zone has more than one SOA")
		}
		if record.owner != zone.Apex {
			return fmt.Errorf("SOA owner `%s` must match apEX", record.owner)
		}
		zone.Soa = soa
	}

	zone.Records[record.owner] = append(zone.Records[record.owner], rr)
	return nil
}

// lineStartsEmpty: Returns line with trimmed starting whitespaces and whether it trimmed something
func lineStartsEmpty(line string) (string, bool) {
	if unicode.IsSpace(rune(line[0])) {
		return strings.TrimLeftFunc(line, unicode.IsSpace), true
	}
	return line, false
}

// isWhitespaceOnly: Whether `line` contains only whitespaces
func isWhitespaceOnly(line string) bool {
	return strings.TrimSpace(line) == ""
}

/////////////// LINE PARSE //////////////
/////////////////////////////////////////
