package print

import (
	"fmt"
	"os"
)

// Err: Prints formatted `format` with `args` and ENDL to stderr
func Err(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
}

// Out: Prints formatted `format` with `args` and ENDL to stdout
func Out(format string, args ...any) {
	fmt.Fprintf(os.Stdout, format+"\n", args...)
}
