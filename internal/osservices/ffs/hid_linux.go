//go:build linux

package ffs

import (
	"fmt"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// OpenHID opens the interrupt HID endpoints of a FunctionFS instance. It
// returns the existing Function type so lifecycle, poll, timeout and endpoint
// error handling remain identical to OS Services.
func OpenHID(dir string, report []byte, spareIN bool) (*Function, error) {
	f := &Function{ep0: -1, out: -1, in: -1, stop: -1}
	var err error
	if f.stop, err = unix.Eventfd(0, unix.EFD_CLOEXEC|unix.EFD_NONBLOCK); err != nil {
		return nil, fmt.Errorf("eventfd: %w", err)
	}
	if f.ep0, err = openFile(filepath.Join(dir, "ep0"), unix.O_RDWR); err != nil {
		f.Close()
		return nil, fmt.Errorf("open ep0: %w", err)
	}
	if _, err = retryEINTR(func() (int, error) { return unix.Write(f.ep0, HIDDescriptors(report, spareIN)) }); err != nil {
		f.Close()
		return nil, fmt.Errorf("write HID descriptors: %w", err)
	}
	if _, err = retryEINTR(func() (int, error) { return unix.Write(f.ep0, Strings()) }); err != nil {
		f.Close()
		return nil, fmt.Errorf("write HID strings: %w", err)
	}
	in := "ep2"
	if spareIN {
		in = "ep3"
	}
	if f.out, err = openFile(filepath.Join(dir, "ep1"), unix.O_RDWR|unix.O_NONBLOCK); err != nil {
		f.Close()
		return nil, fmt.Errorf("open HID OUT: %w", err)
	}
	if f.in, err = openFile(filepath.Join(dir, in), unix.O_RDWR|unix.O_NONBLOCK); err != nil {
		f.Close()
		return nil, fmt.Errorf("open HID IN: %w", err)
	}
	if f.aio, err = newAIOEndpoint(f.in, 64); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}
