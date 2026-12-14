package kvm

import (
	"errors"
	"sync"

	"github.com/jetkvm/kvm/internal/switch2pro"
	"github.com/jetkvm/kvm/internal/switchpro"
	"github.com/jetkvm/kvm/internal/usbgadget"
)

type switchControllerMode byte

const (
	switchControllerOff switchControllerMode = iota
	switchController1
	switchController2
)

var errControllerTransportUnavailable = errors.New("Switch controller USB transport is unavailable on this platform")

type switchControllerService struct {
	mu      sync.RWMutex
	mode    switchControllerMode
	enabled bool
}

var switchController = &switchControllerService{}

func initSwitchController() {
	usbgadget.RegisterExternalFunction(usbgadget.ExternalFunction{
		Key: "switch_controller", Instance: "switch_controller", Order: 6000,
		Prepare: prepareSwitchController, Release: releaseSwitchController,
		Enabled: func() bool { return switchController.isEnabled() },
	})
}

func (s *switchControllerService) isEnabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.enabled
}
func (s *switchControllerService) currentMode() switchControllerMode {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.mode
}

func (s *switchControllerService) setEnabled(mode switchControllerMode, enabled bool) {
	s.mu.Lock()
	s.mode, s.enabled = mode, enabled
	s.mu.Unlock()
	// Exactly one engine owns the browser state and USB identity at a time.
	switch1ProEngine.SetEnabled(enabled && mode == switchController1)
	switch2ProEngine.SetEnabled(enabled && mode == switchController2)
	if gadget != nil {
		if enabled {
			product := "0x2069"
			productName := "Switch 2 Pro Controller"
			deviceVersion := "0x0200"
			if mode == switchController1 {
				product, productName, deviceVersion = "0x2009", "Pro Controller", "0x0210"
			}
			gadget.SetControllerIdentity(&usbgadget.ControllerIdentity{VendorID: "0x057e", ProductID: product, DeviceVersion: deviceVersion, Manufacturer: "Nintendo Co., Ltd.", Product: productName})
		} else {
			gadget.SetControllerIdentity(nil)
		}
		go func() {
			if err := gadget.UpdateGadgetConfig(); err != nil {
				logger.Warn().Err(err).Msg("failed to reconfigure Switch controller USB function")
			}
		}()
	}
}

func setSwitchControllerEnabled(mode switchControllerMode, enabled bool) {
	switchController.setEnabled(mode, enabled)
}

func (s *switchControllerService) enabledEngine() (switchControllerMode, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.mode, s.enabled
}

func initSwitchControllerReport(mode switchControllerMode) ([]byte, bool) {
	switch mode {
	case switchController1:
		r, ok := switch1ProEngine.OnAttach()
		return r[:], ok
	case switchController2:
		r, ok := switch2ProEngine.OnAttach()
		return r[:], ok
	default:
		return nil, false
	}
}

func handleSwitchControllerOutput(mode switchControllerMode, data []byte) ([]byte, bool) {
	switch mode {
	case switchController1:
		r, ok := switch1ProEngine.HandleOutput(data)
		return r[:], ok
	case switchController2:
		r, ok := switch2ProEngine.HandleOutput(data)
		return r[:], ok
	default:
		return nil, false
	}
}

func nextSwitchControllerReport(mode switchControllerMode) ([]byte, bool) {
	switch mode {
	case switchController1:
		r, ok := switch1ProEngine.NextInputReport()
		return r[:], ok
	case switchController2:
		r, ok := switch2ProEngine.NextReport()
		return r[:], ok
	default:
		return nil, false
	}
}
