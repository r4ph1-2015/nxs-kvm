package switchpro

import (
	"crypto/rand"
	"errors"
	"sync"
	"time"
)

var ErrDisabled = errors.New("Switch Pro Controller mode is disabled")

// Engine owns Switch 1 Pro input state and the USB initialization state.
// USB I/O is left to a dedicated FunctionFS HID transport.
type Engine struct {
	mu                   sync.RWMutex
	enabled, ready       bool
	state                State
	counter, packetCount byte
	lastUpdate           time.Time
	mac                  [6]byte
}

func NewEngine() *Engine {
	engine := &Engine{}
	_, _ = rand.Read(engine.mac[:])
	engine.mac[0] = (engine.mac[0] | 0x02) & 0xfe
	return engine
}

func (e *Engine) SetEnabled(enabled bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.enabled = enabled
	e.ready = false
	e.state = State{}
	e.lastUpdate = time.Now()
}

func (e *Engine) Enabled() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.enabled
}

func (e *Engine) Ready() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.enabled && e.ready
}

func (e *Engine) Update(state State) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.enabled {
		return ErrDisabled
	}
	e.state = state
	e.lastUpdate = time.Now()
	return nil
}

// OnAttach returns the unsolicited 0x81 device-info report that starts initialization.
func (e *Engine) OnAttach() ([64]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	var report [64]byte
	if !e.enabled {
		return report, false
	}
	report[0] = InputInitReply
	report[1] = 0x01
	report[3] = 0x03 // Pro Controller device type.
	for i := 0; i < 6; i++ {
		report[4+i] = e.mac[5-i]
	}
	return report, true
}

// HandleOutput handles host reports 0x80, 0x01 and 0x10. The returned packet
// includes its report ID and 63-byte payload.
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
		response[0] = InputInitReply
		response[1] = data[1]
		switch data[1] {
		case 0x01:
			response[3] = 0x03
			for i := 0; i < 6; i++ {
				response[4+i] = e.mac[5-i]
			}
		case 0x02:
			copy(response[1:], data[1:])
		case 0x04:
			e.ready = true
		}
		return response, true

	case OutputSubcommand:
		// The first ten bytes after report ID are packet number and rumble data.
		if len(data) <= 11 {
			return response, false
		}
		e.packetCount++
		response[0] = InputSubcommandReply
		response[1] = e.packetCount
		response[2] = 0x80 // Acknowledge the subcommand.
		response[3] = data[11]

		switch data[11] {
		case 0x02: // Request device information.
			info := []byte{
				0x03, 0x48, 0x03, 0x02,
				e.mac[5], e.mac[4], e.mac[3], e.mac[2], e.mac[1], e.mac[0],
				0x03, 0x02, 0x00, 0x00,
			}
			copy(response[4:18], info)
		case 0x03:
			// The HID transport records the requested input mode.
		case 0x10:
			// SPI calibration/config response needs a complete flash image.
		case 0x04, 0x30, 0x40, 0x48:
			// Acknowledged; real elapsed-time, player-light, IMU and vibration
			// behavior still needs to be implemented.
		}
		return response, true

	case OutputRumble:
		return response, false
	default:
		return response, false
	}
}

// NextInputReport streams the standard report only after the host enables USB HID.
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
