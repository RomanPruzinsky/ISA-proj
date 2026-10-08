/** This test file was generated with the help of an AI tool (Claude) */

package server

import (
	"bytes"
	"encoding/binary"
	"testing"
	"xpruzir00/isa-proj/src/consts/limits"
)

// TestUdpLimit: Limit is `udpSize` clamped to 512..1232, no `OPT` (0) gives 512
func TestUdpLimit(t *testing.T) {
	tests := []struct {
		name    string
		udpSize uint16
		want    int
	}{
		{"no OPT", 0, 512},
		{"below min", 100, 512},
		{"min", 512, 512},
		{"between", 1000, 1000},
		{"max", 1232, 1232},
		{"above max", 4096, 1232},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := udpLimitted(tt.udpSize); got != tt.want {
				t.Errorf("udpLimit(%d) = %d, want %d", tt.udpSize, got, tt.want)
			}
		})
	}
}

// TestHeaderOnlyResponse: Checks reply is cut to header + question with TC, even with junk records
func TestHeaderOnlyResponse(t *testing.T) {
	junk := bytes.Repeat([]byte{0xff}, 700)
	withQuestion := join(header(0x81, 0x83, 1, 3, 1, 2), question(exampleName, 1, 1), junk)
	noQuestion := join(header(0x81, 0x81, 0, 0, 0, 0), junk)

	tests := []struct {
		name      string
		response  []byte
		hasOpt    bool
		wantQd    uint16
		wantAr    uint16
		wantStart int
	}{
		{"question, no OPT", withQuestion, false, 1, 0, QUESTION_END},
		{"question, OPT", withQuestion, true, 1, 1, QUESTION_END},
		{"no question, OPT", noQuestion, true, 0, 1, 12},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := headerOnlyResponse(tt.response, tt.hasOpt)

			if got[0] != 0x12 || got[1] != 0x34 || got[2] != tt.response[2]|0x02 || got[3] != tt.response[3] {
				t.Errorf("flags changed: % x", got[:4])
			}
			counts := [4]uint16{tt.wantQd, 0, 0, tt.wantAr}
			for i, want := range counts {
				if have := binary.BigEndian.Uint16(got[4+2*i:]); have != want {
					t.Errorf("count %d = %d, want %d", i, have, want)
				}
			}
			if !bytes.Equal(got[12:tt.wantStart], tt.response[12:tt.wantStart]) {
				t.Errorf("question changed: % x", got[12:tt.wantStart])
			}

			opt := got[tt.wantStart:]
			if tt.hasOpt {
				payload := binary.BigEndian.Uint16(opt[3:5])
				if len(opt) != 11 || opt[0] != 0 || opt[2] != 41 || payload < limits.EDNS_MAX_PAYLOAD {
					t.Errorf("bad OPT % x", opt)
				}
			} else if len(opt) != 0 {
				t.Errorf("unexpected tail % x", opt)
			}
		})
	}
}
