package switch2pro

import "testing"

func TestEncodeProReportNeutral(t *testing.T) {
	r := EncodeProReport(State{}, 7)
	if r[0] != ReportIDPro || r[1] != 7 {
		t.Fatalf("header = %x %d", r[0], r[1])
	}
	if r[6] != 0 || r[7] != 0x08 || r[8] != 0x80 || r[9] != 0 || r[10] != 0x08 || r[11] != 0x80 {
		t.Fatalf("neutral sticks not centered: % x", r[6:12])
	}
}

func TestEncodeDecodeButtonsAndSticks(t *testing.T) {
	want := State{
		Buttons:    Buttons{B: true, X: true, ZR: true, DUp: true, Minus: true, Home: true, GL: true, C: true},
		LeftStick:  Stick{X: 32767, Y: -32768},
		RightStick: Stick{X: -32768, Y: 32767},
	}
	r := EncodeProReport(want, 255)
	got, err := DecodeState(r[:])
	if err != nil {
		t.Fatal(err)
	}
	if got.Buttons != want.Buttons {
		t.Fatalf("buttons = %+v, want %+v", got.Buttons, want.Buttons)
	}
	if got.LeftStick.X != 32767 || got.LeftStick.Y != -32768 || got.RightStick.X != -32768 || absDiff(int(got.RightStick.Y), 32767) > 16 {
		t.Fatalf("sticks = %+v %+v", got.LeftStick, got.RightStick)
	}
}

func absDiff(a, b int) int {
	if a < b {
		return b - a
	}
	return a - b
}

func TestDecodeRejectsWrongReport(t *testing.T) {
	if _, err := DecodeState(make([]byte, InputReportSize)); err == nil {
		t.Fatal("expected invalid report id error")
	}
	if _, err := DecodeState([]byte{ReportIDPro}); err == nil {
		t.Fatal("expected invalid report length error")
	}
}
