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
