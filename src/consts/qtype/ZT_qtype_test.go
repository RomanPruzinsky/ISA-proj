/** This test file was generated with the help of an AI tool (Claude) */

package qtype

import "testing"

// TestTypeToString: Checks mnemonics are used only when they match log format, else `TYPE<n>`
func TestTypeToString(t *testing.T) {
	cases := map[Type]string{
		A:     "A",
		AAAA:  "AAAA",
		ANY:   "ANY",
		65:    "HTTPS",
		11:    "WKS",
		23:    "NSAP-PTR",
		70:    "ISO",
		264:   "IPN",
		32769: "DLV",
		54:    "DELEGPARAM",
		61440: "DELEG",
		0:     "TYPE0",
		65535: "TYPE65535",
		65280: "TYPE65280",
	}
	for input, want := range cases {
		if got := TypeToString(input); got != want {
			t.Errorf("TypeToString(%d) = %q, want %q", uint16(input), got, want)
		}
	}
}

// TestStringToType: Checks IANA mnemonics in any case map to their type, anything else is not registered
func TestStringToType(t *testing.T) {
	registered := map[string]Type{
		"A":        A,
		"aaaa":     AAAA,
		"any":      ANY,
		"Wks":      11,
		"NSAP-PTR": 23,
		"UNECE":    69,
	}
	for input, want := range registered {
		if got, ok := StringToType(input); !ok || got != want {
			t.Errorf("StringToType(%q) = %d, %v, want %d, true", input, got, ok, want)
		}
	}

	for _, input := range []string{"FOO", "None", "Reserved", "TYPE11", "*", ""} {
		if got, ok := StringToType(input); ok {
			t.Errorf("StringToType(%q) = %d, true, want not registered", input, got)
		}
	}
}
