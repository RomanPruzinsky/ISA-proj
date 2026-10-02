package zone

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"xpruzir00/isa-proj/src/consts/limits"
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

// recordLine: RR line from file
type recordLine struct {
	owner string
	ttl   uint32
	typ   qtype.Type
	rdata []string
}

//////////////// TYPES //////////////////
/////////////////////////////////////////
///////////////// MAIN //////////////////

// Load: Parses zone files `paths` into trie of zones by apex, error is `<file>:<line>: <message>`
func Load(allPaths []string) (*trie.Node[Zone], error) {
	zoned := trie.New[Zone]()

	for _, path := range allPaths {
		lines, err := helpers.LoadFile(path)
		if err != nil {
			return nil, err
		}

		var lastTtl *uint32
		lastOwner := ""
		zone := &Zone{
			Records: make(map[string][]dns.RR),
		}

		for i, lineEntry := range lines {
			line := helpers.RemoveComment(lineEntry, ";")
			if isWhitespaceOnly(line) {
				continue
			}
			line, startsEmpty := lineStartsEmpty(line)

			params := strings.Fields(line)
			switch params[0] {
			case "$ORIGIN":
				if len(params) != 2 {
					return nil, helpers.BuildErrorMessage(path, i+1, "$ORIGIN needs one value")
				}
				if zone.Apex != "" {
					return nil, helpers.BuildErrorMessage(path, i+1, "$ORIGIN is already set")
				}
				origin, err := parseOrigin(params[1])
				if err != nil {
					return nil, helpers.BuildErrorMessage(path, i+1, err.Error())
				}
				zone.Apex = origin
			case "$TTL":
				if len(params) != 2 {
					return nil, helpers.BuildErrorMessage(path, i+1, "$TTL needs one value")
				}
				ttl, err := parseTtl(params[1])
				if err != nil {
					return nil, helpers.BuildErrorMessage(path, i+1, err.Error())
				}
				lastTtl = &ttl
			default:
			}
		}
	}

	return zoned, nil
}

///////////////// MAIN //////////////////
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

// parseOrigin: Parses `value` as absolute name, returns it lowercase without trailing dot
func parseOrigin(value string) (string, error) {
	if !strings.HasSuffix(value, ".") {
		return "", fmt.Errorf("origin `%s` is not absolute", value)
	}
	return strings.ToLower(helpers.RemoveTrailingDot(value)), nil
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
//////////////// NAMES //////////////////

// resolveName: Returns lowercased finalized owner
func resolveOwner(name string, origin string) string {
	if name == "@" {
		return origin
	}
	if strings.HasSuffix(name, ".") {
		return strings.ToLower(helpers.RemoveTrailingDot(name))
	}
	return strings.ToLower(name) + helpers.DotPlus(origin)
}

// isInZone: Whether `apex` covers `name`
func isInZone(name string, apex string) bool {
	return strings.HasSuffix(name, helpers.DotPlus(apex)) || name == apex
}

// Exists: Whether `name` or its children owns record
func (z *Zone) Exists(name string) bool {
	for owner := range z.Records {
		if isInZone(owner, name) {
			return true
		}
	}
	return false
}

//////////////// NAMES //////////////////
/////////////////////////////////////////
/////////////// VALIDATION //////////////

// validateZone: Checks `zone` has one SOA at apex, equal TTLs per owner and type, no CNAME clash
func validateZone(zone *Zone) error {
	panic("not implemented") //TODO: this
}

/////////////// VALIDATION //////////////
/////////////////////////////////////////
