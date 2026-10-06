/** This test file was generated with the help of an AI tool (Claude) */

package server

import "testing"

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
