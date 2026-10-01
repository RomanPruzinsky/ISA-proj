package helpers

import (
	"fmt"
	"os"
	"strings"
)

/////////////////////////////////////////
/////////////// FILE LOAD ///////////////

// LoadFile: Reads file `path` and returns its lines
func LoadFile(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, BuildErrorMessage(path, 0, "cannot open file")
	}

	return strings.Split(string(data), "\n"), nil
}

/////////////// FILE LOAD ///////////////
/////////////////////////////////////////
///////////////// ERROR /////////////////

// BuildErrorMessage: Creates error `<file>:<line>: <message>`
func BuildErrorMessage(file string, line int, message string) error {
	return fmt.Errorf("%s:%d: %s", file, line, message)
}

///////////////// ERROR /////////////////
/////////////////////////////////////////
