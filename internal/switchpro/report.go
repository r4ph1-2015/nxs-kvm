// Package switchpro implements the original Nintendo Switch Pro Controller
// (NS1) USB input report format. It is separate from switch2pro because the
// controller generations use different USB identities and wire reports.
package switchpro

import "fmt"

const (
	VendorID             uint16 = 0x057e
	ProductID            uint16 = 0x2009
	InputReportID        byte   = 0x30
	InputReportSize             = 64
	OutputSubcommand     byte   = 0x01
	OutputRumble         byte   = 0x10
	OutputInit           byte   = 0x80
	InputSubcommandReply byte   = 0x21
	InputInitReply       byte   = 0x81
)

type Buttons struct {
	Y, X, B, A                         bool
	RightSL, RightSR, R, ZR            bool
	Minus, Plus, RightStick, LeftStick bool
	Home, Capture                      bool
	DDown, DUp, DRight, DLeft          bool
	LeftSL, LeftSR, L, ZL              bool
}

type Stick struct {
	X, Y int16
}

type State struct {
	Buttons               Buttons
	LeftStick, RightStick Stick
}

func axis12(v int16) uint16 {
	n := int32(v)
	if n < 0 {
		return uint16(2047 + n*2047/32768)
	}
	return uint16(2047 + n*2048/32767)
}

func packStick(dst []byte, stick Stick) {
	x, y := axis12(stick.X), axis12(stick.Y)
	dst[0] = byte(x)
	dst[1] = byte((x >> 8) | ((y & 0x0f) << 4))
	dst[2] = byte(y >> 4)
}

// EncodeInputReport returns the 64-byte report 0x30, including its report ID.
// IMU bytes are zero until a sensor source is implemented.
func EncodeInputReport(state State, counter byte) [InputReportSize]byte {
	var report [InputReportSize]byte
	report[0] = InputReportID
	report[1] = counter
	report[2] = 0x91 // USB-powered, full battery, charging.

	b := state.Buttons
	for i, pressed := range []bool{b.Y, b.X, b.B, b.A, b.RightSL, b.RightSR, b.R, b.ZR} {
		if pressed {
			report[3] |= 1 << uint(i)
		}
	}
	for i, pressed := range []bool{b.Minus, b.Plus, b.RightStick, b.LeftStick, b.Home, b.Capture} {
		if pressed {
			report[4] |= 1 << uint(i)
		}
	}
	for i, pressed := range []bool{b.DDown, b.DUp, b.DRight, b.DLeft, b.LeftSL, b.LeftSR, b.L, b.ZL} {
		if pressed {
			report[5] |= 1 << uint(i)
		}
	}
	packStick(report[6:9], state.LeftStick)
	packStick(report[9:12], state.RightStick)
	// report[12] is the vibrator input-report sequence; report[13:49] are
	// three IMU frames. They remain zero until their sources are implemented.
	return report
}

// DecodeInputReport validates the report and decodes its buttons and sticks.
func DecodeInputReport(report []byte) (State, error) {
	if len(report) != InputReportSize || report[0] != InputReportID {
		id := byte(0)
		if len(report) > 0 {
			id = report[0]
		}
		return State{}, fmt.Errorf("invalid Switch Pro input report: id=%d length=%d", id, len(report))
	}

	unpackStick := func(src []byte) Stick {
		x := uint16(src[0]) | uint16(src[1]&0x0f)<<8
		y := uint16(src[1]>>4) | uint16(src[2])<<4
		toSigned := func(value uint16) int16 {
			if value >= 2047 {
				return int16(int32(value-2047) * 32767 / 2048)
			}
			return int16(-int32(2047-value) * 32768 / 2047)
		}
		return Stick{X: toSigned(x), Y: toSigned(y)}
	}

	right, shared, left := report[3], report[4], report[5]
	return State{
		Buttons: Buttons{
			Y: right&1 != 0, X: right&2 != 0, B: right&4 != 0, A: right&8 != 0,
			RightSL: right&16 != 0, RightSR: right&32 != 0, R: right&64 != 0, ZR: right&128 != 0,
			Minus: shared&1 != 0, Plus: shared&2 != 0, RightStick: shared&4 != 0,
			LeftStick: shared&8 != 0, Home: shared&16 != 0, Capture: shared&32 != 0,
			DDown: left&1 != 0, DUp: left&2 != 0, DRight: left&4 != 0, DLeft: left&8 != 0,
			LeftSL: left&16 != 0, LeftSR: left&32 != 0, L: left&64 != 0, ZL: left&128 != 0,
		},
		LeftStick:  unpackStick(report[6:9]),
		RightStick: unpackStick(report[9:12]),
	}, nil
}
