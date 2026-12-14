package switch2pro

import "testing"

func TestHIDReportDescriptorLengthAndReportIDs(t *testing.T) {
	d := HIDReportDescriptor()
	if len(d) != 97 {
		t.Fatalf("descriptor length = %d, want 97", len(d))
	}
	for _, id := range []byte{ReportIDCommon, ReportIDPro, ReportIDOutput} {
		found := false
		for i := 0; i+1 < len(d); i++ {
			if d[i] == 0x85 && d[i+1] == id {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("report ID %#x missing", id)
		}
	}
	d[0] = 0
	if HIDReportDescriptor()[0] != 0x05 {
		t.Fatal("descriptor accessor returned mutable shared storage")
	}
}
