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
	mu         sync.RWMutex
	enabled    bool
	state      State
	counter    uint8
	lastUpdate time.Time
}

// NewEngine creates a disabled controller input engine.
func NewEngine() *Engine { return &Engine{} }

// SetEnabled changes controller mode and releases all inputs when disabled.
func (e *Engine) SetEnabled(enabled bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.enabled = enabled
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

// NextReport returns the next 0x09 report. A caller should invoke it at the
// controller's report cadence only after the Switch 2 command handshake has
// requested streaming. It does not itself write to USB.
func (e *Engine) NextReport() ([InputReportSize]byte, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.enabled {
		return [InputReportSize]byte{}, false
	}
	if time.Since(e.lastUpdate) > 225*time.Millisecond {
		e.state = State{}
	}
	e.counter++
	return EncodeProReport(e.state, e.counter), true
}
