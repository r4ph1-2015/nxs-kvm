package switch2pro

import (
	"errors"
	"testing"
)

func TestEngineRequiresEnableAndCoalescesState(t *testing.T) {
	e := NewEngine()
	if err := e.Update(State{Buttons: Buttons{A: true}}); !errors.Is(err, ErrDisabled) {
		t.Fatalf("Update error = %v", err)
	}
	e.SetEnabled(true)
	if _, ok := e.OnAttach(); !ok {
		t.Fatal("attach report not emitted")
	}
	var init [InputReportSize]byte
	init[0], init[1] = ReportIDOutput, 0x0d
	if _, ok := e.HandleOutput(init[:]); !ok || !e.Ready() {
		t.Fatal("startup command not handled")
	}
	want := State{Buttons: Buttons{A: true}, LeftStick: Stick{X: 1234, Y: -4321}}
	if err := e.Update(want); err != nil {
		t.Fatal(err)
	}
	r, ok := e.NextReport()
	if !ok || r[0] != ReportIDPro || r[1] != 1 {
		t.Fatalf("report not emitted: %v %x", ok, r[:2])
	}
	got, err := DecodeState(r[:])
	if err != nil {
		t.Fatal(err)
	}
	if got.Buttons != want.Buttons || absDiff(int(got.LeftStick.X), int(want.LeftStick.X)) > 16 || absDiff(int(got.LeftStick.Y), int(want.LeftStick.Y)) > 16 {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	e.SetEnabled(false)
	if _, ok := e.NextReport(); ok {
		t.Fatal("report emitted after disable")
	}
}

func TestDescriptorAndExtendedButtons(t *testing.T) {
	if got := len(HIDReportDescriptor()); got != 97 {
		t.Fatalf("descriptor length = %d, want 97", got)
	}
	e := NewEngine()
	e.SetEnabled(true)
	cmd := make([]byte, InputReportSize)
	cmd[0], cmd[1] = ReportIDOutput, 0x30
	cmd[11] = 0x0f
	if _, ok := e.HandleOutput(cmd); !ok || !e.Ready() || e.PlayerLED() != 0x0f {
		t.Fatalf("LED/startup command not handled")
	}
	state := State{Buttons: Buttons{C: true, GL: true, GR: true}}
	if err := e.Update(state); err != nil {
		t.Fatal(err)
	}
	r, ok := e.NextReport()
	if !ok || r[5]&(1<<4) == 0 || r[5]&(1<<3) == 0 || r[5]&(1<<2) == 0 {
		t.Fatalf("extended buttons not encoded: %x", r[3:6])
	}
}
