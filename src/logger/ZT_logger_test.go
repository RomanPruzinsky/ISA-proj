/** This test file was generated with the help of an AI tool (Claude) */

package logger

import "testing"

// TestEscapeName: Checks name is lowercased and miekg escaping is changed to query log format
func TestEscapeName(t *testing.T) {
	cases := map[string]string{
		`.`:               `.`,
		`Example.COM.`:    `example.com.`,
		`a\ b.c\'d.com.`:  `a\032b.c'd.com.`,
		`a\.b.com.`:       `a\.b.com.`,
		`a\;b\(c\)d.com.`: `a\;b\(c\)d.com.`,
		`x\@y$z.`:         `x\@y\$z.`,
		`q\"r.`:           `q\"r.`,
		`x\\y.`:           `x\\y.`,
		`a\000b.`:         `a\000b.`,
		`\200\255.`:       `\200\255.`,
	}
	for input, want := range cases {
		if got := escapeName(input); got != want {
			t.Errorf("escapeName(%q) = %q, want %q", input, got, want)
		}
	}
}
