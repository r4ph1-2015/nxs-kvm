# Nintendo Switch 2 Pro Controller 2

JetKVM exposes Switch 2 mode as a USB HID FunctionFS function with Nintendo’s
identity `VID 057e`, `PID 2069` and the 97-byte report descriptor currently
used by the public Switch 2 controller research. The supported report IDs are
common input `0x05`, Pro input `0x09`, and output `0x02`; input transfers are
64 bytes including the report ID.

The engine encodes all Pro Controller 2 digital inputs, including `C`, `GL`
and `GR`, and two packed 12-bit sticks. It includes the controller power byte,
counter, report-mode startup handling, LED state, rumble payload capture, a
225 ms input watchdog, and strict report length/ID validation. Unsupported
output commands are rejected rather than answered with a generic success.

## USB transport and coexistence

The controller is linked as its own FunctionFS HID interface with interrupt IN
and OUT endpoints. OS Services continues to use its existing bulk vendor
FunctionFS interface. The USB gadget now registers multiple external functions
and computes endpoint allocation for the active set, preserving keyboard,
mouse, storage, audio, and OS Services behavior when controller mode is off.

Enabling a mode changes the composite gadget identity and triggers a controlled
USB re-enumeration. Disabling it restores the JetKVM identity. Endpoint limits
are checked before the gadget binds; if the requested combination cannot fit,
controller emulation is not linked and the failure is logged.

## Browser controls

The browser panel supports switching between Switch 1 and Switch 2, QWERTY or
QWERTZ layouts, WASD left-stick control, arrow-key or pointer-lock mouse
right-stick control, button mappings, and live release on keyup, blur, pointer
lock exit, mode switch, close, and RPC teardown. Switch 2 maps `F1`, `F2`, and
`C` to `GL`, `GR`, and `C` respectively.

## Limitations and verification

The Switch 2 USB command protocol is less completely documented publicly than
the original controller protocol. The implementation therefore only responds
to the documented startup/report-selection and LED paths and leaves unknown
commands stalled. It does not implement Joy-Con or Joy-Con 2.

Protocol and descriptor tests run on the host. FunctionFS lifecycle tests and
USB endpoint recovery require Linux gadget hardware. This MacBook cannot
validate enumeration, Nintendo’s acceptance flow, rumble/LED behavior on a
console, or the JetKVM endpoint controller, so those remain explicit hardware
acceptance checks.
