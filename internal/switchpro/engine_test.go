package switchpro

import (
	"testing"
	"time"
)

func TestEncodeDecodeInputReport(t *testing.T) {
	in := State{Buttons: Buttons{A: true, Home: true, DUp: true, ZL: true}, LeftStick: Stick{X: 32767, Y: -32768}, RightStick: Stick{X: -16384, Y: 16384}}
	r := EncodeInputReport(in, 7)
	if len(r) != 64 || r[0] != 0x30 || r[1] != 7 {
		t.Fatalf("bad report header: %v", r[:2])
	}
	got, err := DecodeInputReport(r[:])
	if err != nil {
		t.Fatal(err)
	}
	if got.Buttons != in.Buttons {
		t.Fatalf("buttons mismatch: %#v", got.Buttons)
	}
	if got.LeftStick.X < 32000 || got.LeftStick.Y > -32000 {
		t.Fatalf("left stick mismatch: %#v", got.LeftStick)
	}
}
func TestHandshakeGate(t *testing.T) {
	e := NewEngine()
	e.SetEnabled(true)
	init, ok := e.OnAttach()
	if !ok || init[0] != 0x81 || init[1] != 1 || init[3] != 3 {
		t.Fatal("missing initial device info")
	}
	if _, ok := e.NextInputReport(); ok {
		t.Fatal("streamed before host enabled USB HID")
	}
	cmd := []byte{0x80, 0x04}
	if _, ok := e.HandleOutput(cmd); !ok || !e.Ready() {
		t.Fatal("USB HID enable command not handled")
	}
	if _, ok := e.NextInputReport(); !ok {
		t.Fatal("expected input report after handshake")
	}
}
func TestStaleInputNeutralized(t *testing.T) {
	e := NewEngine()
	e.SetEnabled(true)
	e.mu.Lock()
	e.ready = true
	e.state.Buttons.A = true
	e.lastUpdate = e.lastUpdate.Add(-time.Second)
	e.mu.Unlock()
	r, ok := e.NextInputReport()
	if !ok || r[3]&0x08 != 0 {
		t.Fatal("stale button was not released")
	}
}

func TestDescriptorAndProtocolResponses(t *testing.T) {
	if got := len(HIDReportDescriptor()); got != 203 {
		t.Fatalf("descriptor length = %d, want 203", got)
	}
	e := NewEngine()
	e.SetEnabled(true)
	cmd := make([]byte, 64)
	cmd[0], cmd[1] = OutputSubcommand, 1
	cmd[10] = 0x02
	r, ok := e.HandleOutput(cmd)
	if !ok || r[0] != InputSubcommandReply || r[14] != 0x02 {
		t.Fatalf("device info response = %x", r[:20])
	}
	spi := make([]byte, 64)
	spi[0], spi[1], spi[10] = OutputSubcommand, 2, 0x10
	spi[11], spi[12], spi[17] = 0x3d, 0x60, 9
	r, ok = e.HandleOutput(spi)
	if !ok || r[13] != 0x90 || r[18] != 9 {
		t.Fatalf("SPI response = %x", r[:24])
	}
}
