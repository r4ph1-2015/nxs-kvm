package ffs

import "testing"

func TestHIDDescriptorsDeclareInterruptEndpoints(t *testing.T) {
	report := make([]byte, 97)
	for _, spare := range []bool{false, true} {
		b := HIDDescriptors(report, spare)
		if len(b) < 24 || b[0] != 3 { t.Fatalf("bad FunctionFS header: %x", b[:minDescriptorBytes(len(b),24)]) }
		foundHID, foundOUT, foundIN := false, false, false
		for i := 24; i+1 < len(b); {
			length := int(b[i]); if length < 2 || i+length > len(b) { t.Fatalf("invalid descriptor at %d", i) }
			switch b[i+1] {
			case 4: if b[i+5] == 3 { foundHID = true }
			case 5:
				if b[i+2] == 1 { foundOUT = true }
				if b[i+2]&0x80 != 0 { foundIN = true }
			}
			i += length
		}
		if !foundHID || !foundOUT || !foundIN { t.Fatalf("spare=%t missing HID endpoints: hid=%t out=%t in=%t", spare, foundHID, foundOUT, foundIN) }
	}
}

func minDescriptorBytes(a,b int) int { if a < b { return a }; return b }
