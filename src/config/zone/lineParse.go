package zone

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/consts/print"
	"xpruzir00/isa-proj/src/consts/qtype"
	"xpruzir00/isa-proj/src/helpers"

	"github.com/miekg/dns"
)

/////////////////////////////////////////
/////////////// LINE PARSE //////////////

// parseTtl: Parses `value` as TTL in 0..2147483647
func parseTtl(value string) (uint32, error) {
	number, err := strconv.ParseUint(value, limits.TTL_BASE, limits.TTL_BITS)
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
	return helpers.LowercasedLastdotless(value), nil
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
	parsedType, registered := qtype.StringToType(params[0])
	if !registered {
		return 0, 0, nil, fmt.Errorf("type `%s` non existent", params[0])
	}

	return ttl, parsedType, params[1:], nil
}

// mandatoryTypes: Record types that must parse, others are skipped with warning when they do not
var mandatoryTypes = []qtype.Type{
	qtype.SOA,
	qtype.NS,
	qtype.A,
	qtype.AAAA,
	qtype.CNAME,
	qtype.MX,
}

// addRecord: Stores `record` into `zone`, error if it is bad mandatory record or clashes with zone
func addRecord(zone *Zone, record recordLine) error {
	rr, err := buildRecord(zone, record)
	if err != nil {
		if slices.Contains(mandatoryTypes, record.qType) {
			return err
		}
		print.Err("warning: skipped %s qtype", qtype.TypeToString(record.qType))
	}

	err = checkCname(zone, record)
	if err != nil {
		return err
	}

	err = checkTtl(zone, record)
	if err != nil {
		return err
	}

	if rr == nil {
		keepOwner(zone, record.owner)
		return nil
	}

	if soa, ok := rr.(*dns.SOA); ok {
		if zone.Soa != nil {
			return fmt.Errorf("zone has more than one SOA")
		}
		if record.owner != zone.Apex {
			return fmt.Errorf("SOA owner `%s` must match apex", record.owner)
		}
		zone.Soa = soa
	}

	zone.Records[record.owner] = append(zone.Records[record.owner], rr)
	return nil
}

// buildRecord: Builds RR from `record` using `zone` apex, error if rdata is malformed
func buildRecord(zone *Zone, record recordLine) (dns.RR, error) {
	rdata := strings.Join(record.rData, " ")
	if strings.ContainsAny(rdata, "()") {
		return nil, fmt.Errorf(
			"parentheses in %s record are not supported",
			qtype.TypeToString(record.qType),
		)
	}

	text := fmt.Sprintf(
		"$ORIGIN %s\n%s %d IN %s %s",
		helpers.AddTrailingDot(zone.Apex),
		helpers.AddTrailingDot(record.owner),
		record.ttl,
		qtype.TypeToString(record.qType),
		rdata,
	)
	rr, err := dns.NewRR(text)
	if err != nil {
		return nil, fmt.Errorf("invalid %s record: %s", qtype.TypeToString(record.qType), err)
	}

	if _, ok := rr.(*dns.SOA); ok {
		if len(record.rData) != 7 {
			return nil, fmt.Errorf("SOA needs 7 fields")
		}
		for _, counter := range record.rData[2:6] {
			_, err := strconv.ParseUint(counter, limits.TTL_BASE, limits.SOA_COUNTER_BITS)
			if err != nil {
				return nil, fmt.Errorf("SOA counter `%s` is not valid", counter)
			}
		}
		_, err := parseTtl(record.rData[6])
		if err != nil {
			return nil, fmt.Errorf("SOA minimum: %s", err)
		}
	}
	return rr, nil
}

// checkCname: Error if `record` would make CNAME share its owner with another record
func checkCname(zone *Zone, record recordLine) error {
	existing, alreadyExists := zone.Records[record.owner]
	if record.qType == qtype.CNAME && alreadyExists {
		return fmt.Errorf("CNAME owner `%s` has other records", record.owner)
	}

	for _, other := range existing {
		if qtype.Type(other.Header().Rrtype) == qtype.CNAME {
			return fmt.Errorf("CNAME owner `%s` has other records", record.owner)
		}
	}
	return nil
}

// checkTtl: Error if `record` has other TTL than records of same type at its owner
func checkTtl(zone *Zone, record recordLine) error {
	for _, other := range zone.Records[record.owner] {
		sameType := qtype.Type(other.Header().Rrtype) == record.qType
		if sameType && other.Header().Ttl != record.ttl {
			return fmt.Errorf(
				"%s records of `%s` have different TTLs",
				qtype.TypeToString(record.qType),
				record.owner,
			)
		}
	}
	return nil
}

// keepOwner: Makes `owner` exist in `zone` without adding any record
func keepOwner(zone *Zone, owner string) {
	if _, owned := zone.Records[owner]; !owned {
		zone.Records[owner] = nil
	}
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
