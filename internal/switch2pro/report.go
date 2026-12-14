// Package switch2pro implements the Switch 2 Pro Controller USB input report.
package switch2pro

import "fmt"

const (
	// VendorID is Nintendo's USB vendor ID used by the Switch 2 Pro Controller.
	VendorID uint16 = 0x057e
	// ProductID identifies the Switch 2 Pro Controller.
	ProductID uint16 = 0x2069
	// ReportIDPro selects the Pro Controller-specific input report.
	ReportIDPro uint8 = 0x09
	// ReportIDCommon selects the common controller input report.
	ReportIDCommon uint8 = 0x05
	// ReportIDOutput selects controller output reports.
	ReportIDOutput uint8 = 0x02
	// InputReportSize is the complete report size including its report ID.
	InputReportSize = 64
)

// Buttons is the complete digital button state of a Pro Controller 2.
type Buttons struct {
	B, A, Y, X                bool
	R, ZR, Plus, RightStick   bool
	DDown, DRight, DLeft, DUp bool
	L, ZL, Minus, LeftStick   bool
	Home, Capture, GR, GL, C  bool
}

// Stick contains normalized signed X and Y axes.
type Stick struct{ X, Y int16 }

// State is one complete snapshot of the Pro Controller 2 inputs.
type State struct {
	Buttons               Buttons
	LeftStick, RightStick Stick
}

// EncodeProReport encodes the 64-byte report-ID-0x09 input report.
// Stick coordinates are signed [-32768,32767], with positive Y meaning up.
// The wire protocol stores both axes as packed unsigned 12-bit values and
// inverts the vertical axis.
func EncodeProReport(state State, counter uint8) [InputReportSize]byte {
	var report [InputReportSize]byte
	report[0] = ReportIDPro
	report[1] = counter
	// The USB report carries the same power byte as the physical controller:
	// level 9, charging and external power present.  The console uses this
	// byte during startup and does not treat an omitted byte as a valid report.
	report[2] = 0x27
	report[12] = 0x30
	b := state.Buttons
	set := func(index uint, value bool) {
		if value {
			report[3+index/8] |= 1 << (index % 8)
		}
	}
	for i, v := range []bool{b.B, b.A, b.Y, b.X, b.R, b.ZR, b.Plus, b.RightStick, b.DDown, b.DRight, b.DLeft, b.DUp, b.L, b.ZL, b.Minus, b.LeftStick, b.Home, b.Capture, b.GR, b.GL, b.C} {
		set(uint(i), v)
	}
	packStick(report[6:9], state.LeftStick)
	packStick(report[9:12], state.RightStick)
	return report
}

func packStick(dst []byte, stick Stick) {
	x := signedAxisTo12(int32(stick.X))
	y := signedAxisTo12(-int32(stick.Y))
	dst[0] = byte(x)
	dst[1] = byte((x >> 8) | ((y & 0x0f) << 4))
	dst[2] = byte(y >> 4)
}

func signedAxisTo12(v int32) uint16 {
	// Map the full signed range to [0,4095], keeping zero at the exact center.
	if v < 0 {
		return uint16(2048 + int64(v)*2048/32768)
	}
	return uint16(2048 + int64(v)*2047/32767)
}

// DecodeState validates and decodes the button/stick fields of a Pro report.
// Sensor samples and timing fields are intentionally not fabricated here.
func DecodeState(report []byte) (State, error) {
	if len(report) != InputReportSize || report[0] != ReportIDPro {
		id := byte(0)
		if len(report) > 0 {
			id = report[0]
		}
		return State{}, fmt.Errorf("invalid Pro Controller report: id=%v length=%d", id, len(report))
	}
	bits := make([]bool, 21)
	for i := range bits {
		bits[i] = report[3+i/8]&(1<<uint(i%8)) != 0
	}
	return State{
		Buttons:    Buttons{B: bits[0], A: bits[1], Y: bits[2], X: bits[3], R: bits[4], ZR: bits[5], Plus: bits[6], RightStick: bits[7], DDown: bits[8], DRight: bits[9], DLeft: bits[10], DUp: bits[11], L: bits[12], ZL: bits[13], Minus: bits[14], LeftStick: bits[15], Home: bits[16], Capture: bits[17], GR: bits[18], GL: bits[19], C: bits[20]},
		LeftStick:  unpackStick(report[6:9]),
		RightStick: unpackStick(report[9:12]),
	}, nil
}

func unpackStick(src []byte) Stick {
	x := uint16(src[0]) | uint16(src[1]&0x0f)<<8
	y := uint16(src[1]>>4) | uint16(src[2])<<4
	ySigned := -uint16ToSigned(y)
	if y == 4095 {
		ySigned = -32768
	}
	if y == 0 {
		ySigned = 32767
	}
	return Stick{X: int16(uint16ToSigned(x)), Y: int16(ySigned)}
}

func uint16ToSigned(v uint16) int32 {
	if v >= 2048 {
		return int32(v-2048) * 32767 / 2047
	}
	return -int32(2048-v) * 32768 / 2048
}
