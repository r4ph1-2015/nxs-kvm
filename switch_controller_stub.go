//go:build !linux

package kvm

func prepareSwitchController(bool) error { return errControllerTransportUnavailable }
func releaseSwitchController() error     { return nil }
