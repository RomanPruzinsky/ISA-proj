package blocklist

import (
	"fmt"
	"os"
	"strings"
	"xpruzir00/isa-proj/src/trie"
)

// Load: Parses blocklist files `paths` into trie of blocked names, error is `<file>:<line>: <message>`
func Load(paths []string) (*trie.Node[struct{}], error) {
	blocked := trie.New[struct{}]()

	for _, path := range paths {
		lines, err := loadFile(path)
		if err != nil {
			return nil, err
		}

		for _, lineEntry := range lines {
			line, _, _ := strings.Cut(lineEntry, "#")
			addresses := strings.Fields(line)
			if len(addresses) == 0 {
				continue
			}

		}
	}

	return blocked, nil
}

// loadFile: Reads file `path` and returns its lines
func loadFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s:0: cannot open file", path)
	}

	return strings.Split(string(data), "\n"), nil
}

/*
If the first token contains :, it's an IPv6 address, so skip that token. Continue with the rest of the tokens.
Validate each remaining token as a domain name:
1..127 labels of 1..63 characters each
only letters, digits, - and _
at most 253 characters, not counting one optional trailing dot
Ignore tokens that are only digits and dots (the leading 0.0.0.0), and the hosts header names localhost, localhost.localdomain, local, broadcasthost, ip6-localhost, ip6-loopback, ip6-localnet, ip6-mcastprefix, ip6-allnodes, ip6-allrouters, ip6-allhosts.
Insert each valid name into the trie, lowercased and without a trailing dot.
An invalid token is a start-up error.
*/
