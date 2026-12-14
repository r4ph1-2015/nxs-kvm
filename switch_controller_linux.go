//go:build linux

package kvm

import (
	"errors"
	"sync"
	"time"

	"github.com/jetkvm/kvm/internal/osservices/ffs"
	"github.com/jetkvm/kvm/internal/switch2pro"
	"github.com/jetkvm/kvm/internal/switchpro"
)

const switchControllerFFSDir = "/dev/ffs-switch-controller"

var switchControllerTransport struct {
	sync.Mutex
	fn   *ffs.Function
	stop chan struct{}
	done sync.WaitGroup
}

func prepareSwitchController(spareIN bool) error {
	mode, enabled := switchController.enabledEngine()
	if !enabled || mode == switchControllerOff {
		return errors.New("Switch controller is disabled")
	}
	if err := ffs.Mount(switchControllerFFSDir, "switch_controller"); err != nil {
		return err
	}
	switchControllerTransport.Lock()
	hasExisting := switchControllerTransport.fn != nil
	switchControllerTransport.Unlock()
	if hasExisting {
		if err := releaseSwitchController(); err != nil {
			return err
		}
	}
	var descriptor []byte
	if mode == switchController1 {
		descriptor = switchproDescriptor()
	} else {
		descriptor = switch2proDescriptor()
	}
	fn, err := ffs.OpenHID(switchControllerFFSDir, descriptor, spareIN)
	if err != nil {
		return err
	}
	switchControllerTransport.Lock()
	switchControllerTransport.fn = fn
	stop := make(chan struct{})
	switchControllerTransport.stop = stop
	switchControllerTransport.done.Add(3)
	switchControllerTransport.Unlock()
	go switchControllerEvents(mode, fn, stop)
	go switchControllerInput(mode, fn, stop)
	go switchControllerOutput(mode, fn, stop)
	return nil
}

func releaseSwitchController() error {
	switchControllerTransport.Lock()
	fn, stop := switchControllerTransport.fn, switchControllerTransport.stop
	switchControllerTransport.fn, switchControllerTransport.stop = nil, nil
	if stop != nil {
		close(stop)
	}
	if fn != nil {
		fn.Interrupt()
	}
	switchControllerTransport.Unlock()
	switchControllerTransport.done.Wait()
	if fn != nil {
		fn.Close()
	}
	return nil
}

func switchproDescriptor() []byte  { return switchpro.HIDReportDescriptor() }
func switch2proDescriptor() []byte { return switch2pro.HIDReportDescriptor() }

func switchControllerEvents(mode switchControllerMode, fn *ffs.Function, stop <-chan struct{}) {
	defer switchControllerTransport.done.Done()
	for {
		select {
		case <-stop:
			return
		default:
		}
		events, err := fn.ReadEvents()
		if err != nil {
			return
		}
		for _, event := range events {
			switch event.Type {
			case ffs.EventEnable:
				if report, ok := initSwitchControllerReport(mode); ok {
					switchControllerQueue(report)
				}
			case ffs.EventSetup:
				// GET_REPORT is served with the most recent neutral/actual report;
				// all unsupported control requests are stalled explicitly.
				if event.Setup.In() && event.Setup.Request == 0x01 {
					if report, ok := nextSwitchControllerReport(mode); ok {
						_ = fn.Reply(report)
					} else {
						_ = fn.Stall(event.Setup)
					}
				} else if event.Setup.Request == 0x0a || event.Setup.Request == 0x0b {
					_ = fn.Reply(nil)
				} else {
					_ = fn.Stall(event.Setup)
				}
			}
		}
	}
}

func switchControllerInput(mode switchControllerMode, fn *ffs.Function, stop <-chan struct{}) {
	defer switchControllerTransport.done.Done()
	buf := make([]byte, 64)
	for {
		select {
		case <-stop:
			return
		default:
		}
		n, err := fn.Read(buf)
		if err == nil {
			if response, ok := handleSwitchControllerOutput(mode, buf[:n]); ok {
				switchControllerQueue(response)
			}
			continue
		}
		if errors.Is(err, errControllerTransportUnavailable) {
			return
		}
		// FunctionFS reports EAGAIN while detached. A bounded delay prevents a
		// reconnect from turning into a busy loop without delaying normal input.
		select {
		case <-stop:
			return
		case <-time.After(10 * time.Millisecond):
		}
	}
}

var switchControllerQueueCh = make(chan []byte, 32)

func switchControllerQueue(data []byte) {
	select {
	case switchControllerQueueCh <- append([]byte(nil), data...):
	default:
	}
}

func switchControllerOutput(mode switchControllerMode, fn *ffs.Function, stop <-chan struct{}) {
	defer switchControllerTransport.done.Done()
	ticker := time.NewTicker(15 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case data := <-switchControllerQueueCh:
			_, _ = fn.Write(data, 100*time.Millisecond)
		case <-ticker.C:
			if data, ok := nextSwitchControllerReport(mode); ok {
				_, _ = fn.Write(data, 100*time.Millisecond)
			}
		}
	}
}
