package switchpro

import (
	"crypto/rand"
	"errors"
	"sync"
	"time"
)

var ErrDisabled = errors.New("Switch Pro Controller mode is disabled")

type Engine struct {
	mu                           sync.RWMutex
	enabled, ready               bool
	state                        State
	counter, packetCount         byte
	lastUpdate                   time.Time
	mac                          [6]byte
	spi                          spiImage
	playerLED                    byte
	imuEnabled, vibrationEnabled bool
	rumble                       [8]byte
}

func NewEngine() *Engine {
	e := &Engine{spi: newSPIImage()}
	_, _ = rand.Read(e.mac[:])
	e.mac[0] = (e.mac[0] | 2) & 0xfe
	return e
}

func (e *Engine) SetEnabled(enabled bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.enabled, e.ready = enabled, false
	e.state = State{}
	e.counter, e.packetCount = 0, 0
	e.playerLED, e.imuEnabled, e.vibrationEnabled = 0, false, false
	e.rumble = [8]byte{}
	e.lastUpdate = time.Now()
}

func (e *Engine) Enabled() bool { e.mu.RLock(); defer e.mu.RUnlock(); return e.enabled }
func (e *Engine) Ready() bool   { e.mu.RLock(); defer e.mu.RUnlock(); return e.enabled && e.ready }

func (e *Engine) Update(state State) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.enabled {
		return ErrDisabled
	}
	e.state, e.lastUpdate = state, time.Now()
	return nil
}

// OnAttach is the unsolicited 0x81 report that starts the original USB
// controller handshake. The MAC is reversed in this report by the protocol.
func (e *Engine) OnAttach() ([64]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var report [64]byte
	if !e.enabled {
		return report, false
	}
	report[0], report[1], report[3] = InputInitReply, 1, 3
	for i := 0; i < 6; i++ {
		report[4+i] = e.mac[5-i]
	}
	return report, true
}

// HandleOutput implements the USB init, subcommand and rumble reports. All
// reports are length checked because FunctionFS can deliver short packets on
// detach and a malformed packet must never alter controller state.
func (e *Engine) HandleOutput(data []byte) ([64]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var response [64]byte
	if !e.enabled || len(data) == 0 {
		return response, false
	}
	switch data[0] {
	case OutputInit:
		if len(data) < 2 {
			return response, false
		}
		response[0], response[1] = InputInitReply, data[1]
		switch data[1] {
		case 0x01:
			response[3] = 3
			for i := 0; i < 6; i++ {
				response[4+i] = e.mac[5-i]
			}
		case 0x02, 0x03:
			response[1] = data[1]
		case 0x04:
			e.ready = true
		default:
			return [64]byte{}, false
		}
		return response, true
	case OutputRumble:
		if len(data) < 10 {
			return response, false
		}
		copy(e.rumble[:], data[2:10])
		return response, true
	case OutputSubcommand:
		if len(data) < 11 || data[10] == 0 {
			return response, false
		}
		e.packetCount++
		response[0], response[1], response[2] = InputSubcommandReply, e.packetCount, 0x91
		response[13], response[14] = 0x80, data[10]
		switch data[10] {
		case 0x02:
			info := []byte{0x03, 0x48, 0x03, 0x02, e.mac[5], e.mac[4], e.mac[3], e.mac[2], e.mac[1], e.mac[0], 0x03, 0x02, 0, 0}
			copy(response[15:], info)
		case 0x03:
			if len(data) < 12 {
				return [64]byte{}, false
			}
			e.ready = data[11] == InputReportID || data[11] == 0x30
		case 0x04:
			response[13] = 0x83
		case 0x10:
			if len(data) < 19 {
				return [64]byte{}, false
			}
			address := uint16(data[11]) | uint16(data[12])<<8
			length := data[17]
			if length > 49 {
				length = 49
			}
			response[13] = 0x90
			response[15], response[16], response[18] = byte(address), byte(address>>8), length
			copy(response[20:], e.spi.read(address, length))
		case 0x30:
			if len(data) < 12 {
				return [64]byte{}, false
			}
			e.playerLED = data[11]
		case 0x31:
			response[15] = e.playerLED
		case 0x38:
		case 0x40:
			if len(data) < 12 {
				return [64]byte{}, false
			}
			e.imuEnabled = data[11] != 0
		case 0x48:
			if len(data) < 12 {
				return [64]byte{}, false
			}
			e.vibrationEnabled = data[11] != 0
			response[13] = 0x82
		default:
			response[15] = 0x03
		}
		return response, true
	default:
		return response, false
	}
}

func (e *Engine) PlayerLED() byte { e.mu.RLock(); defer e.mu.RUnlock(); return e.playerLED }
func (e *Engine) Rumble() [8]byte { e.mu.RLock(); defer e.mu.RUnlock(); return e.rumble }

func (e *Engine) NextInputReport() ([InputReportSize]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.enabled || !e.ready {
		return [InputReportSize]byte{}, false
	}
	if time.Since(e.lastUpdate) > 225*time.Millisecond {
		e.state = State{}
	}
	e.counter++
	return EncodeInputReport(e.state, e.counter), true
}
