package blocklist

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"xpruzir00/isa-proj/src/config/zone"
	"xpruzir00/isa-proj/src/consts/limits"
	"xpruzir00/isa-proj/src/trie"
)

/////////////////////////////////////////
///////////////// MAIN //////////////////

// Load: Parses blocklist files `paths` into trie of blocked names, error is `<file>:<line>: <message>`
func Load(paths []string, zones *trie.Node[zone.Zone]) (*trie.Node[struct{}], error) {
	blocked := trie.New[struct{}]()

	for _, path := range paths {
		lines, err := loadFile(path)
		if err != nil {
			return nil, err
		}

		for i, lineEntry := range lines {
			line, _, _ := strings.Cut(lineEntry, "#")
			addresses := strings.Fields(line)
			if len(addresses) == 0 {
				continue
			}

			if strings.Contains(addresses[0], ":") {
				addresses = addresses[1:]
			}

			for _, address := range addresses {
				name := strings.ToLower(strings.TrimSuffix(address, "."))
				if !isValidName(name) {
					return nil, buildErrorMessage(path, i+1, fmt.Sprintf("invalid name %q", address))
				}
				if isDigitsAndDotsOnlyOrLocalhost(name) {
					continue
				}

				if _, found := zones.GetLongest(name); found {
					continue
				}

				blocked.Insert(name, struct{}{})
			}
		}
	}

	return blocked, nil
}

///////////////// MAIN //////////////////
/////////////////////////////////////////
/////////////// FILE LOAD ///////////////

// loadFile: Reads file `path` and returns its lines
func loadFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, buildErrorMessage(path, 0, "cannot open file")
	}

	return strings.Split(string(data), "\n"), nil
}

/////////////// FILE LOAD ///////////////
/////////////////////////////////////////
//////////// NAME VALIDATION ////////////

/**
 * - 1-63 times: letters, digits, _, -
 * - 0+ times: (
 * - - dot
 * - - 1-63 times: letters, digits, _, -
 * - )
 */
var nameRegex = regexp.MustCompile(`^[A-Za-z0-9_-]{1,63}(\.[A-Za-z0-9_-]{1,63})*$`)

// isValidName: Whether `name` without trailing dot is labels of 1..63 letters, digits, `-` or `_`, max 253 chars
func isValidName(name string) bool {
	return len(name) <= limits.BlockListEntryMaxLen && nameRegex.MatchString(name)
}

var digitsAndDotsRegex = regexp.MustCompile(`^[0-9.]+$`)

var hostsHeaderNames = []string{
	"localhost",
	"localhost.localdomain",
	"local",
	"broadcasthost",
	"ip6-localhost",
	"ip6-loopback",
	"ip6-localnet",
	"ip6-mcastprefix",
	"ip6-allnodes",
	"ip6-allrouters",
	"ip6-allhosts",
}

// isDigitsAndDotsOnlyOrLocalhost: Whether `name` is only digits and dots or hosts(5)
func isDigitsAndDotsOnlyOrLocalhost(name string) bool {
	return slices.Contains(hostsHeaderNames, name) || digitsAndDotsRegex.MatchString(name)
}

//////////// NAME VALIDATION ////////////
/////////////////////////////////////////
///////////////// ERROR /////////////////

// buildErrorMessage: Creates error `<file>:<line>: <message>`
func buildErrorMessage(file string, line int, message string) error {
	return fmt.Errorf("%s:%d: %s", file, line, message)
}

///////////////// ERROR /////////////////
/////////////////////////////////////////
