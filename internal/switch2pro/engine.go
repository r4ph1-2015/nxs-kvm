package switch2pro

import (
	"errors"
	"sync"
	"time"
)

var ErrDisabled = errors.New("Switch 2 Pro Controller mode is disabled")

// Engine is the session-safe input-state owner used by the USB report worker.
// Update coalesces browser updates: the USB worker always reads the latest
// complete state instead of accumulating stale key events.
type Engine struct {
	mu             sync.RWMutex
	enabled, ready bool
	state          State
	counter        uint8
	packetCount    uint8
	playerLED      byte
	vibration      [8]byte
	lastUpdate     time.Time
}

// NewEngine creates a disabled controller input engine.
func NewEngine() *Engine { return &Engine{} }

// SetEnabled changes controller mode and releases all inputs when disabled.
func (e *Engine) SetEnabled(enabled bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.enabled = enabled
	e.ready = false
	e.counter = 0
	e.packetCount = 0
	e.lastUpdate = time.Now()
	if !enabled {
		e.state = State{}
	}
}

// Enabled reports whether controller mode is active.
func (e *Engine) Enabled() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.enabled
}

// Update replaces the latest complete state. It rejects updates while disabled.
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

// Ready reports whether the Switch has completed the report-mode negotiation.
func (e *Engine) Ready() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.enabled && e.ready
}

// OnAttach returns the first common input report. It is intentionally valid
// before report-mode negotiation; the console uses it to discover the HID
// function and then sends output report 0x02.
func (e *Engine) OnAttach() ([InputReportSize]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var report [InputReportSize]byte
	if !e.enabled {
		return report, false
	}
	report[0] = ReportIDCommon
	report[2] = 0x27
	report[11] = 0x30
	return report, true
}

// HandleOutput validates a Switch 2 output report and handles the public USB
// startup/report-selection commands. Unsupported commands are rejected rather
// than answered with a fabricated acknowledgement.
func (e *Engine) HandleOutput(data []byte) ([InputReportSize]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var response [InputReportSize]byte
	if !e.enabled || len(data) != InputReportSize || data[0] != ReportIDOutput {
		return response, false
	}
	e.packetCount++
	copy(e.vibration[:], data[2:10])
	// Switch 2 uses a command byte in the output payload. Firmware versions
	// observed in the public research use either the short command at byte 1
	// or the Switch-family subcommand slot at byte 10; accept both layouts but
	// only act on documented startup/LED commands.
	cmd := data[1]
	if data[10] == 0x0a || data[10] == 0x0d || data[10] == 0x30 {
		cmd = data[10]
	}
	switch cmd {
	case 0x0a, 0x0d: // select input report / initialise USB
		e.ready = true
		response[0] = ReportIDCommon
		response[1] = e.packetCount
		response[2] = 0x27
		response[11] = 0x30
		return response, true
	case 0x30: // player LEDs
		e.playerLED = data[11]
		e.ready = true
		response[0] = ReportIDCommon
		response[1] = e.packetCount
		response[2] = 0x27
		response[11] = 0x30
		return response, true
	default:
		return response, false
	}
}

// PlayerLED returns the last requested player LED bitfield.
func (e *Engine) PlayerLED() byte { e.mu.RLock(); defer e.mu.RUnlock(); return e.playerLED }

// Vibration returns the last eight-byte rumble payload.
func (e *Engine) Vibration() [8]byte { e.mu.RLock(); defer e.mu.RUnlock(); return e.vibration }

// NextReport returns the next 0x09 report. A caller should invoke it at the
// controller's report cadence only after the Switch 2 command handshake has
// requested streaming. It does not itself write to USB.
func (e *Engine) NextReport() ([InputReportSize]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.enabled || !e.ready {
		return [InputReportSize]byte{}, false
	}
	if time.Since(e.lastUpdate) > 225*time.Millisecond {
		e.state = State{}
	}
	e.counter++
	return EncodeProReport(e.state, e.counter), true
}
