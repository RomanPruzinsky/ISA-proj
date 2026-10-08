/** This test file was generated with the help of an AI tool (Claude) */

package qtype

import "testing"

// TestString: Checks mnemonics are used only when they match log format, else `TYPE<n>`
func TestString(t *testing.T) {
	cases := map[Type]string{
		A:     "A",
		AAAA:  "AAAA",
		ANY:   "ANY",
		65:    "HTTPS",
		0:     "TYPE0",
		65535: "TYPE65535",
		65280: "TYPE65280",
	}
	for input, want := range cases {
		if got := input.String(); got != want {
			t.Errorf("Type(%d) = %q, want %q", uint16(input), got, want)
		}
	}
}
