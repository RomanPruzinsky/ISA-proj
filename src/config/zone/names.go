package zone

import (
	"strings"
	"xpruzir00/isa-proj/src/helpers"
)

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
