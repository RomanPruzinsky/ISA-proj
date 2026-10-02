package helpers

import "strings"

/////////////////////////////////////////
///////////////// TEXT //////////////////

// RemoveComment: Returns `line` before first `commentMarker`
func RemoveComment(line string, commentMarker string) string {
	before, _, _ := strings.Cut(line, commentMarker)
	return before
}

// RemoveTrailingDot: Returns `name` without trailing dot
func RemoveTrailingDot(name string) string {
	return strings.TrimSuffix(name, ".")
}

// AddTrailingDot: Returns `name` with trailing dot
func AddTrailingDot(name string) string {
	if strings.HasSuffix(name, ".") {
		return name
	}
	return name + "."
}

// DotPlus: Returns "." + `name`
func DotPlus(name string) string {
	return "." + name
}

///////////////// TEXT //////////////////
/////////////////////////////////////////
