package hidrpc

import (
	"encoding/binary"
	"fmt"
	"unicode/utf8"

	"github.com/jetkvm/kvm/internal/switch2pro"
	"github.com/jetkvm/kvm/internal/switchpro"
)

// Message ..
type Message struct {
	t MessageType
	d []byte
}

// Marshal marshals the message to a byte array.
func (m *Message) Marshal() ([]byte, error) {
	return Marshal(m)
}

func (m *Message) Type() MessageType {
	return m.t
}

func (m *Message) String() string {
	switch m.t {
	case TypeHandshake:
		return "Handshake"
	case TypeSwitch2ProState:
		return fmt.Sprintf("Switch2ProState{Bytes: %d}", len(m.d))
	case TypeSwitch2ProEnable:
		return fmt.Sprintf("Switch2ProEnable{Enabled: %v}", len(m.d) == 1 && m.d[0] == 1)
	case TypeSwitch1ProState:
		return fmt.Sprintf("Switch1ProState{Bytes: %d}", len(m.d))
	case TypeSwitch1ProEnable:
		return fmt.Sprintf("Switch1ProEnable{Enabled: %v}", len(m.d) == 1 && m.d[0] == 1)
	case TypeKeypressReport:
		if len(m.d) < 2 {
			return fmt.Sprintf("KeypressReport{Malformed: %v}", m.d)
		}
		return fmt.Sprintf("KeypressReport{Key: %d, Press: %v}", m.d[0], m.d[1] == uint8(1))
	case TypeKeyboardReport:
		if len(m.d) < 2 {
			return fmt.Sprintf("KeyboardReport{Malformed: %v}", m.d)
		}
		return fmt.Sprintf("KeyboardReport{Modifier: %d, Keys: %v}", m.d[0], m.d[1:])
	case TypePointerReport:
		if len(m.d) < 9 {
			return fmt.Sprintf("PointerReport{Malformed: %v}", m.d)
		}
		return fmt.Sprintf("PointerReport{X: %d, Y: %d, Button: %d}", m.d[0:4], m.d[4:8], m.d[8])
	case TypeMouseReport:
		if len(m.d) < 3 {
			return fmt.Sprintf("MouseReport{Malformed: %v}", m.d)
		}
		return fmt.Sprintf("MouseReport{DX: %d, DY: %d, Button: %d}", m.d[0], m.d[1], m.d[2])
	case TypeWheelReport:
		if len(m.d) < 2 {
			return fmt.Sprintf("WheelReport{Malformed: %v}", m.d)
		}
		return fmt.Sprintf("WheelReport{DeltaY: %d, DeltaX: %d}", int8(m.d[0]), int8(m.d[1]))
	case TypeKeypressKeepAliveReport:
		return "KeypressKeepAliveReport"
	case TypeKeyboardMacroReport:
		if len(m.d) < 5 {
			return fmt.Sprintf("KeyboardMacroReport{Malformed: %v}", m.d)
		}
		return fmt.Sprintf("KeyboardMacroReport{Run: %d, Length: %d}", m.d[0], binary.BigEndian.Uint32(m.d[1:5]))
	case TypeTypeText:
		if len(m.d) < 4 {
			return fmt.Sprintf("TypeText{Malformed: %v}", m.d)
		}
		return fmt.Sprintf("TypeText{Flags: %d, Run: %d, Delay: %d, Bytes: %d}", m.d[0], m.d[1], binary.BigEndian.Uint16(m.d[2:4]), len(m.d)-4)
	default:
		return fmt.Sprintf("Unknown{Type: %d, Data: %v}", m.t, m.d)
	}
}

// Switch2ProEnabled decodes the controller mode toggle.
func (m *Message) Switch2ProEnabled() (bool, error) {
	if m.t != TypeSwitch2ProEnable {
		return false, fmt.Errorf("invalid message type: %d", m.t)
	}
	if len(m.d) != 1 || m.d[0] > 1 {
		return false, fmt.Errorf("invalid Switch 2 Pro enable payload")
	}
	return m.d[0] == 1, nil
}

// Switch2ProState decodes a complete controller state. Its payload is 3 button
// bytes followed by four little-endian signed 16-bit stick axes.
func (m *Message) Switch2ProState() (switch2pro.State, error) {
	if m.t != TypeSwitch2ProState {
		return switch2pro.State{}, fmt.Errorf("invalid message type: %d", m.t)
	}
	if len(m.d) != 11 {
		return switch2pro.State{}, fmt.Errorf("invalid Switch 2 Pro state length: %d", len(m.d))
	}
	mask := uint32(m.d[0]) | uint32(m.d[1])<<8 | uint32(m.d[2])<<16
	b := make([]bool, 21)
	for i := range b {
		b[i] = mask&(1<<uint(i)) != 0
	}
	return switch2pro.State{
		Buttons: switch2pro.Buttons{
			B: b[0], A: b[1], Y: b[2], X: b[3], R: b[4], ZR: b[5],
			Plus: b[6], RightStick: b[7], DDown: b[8], DRight: b[9],
			DLeft: b[10], DUp: b[11], L: b[12], ZL: b[13], Minus: b[14],
			LeftStick: b[15], Home: b[16], Capture: b[17], GR: b[18], GL: b[19], C: b[20],
		},
		LeftStick: switch2pro.Stick{
			X: int16(binary.LittleEndian.Uint16(m.d[3:5])),
			Y: int16(binary.LittleEndian.Uint16(m.d[5:7])),
		},
		RightStick: switch2pro.Stick{
			X: int16(binary.LittleEndian.Uint16(m.d[7:9])),
			Y: int16(binary.LittleEndian.Uint16(m.d[9:11])),
		},
	}, nil
}


func (m *Message) Switch1ProEnabled() (bool, error) {
	if m.t != TypeSwitch1ProEnable {
		return false, fmt.Errorf("invalid message type: %d", m.t)
	}
	if len(m.d) != 1 || m.d[0] > 1 {
		return false, fmt.Errorf("invalid Switch 1 Pro enable payload")
	}
	return m.d[0] == 1, nil
}

func (m *Message) Switch1ProState() (switchpro.State, error) {
	if m.t != TypeSwitch1ProState {
		return switchpro.State{}, fmt.Errorf("invalid message type: %d", m.t)
	}
	if len(m.d) != 11 {
		return switchpro.State{}, fmt.Errorf("invalid Switch 1 Pro state length: %d", len(m.d))
	}

	mask := uint32(m.d[0]) | uint32(m.d[1])<<8 | uint32(m.d[2])<<16
	buttons := make([]bool, 22)
	for i := range buttons {
		buttons[i] = mask&(1<<uint(i)) != 0
	}

	return switchpro.State{
		Buttons: switchpro.Buttons{
			Y: buttons[0], X: buttons[1], B: buttons[2], A: buttons[3],
			RightSL: buttons[4], RightSR: buttons[5], R: buttons[6], ZR: buttons[7],
			Minus: buttons[8], Plus: buttons[9], RightStick: buttons[10], LeftStick: buttons[11],
			Home: buttons[12], Capture: buttons[13], DDown: buttons[14], DUp: buttons[15],
			DRight: buttons[16], DLeft: buttons[17], LeftSL: buttons[18], LeftSR: buttons[19],
			L: buttons[20], ZL: buttons[21],
		},
		LeftStick: switchpro.Stick{
			X: int16(binary.LittleEndian.Uint16(m.d[3:5])),
			Y: int16(binary.LittleEndian.Uint16(m.d[5:7])),
		},
		RightStick: switchpro.Stick{
			X: int16(binary.LittleEndian.Uint16(m.d[7:9])),
			Y: int16(binary.LittleEndian.Uint16(m.d[9:11])),
		},
	}, nil
}

// KeypressReport ..
type KeypressReport struct {
	Key   byte
	Press bool
}

// KeypressReport returns the keypress report from the message.
func (m *Message) KeypressReport() (KeypressReport, error) {
	if m.t != TypeKeypressReport {
		return KeypressReport{}, fmt.Errorf("invalid message type: %d", m.t)
	}

	return KeypressReport{
		Key:   m.d[0],
		Press: m.d[1] == uint8(1),
	}, nil
}

// KeyboardReport ..
type KeyboardReport struct {
	Modifier byte
	Keys     []byte
}

// KeyboardReport returns the keyboard report from the message.
func (m *Message) KeyboardReport() (KeyboardReport, error) {
	if m.t != TypeKeyboardReport {
		return KeyboardReport{}, fmt.Errorf("invalid message type: %d", m.t)
	}

	return KeyboardReport{
		Modifier: m.d[0],
		Keys:     m.d[1:],
	}, nil
}

// Macro ..
type KeyboardMacroStep struct {
	Modifier byte   // 1 byte
	Keys     []byte // 6 bytes: hidKeyBufferSize
	Delay    uint16 // 2 bytes
}
type KeyboardMacroReport struct {
	Run       byte
	StepCount uint32
	Steps     []KeyboardMacroStep
}

// HidKeyBufferSize is the size of the keys buffer in the keyboard report.
const HidKeyBufferSize = 6

// KeyboardMacroReport returns the keyboard macro report from the message.
func (m *Message) KeyboardMacroReport() (KeyboardMacroReport, error) {
	if m.t != TypeKeyboardMacroReport {
		return KeyboardMacroReport{}, fmt.Errorf("invalid message type: %d", m.t)
	}

	if len(m.d) < 5 {
		return KeyboardMacroReport{}, fmt.Errorf("invalid length: %d", len(m.d))
	}
	run := m.d[0]
	stepCount := binary.BigEndian.Uint32(m.d[1:5])

	// check total length
	expectedLength := int(stepCount)*9 + 5
	if len(m.d) != expectedLength {
		return KeyboardMacroReport{}, fmt.Errorf("invalid length: %d, expected: %d", len(m.d), expectedLength)
	}

	steps := make([]KeyboardMacroStep, 0, int(stepCount))
	offset := 5
	for i := 0; i < int(stepCount); i++ {
		steps = append(steps, KeyboardMacroStep{
			Modifier: m.d[offset],
			Keys:     m.d[offset+1 : offset+7],
			Delay:    binary.BigEndian.Uint16(m.d[offset+7 : offset+9]),
		})

		offset += 1 + HidKeyBufferSize + 2
	}

	return KeyboardMacroReport{
		Run:       run,
		Steps:     steps,
		StepCount: stepCount,
	}, nil
}

const (
	TypeTextPaste byte = 1 << iota
	TypeTextFirst
	TypeTextLast
)

type TypeText struct {
	Paste bool
	First bool
	Last  bool
	Run   byte
	Delay uint16
	Text  string
}

func (m *Message) TypeText() (TypeText, error) {
	if m.t != TypeTypeText {
		return TypeText{}, fmt.Errorf("invalid message type: %d", m.t)
	}
	if len(m.d) < 4 {
		return TypeText{}, fmt.Errorf("invalid length: %d", len(m.d))
	}
	text := string(m.d[4:])
	if !utf8.ValidString(text) {
		return TypeText{}, fmt.Errorf("text is not valid UTF-8")
	}
	flags := m.d[0]
	return TypeText{
		Paste: flags&TypeTextPaste != 0,
		First: flags&TypeTextFirst != 0,
		Last:  flags&TypeTextLast != 0,
		Run:   m.d[1],
		Delay: binary.BigEndian.Uint16(m.d[2:4]),
		Text:  text,
	}, nil
}

// PointerReport ..
type PointerReport struct {
	X      int
	Y      int
	Button uint8
}

func toInt(b []byte) int {
	return int(b[0])<<24 + int(b[1])<<16 + int(b[2])<<8 + int(b[3])<<0
}

// PointerReport returns the point report from the message.
func (m *Message) PointerReport() (PointerReport, error) {
	if m.t != TypePointerReport {
		return PointerReport{}, fmt.Errorf("invalid message type: %d", m.t)
	}

	if len(m.d) != 9 {
		return PointerReport{}, fmt.Errorf("invalid message length: %d", len(m.d))
	}

	return PointerReport{
		X:      toInt(m.d[0:4]),
		Y:      toInt(m.d[4:8]),
		Button: uint8(m.d[8]),
	}, nil
}

// MouseReport ..
type MouseReport struct {
	DX     int8
	DY     int8
	Button uint8
}

// MouseReport returns the mouse report from the message.
func (m *Message) MouseReport() (MouseReport, error) {
	if m.t != TypeMouseReport {
		return MouseReport{}, fmt.Errorf("invalid message type: %d", m.t)
	}

	return MouseReport{
		DX:     int8(m.d[0]),
		DY:     int8(m.d[1]),
		Button: uint8(m.d[2]),
	}, nil
}

// WheelReport ..
type WheelReport struct {
	DeltaY int8
	DeltaX int8
}

// WheelReport returns the wheel report from the message.
func (m *Message) WheelReport() (WheelReport, error) {
	if m.t != TypeWheelReport {
		return WheelReport{}, fmt.Errorf("invalid message type: %d", m.t)
	}

	if len(m.d) != 2 {
		return WheelReport{}, fmt.Errorf("invalid message length: %d", len(m.d))
	}

	return WheelReport{
		DeltaY: int8(m.d[0]),
		DeltaX: int8(m.d[1]),
	}, nil
}

type KeyboardMacroState struct {
	State bool
	Run   byte
}

// KeyboardMacroState returns the keyboard macro state report from the message.
func (m *Message) KeyboardMacroState() (KeyboardMacroState, error) {
	if m.t != TypeKeyboardMacroState {
		return KeyboardMacroState{}, fmt.Errorf("invalid message type: %d", m.t)
	}

	return KeyboardMacroState{
		State: m.d[0] == uint8(1),
		Run:   m.d[1],
	}, nil
}
