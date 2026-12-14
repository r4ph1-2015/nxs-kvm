package hidrpc

import (
	"encoding/binary"
	"fmt"

	"github.com/jetkvm/kvm/internal/switch2pro"
	"github.com/jetkvm/kvm/internal/switchpro"
	"github.com/jetkvm/kvm/internal/usbgadget"
)

// MessageType is the type of the HID RPC message
type MessageType byte

const (
	TypeHandshake                 MessageType = 0x01
	TypeKeyboardReport            MessageType = 0x02
	TypePointerReport             MessageType = 0x03
	TypeWheelReport               MessageType = 0x04
	TypeKeypressReport            MessageType = 0x05
	TypeKeypressKeepAliveReport   MessageType = 0x09
	TypeMouseReport               MessageType = 0x06
	TypeKeyboardMacroReport       MessageType = 0x07
	TypeCancelKeyboardMacroReport MessageType = 0x08
	TypeTypeText                  MessageType = 0x0A
	TypeSwitch2ProState            MessageType = 0x0B
	TypeSwitch2ProEnable            MessageType = 0x0C
	TypeSwitch1ProState             MessageType = 0x0D
	TypeSwitch1ProEnable            MessageType = 0x0E
	TypeKeyboardLedState          MessageType = 0x32
	TypeKeydownState              MessageType = 0x33
	TypeKeyboardMacroState        MessageType = 0x34
)

const (
	Version byte = 0x01 // Version of the HID RPC protocol
)

// GetQueueIndex returns the index of the queue to which the message should be enqueued.
func GetQueueIndex(messageType MessageType) int {
	switch messageType {
	case TypeHandshake:
		return 0
	case TypeKeyboardReport, TypeKeypressReport, TypeKeyboardMacroReport, TypeTypeText, TypeKeyboardLedState, TypeKeydownState, TypeKeyboardMacroState:
		return 1
	case TypePointerReport, TypeMouseReport, TypeWheelReport, TypeSwitch2ProState, TypeSwitch2ProEnable, TypeSwitch1ProState, TypeSwitch1ProEnable:
		return 2
	// we don't want to block the queue for this message
	case TypeCancelKeyboardMacroReport:
		return 3
	default:
		return 3
	}
}

// Unmarshal unmarshals the HID RPC message from the data.
func Unmarshal(data []byte, message *Message) error {
	l := len(data)
	if l < 1 {
		return fmt.Errorf("invalid data length: %d", l)
	}

	message.t = MessageType(data[0])
	message.d = data[1:]
	return nil
}

// Marshal marshals the HID RPC message to the data.
func Marshal(message *Message) ([]byte, error) {
	if message.t == 0 {
		return nil, fmt.Errorf("invalid message type: %d", message.t)
	}

	data := make([]byte, len(message.d)+1)
	data[0] = byte(message.t)
	copy(data[1:], message.d)

	return data, nil
}

// NewHandshakeMessage creates a new handshake message.
func NewHandshakeMessage() *Message {
	return &Message{
		t: TypeHandshake,
		d: []byte{Version},
	}
}

// NewKeyboardReportMessage creates a new keyboard report message.
func NewKeyboardReportMessage(keys []byte, modifier uint8) *Message {
	return &Message{
		t: TypeKeyboardReport,
		d: append([]byte{modifier}, keys...),
	}
}

// NewKeyboardLedMessage creates a new keyboard LED message.
func NewKeyboardLedMessage(state usbgadget.KeyboardState) *Message {
	return &Message{
		t: TypeKeyboardLedState,
		d: []byte{state.Byte()},
	}
}

// NewKeydownStateMessage creates a new keydown state message.
func NewKeydownStateMessage(state usbgadget.KeysDownState) *Message {
	data := make([]byte, len(state.Keys)+1)
	data[0] = state.Modifier
	copy(data[1:], state.Keys)

	return &Message{
		t: TypeKeydownState,
		d: data,
	}
}

// NewSwitch2ProEnableMessage toggles controller mode for the active HID session.
func NewSwitch2ProEnableMessage(enabled bool) *Message {
	v := byte(0)
	if enabled {
		v = 1
	}
	return &Message{t: TypeSwitch2ProEnable, d: []byte{v}}
}

// NewSwitch2ProStateMessage creates a complete controller-state message.
func NewSwitch2ProStateMessage(state switch2pro.State) *Message {
	b := state.Buttons
	var mask uint32
	for i, pressed := range []bool{b.B, b.A, b.Y, b.X, b.R, b.ZR, b.Plus, b.RightStick, b.DDown, b.DRight, b.DLeft, b.DUp, b.L, b.ZL, b.Minus, b.LeftStick, b.Home, b.Capture, b.GR, b.GL, b.C} {
		if pressed {
			mask |= 1 << uint(i)
		}
	}
	data := make([]byte, 11)
	data[0], data[1], data[2] = byte(mask), byte(mask>>8), byte(mask>>16)
	binary.LittleEndian.PutUint16(data[3:5], uint16(state.LeftStick.X))
	binary.LittleEndian.PutUint16(data[5:7], uint16(state.LeftStick.Y))
	binary.LittleEndian.PutUint16(data[7:9], uint16(state.RightStick.X))
	binary.LittleEndian.PutUint16(data[9:11], uint16(state.RightStick.Y))
	return &Message{t: TypeSwitch2ProState, d: data}
}


// NewSwitch1ProEnableMessage toggles original Switch Pro Controller mode.
func NewSwitch1ProEnableMessage(enabled bool) *Message {
	value := byte(0)
	if enabled {
		value = 1
	}
	return &Message{t: TypeSwitch1ProEnable, d: []byte{value}}
}

// NewSwitch1ProStateMessage creates a complete original Switch controller state.
func NewSwitch1ProStateMessage(state switchpro.State) *Message {
	b := state.Buttons
	var mask uint32
	for i, pressed := range []bool{
		b.Y, b.X, b.B, b.A, b.RightSL, b.RightSR, b.R, b.ZR,
		b.Minus, b.Plus, b.RightStick, b.LeftStick, b.Home, b.Capture,
		b.DDown, b.DUp, b.DRight, b.DLeft, b.LeftSL, b.LeftSR, b.L, b.ZL,
	} {
		if pressed {
			mask |= 1 << uint(i)
		}
	}
	data := make([]byte, 11)
	data[0], data[1], data[2] = byte(mask), byte(mask>>8), byte(mask>>16)
	binary.LittleEndian.PutUint16(data[3:5], uint16(state.LeftStick.X))
	binary.LittleEndian.PutUint16(data[5:7], uint16(state.LeftStick.Y))
	binary.LittleEndian.PutUint16(data[7:9], uint16(state.RightStick.X))
	binary.LittleEndian.PutUint16(data[9:11], uint16(state.RightStick.Y))
	return &Message{t: TypeSwitch1ProState, d: data}
}

// NewKeyboardMacroStateMessage creates a new keyboard macro state message.
func NewKeyboardMacroStateMessage(state bool, run byte) *Message {
	data := []byte{0, run}
	if state {
		data[0] = 1
	}

	return &Message{
		t: TypeKeyboardMacroState,
		d: data,
	}
}
