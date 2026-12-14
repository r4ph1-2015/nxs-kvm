package usbgadget

import (
	"errors"
	"os"
	"path"
	"sync"
	"syscall"
)

// ExternalFunction is a gadget function whose driver runs in user space
// (FunctionFS). Its driver must have written its descriptors before the
// gadget binds to the UDC, or the bind fails for every function. So the
// gadget links the function only after Prepare succeeded, and leaves it out
// of the configuration otherwise.
type ExternalFunction struct {
	// Key names the function in the gadget configuration.
	Key string
	// Instance is the FunctionFS instance: functions/ffs.<Instance>.
	Instance string
	// Order places the function among the others, which decides its
	// interface numbers.
	Order uint
	// Prepare readies the driver for the instance (mounts it and writes the
	// descriptors). The gadget calls it before every configuration; it
	// returns at once when the driver is ready. With spareIN the
	// descriptors declare one IN endpoint that nothing uses before the
	// function's own IN endpoint (externalNeedsSpareIN). spareIN changes
	// only after a Release.
	Prepare func(spareIN bool) error
	// Release closes the driver's files of the instance, so that the next
	// Prepare can write other descriptors. The gadget calls it with the
	// gadget detached from the UDC. After an error the driver still holds
	// the instance open, and the gadget calls Release again before the next
	// Prepare.
	Release func() error
	// MSOSDescriptors turns on the Microsoft OS 1.0 descriptors of the
	// gadget, which a FunctionFS function fills.
	MSOSDescriptors bool
	// Enabled reports whether the gadget has the function. While it reports
	// false, the driver does not hold the instance and the gadget is the
	// gadget without an external function. Nil means always.
	Enabled func() bool
}

var (
	externalFunctionLock sync.Mutex
	externalFunction     *ExternalFunction
	externalFunctions    []*ExternalFunction
)

// RegisterExternalFunction registers the external function before
// NewUsbGadget.
func RegisterExternalFunction(f ExternalFunction) {
	externalFunctionLock.Lock()
	defer externalFunctionLock.Unlock()
	copy := f
	externalFunctions = append(externalFunctions, &copy)
	externalFunction = &copy
}

func registeredExternalFunction() *ExternalFunction {
	externalFunctionLock.Lock()
	defer externalFunctionLock.Unlock()
	return externalFunction
}

func registeredExternalFunctions() []*ExternalFunction {
	externalFunctionLock.Lock()
	defer externalFunctionLock.Unlock()
	if len(externalFunctions) == 0 && externalFunction != nil {
		return []*ExternalFunction{externalFunction}
	}
	return append([]*ExternalFunction(nil), externalFunctions...)
}

func externalFunctionForKey(key string) *ExternalFunction {
	for _, f := range registeredExternalFunctions() {
		if f != nil && f.Key == key {
			return f
		}
	}
	return nil
}

func (f *ExternalFunction) configItem() gadgetConfigItem {
	name := "ffs." + f.Instance
	return gadgetConfigItem{
		order:      f.Order,
		device:     f.Key,
		path:       []string{"functions", name},
		configPath: []string{name},
	}
}

// Microsoft OS 1.0 descriptors: the vendor code of the OS feature requests
// and the signature in string descriptor 0xEE.
const (
	msOSVendorCode = "0xcd"
	msOSSignature  = "MSFT100"
)

// externalNeedsSpareIN reports whether the external function's descriptors
// need a spare IN endpoint before the function's own, which is the only IN
// endpoint it uses. Without the spare, that endpoint has the number after
// the IN endpoints of the functions before it; the spare takes that number
// and moves the function's endpoint to the next one. The numbers after 6
// and 8 are reliable.
func (u *UsbGadget) externalNeedsSpareIN() bool {
	_, spare, _ := u.assignEndpoints(u.layoutFunctions(u.effectiveDevices, true, u.layout), true)
	return spare
}

func (u *UsbGadget) externalNeedsSpareINFor(key string) bool {
	functions := u.layoutFunctions(u.effectiveDevices, true, u.layout)
	next := 1
	for _, planned := range functions {
		f := externalFunctionForKey(planned.key)
		needsSpare := f != nil && unreliableINEndpoint(next)
		if f != nil && planned.key == key {
			return needsSpare
		}
		if needsSpare {
			next++
		}
		for range planned.in {
			next++
		}
	}
	return false
}

// releaseExternalFunction detaches the gadget from the UDC and has the
// driver close the instance. With the gadget detached the kernel has
// unbound the function: I/O that waited on its endpoints has ended, and the
// last close of its files does not make the kernel unregister a bound
// gadget. The caller holds configLock and has excluded HID access
// (withHIDRebind); the configuration that follows attaches the gadget again.
func (u *UsbGadget) releaseExternalFunction(f *ExternalFunction) error {
	if f.Release == nil {
		return errors.New("the external function has no Release")
	}
	// As for a rebind: no HID descriptor stays open over the unbind, and the
	// host session ends before the functions shut down.
	u.ResetHIDFiles()
	_ = softDisconnect(u.udc)
	err := os.WriteFile(path.Join(u.kvmGadgetPath, "UDC"), []byte("\n"), 0o644)
	// ENODEV: the gadget is not attached.
	if err != nil && !errors.Is(err, syscall.ENODEV) {
		u.log.Warn().Err(err).Msg("cannot detach the gadget from the UDC")
	}
	return f.Release()
}

// prepareExternalFunction creates the external function's instance and runs
// its Prepare, after a Release when the descriptors must change. It reports
// whether the function can be linked. The caller holds configLock and has
// excluded HID access (withHIDRebind).
func (u *UsbGadget) prepareExternalFunction() bool {
	anyReady := false
	for _, f := range registeredExternalFunctions() {
		if f == nil || u.configMap[f.Key].device == "" {
			continue
		}
		ready := u.prepareOneExternalFunction(f)
		if u.externalReadyByKey != nil {
			u.externalReadyByKey[f.Key] = ready
		}
		if ready {
			anyReady = true
		}
	}
	// Keep the legacy fields meaningful for existing tests and callers.
	u.externalReady, u.externalPrepared = anyReady, anyReady
	return anyReady
}

func (u *UsbGadget) prepareOneExternalFunction(f *ExternalFunction) bool {
	if f.Enabled != nil && !f.Enabled() {
		u.dropExternalFunction(f)
		return false
	}
	spareIN := u.externalNeedsSpareINFor(f.Key)
	prepared := u.externalPreparedByKey != nil && u.externalPreparedByKey[f.Key]
	mustRelease := u.externalMustReleaseByKey != nil && u.externalMustReleaseByKey[f.Key]
	oldSpare := u.externalSpareINByKey != nil && u.externalSpareINByKey[f.Key]
	if prepared && (mustRelease || oldSpare != spareIN) {
		if err := u.releaseExternalFunction(f); err != nil {
			if u.externalMustReleaseByKey != nil {
				u.externalMustReleaseByKey[f.Key] = true
			}
			u.log.Warn().Err(err).Str("function", f.Key).Msg("cannot release the external function; leaving it out of the gadget")
			return false
		}
		if u.externalPreparedByKey != nil {
			u.externalPreparedByKey[f.Key] = false
		}
		if u.externalMustReleaseByKey != nil {
			u.externalMustReleaseByKey[f.Key] = false
		}
		u.log.Info().Str("function", f.Key).Bool("spare_in", spareIN).Msg("external function released for new descriptors")
	}
	// At boot configfs is not mounted yet; the transaction would mount it,
	// but the instance must exist before the transaction links it.
	if _, err := os.Stat(gadgetPath); err != nil {
		if err := mountConfigFS(configFSPath); err != nil {
			u.log.Warn().Err(err).Str("function", f.Key).Msg("cannot mount configfs for the external function")
			return false
		}
	}
	dir := path.Join(u.kvmGadgetPath, "functions", "ffs."+f.Instance)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		u.log.Warn().Err(err).Str("function", f.Key).Msg("cannot create the external function instance")
		return false
	}
	if err := f.Prepare(spareIN); err != nil {
		u.log.Warn().Err(err).Str("function", f.Key).Msg("external function not ready; leaving it out of the gadget")
		return false
	}
	if u.externalPreparedByKey != nil {
		u.externalPreparedByKey[f.Key] = true
	}
	if u.externalSpareINByKey != nil {
		u.externalSpareINByKey[f.Key] = spareIN
	}
	if f.MSOSDescriptors {
		if err := u.enableMSOSDescriptors(); err != nil {
			u.log.Warn().Err(err).Msg("cannot turn on the Microsoft OS descriptors")
		}
	}
	return true
}

// dropExternalFunction has the driver close the instance of a function that
// is switched off, and turns the Microsoft OS descriptors off again.
func (u *UsbGadget) dropExternalFunction(f *ExternalFunction) {
	prepared := u.externalPrepared
	if u.externalPreparedByKey != nil {
		prepared = u.externalPreparedByKey[f.Key]
	}
	if prepared {
		if err := u.releaseExternalFunction(f); err != nil {
			if u.externalMustReleaseByKey != nil {
				u.externalMustReleaseByKey[f.Key] = true
			}
			u.log.Warn().Err(err).Str("function", f.Key).Msg("cannot release the external function")
		} else {
			u.externalPrepared = false
			if u.externalPreparedByKey != nil {
				u.externalPreparedByKey[f.Key] = false
			}
			if u.externalMustReleaseByKey != nil {
				u.externalMustReleaseByKey[f.Key] = false
			}
			u.log.Info().Str("function", f.Key).Msg("external function released: it is switched off")
		}
	}
	if !f.MSOSDescriptors {
		return
	}
	use := path.Join(u.kvmGadgetPath, "os_desc", "use")
	if current, err := os.ReadFile(use); err == nil && trimNewline(string(current)) == "1" {
		if err := os.WriteFile(use, []byte("0"), 0o644); err != nil {
			u.log.Warn().Err(err).Msg("cannot turn off the Microsoft OS descriptors")
		}
	}
}

// Windows asks a device for its Microsoft OS descriptors once per vendor ID,
// product ID and bcdDevice. The gadget with the external function has
// another bcdDevice than the gadget without it, so Windows asks again when
// the function comes or goes.
const externalDeviceRevision = "0x0101"

// setExternalDeviceRevision gives the gadget the bcdDevice for its state:
// with the external function linked, or without it.
func (u *UsbGadget) setExternalDeviceRevision() {
	if u.externalReadyByKey != nil && u.externalReadyByKey["switch_controller"] {
		// Nintendo's bcdDevice is part of the controller identity; the
		// Windows/WinUSB revision used by OS Services must not overwrite it.
		return
	}
	msos := false
	for _, f := range registeredExternalFunctions() {
		if f != nil && f.MSOSDescriptors {
			msos = true
			break
		}
	}
	if !msos {
		return
	}
	revision := defaultGadgetConfig["base"].attrs["bcdDevice"]
	if u.externalReady {
		revision = externalDeviceRevision
	}
	u.configMap["base"].attrs["bcdDevice"] = revision
}

// enableMSOSDescriptors turns on the gadget's Microsoft OS 1.0 descriptors
// for configuration c.1.
func (u *UsbGadget) enableMSOSDescriptors() error {
	osDesc := path.Join(u.kvmGadgetPath, "os_desc")
	if err := os.MkdirAll(u.configC1Path, 0o755); err != nil {
		return err
	}
	for name, value := range map[string]string{
		"b_vendor_code": msOSVendorCode,
		"qw_sign":       msOSSignature,
		"use":           "1",
	} {
		file := path.Join(osDesc, name)
		if current, err := os.ReadFile(file); err == nil && trimNewline(string(current)) == value {
			continue
		}
		if err := os.WriteFile(file, []byte(value), 0o644); err != nil {
			return err
		}
	}
	link := path.Join(osDesc, "c.1")
	if _, err := os.Lstat(link); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.Symlink(u.configC1Path, link)
}

func trimNewline(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
