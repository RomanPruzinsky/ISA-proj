package helpers

import (
	"regexp"
	"strings"
)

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

// LowercasedLastdotless: Returns lowercased `name` without trailing dot
func LowercasedLastdotless(name string) string {
	return strings.ToLower(RemoveTrailingDot(name))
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

var digitsOnlyRegex = regexp.MustCompile(`^[0-9]+$`)

var digitsAndDotsRegex = regexp.MustCompile(`^[0-9.]+$`)

// IsDigitsOnly: Whether `value` is non-empty and has only digits
func IsDigitsOnly(value string) bool {
	return digitsOnlyRegex.MatchString(value)
}

// IsDigitsAndDotsOnly: Whether `value` is non-empty and has only digits and dots
func IsDigitsAndDotsOnly(value string) bool {
	return digitsAndDotsRegex.MatchString(value)
}

///////////////// TEXT //////////////////
/////////////////////////////////////////
