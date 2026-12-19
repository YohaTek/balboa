package format

import (
	"net"
	"testing"
)

func TestParseRDataAAAA(t *testing.T) {
	tests := []struct {
		name   string
		rdata  []byte
		expect string
	}{
		{
			name:   "global unicast address",
			rdata:  net.ParseIP("2001:db8::1").To16(),
			expect: "2001:db8::1",
		},
		{
			name:   "loopback address",
			rdata:  net.ParseIP("::1").To16(),
			expect: "::1",
		},
		{
			name:   "too short",
			rdata:  []byte{0x20, 0x01, 0x0d, 0xb8},
			expect: "",
		},
		{
			name:   "too long",
			rdata:  make([]byte, 17),
			expect: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseRData(tt.rdata, RRT_AAAA)
			if got != tt.expect {
				t.Errorf("parseRData(%x, RRT_AAAA) = %q, want %q", tt.rdata, got, tt.expect)
			}
		})
	}
}
