# Switch 2 Pro Controller emulation

Status: in progress. The HID report encoder/descriptor, input-state engine, HID RPC state transport, and browser control panel are committed. The USB FunctionFS composite device and Switch 2 command responder are not implemented yet; the UI labels this as an experimental input preview.

## Scope

The controller panel now offers two targets: the original Nintendo Switch Pro Controller (Switch 1) and the Nintendo Switch 2 Pro Controller 2. They have separate protocol engines and RPC message types. The Switch 1 protocol foundation is not yet a complete emulator.

- Switch 2 Pro Controller 2 USB identity: VID `057e`, PID `2069`.
- Original Switch Pro Controller USB identity: VID `057e`, PID `2009`.
- No Joy-Con or Joy-Con 2 support, pairing, split-controller, or mouse mode.
- No Joy-Con 2 identities, pairing, split-controller, or mouse mode.
- Preserve the existing JetKVM keyboard, mouse, storage, audio, and OS Services functions.
- Provide a browser controller mode with selectable QWERTY/QWERTZ keyboard profiles, live button highlights, analog stick controls, mouse aiming, and an explicit enable/disable switch.
- Release every held input on mode exit, browser blur, data-channel close, and session replacement.

## Why this needs a composite USB implementation

The Switch 2 Pro Controller is not just a generic HID gamepad. Public reverse-engineering describes a composite USB device with:

1. HID interface 0 for gamepad input and output reports.
2. A vendor-specific bulk command interface 1 (bulk OUT endpoint 0x02 and bulk IN endpoint 0x82) used to initialize the controller and select/start report streaming.
3. HID input report IDs including native Pro report `0x09` and common report `0x05`; Pro Controller output report ID is `0x02`.

The current JetKVM gadget already has a FunctionFS external-function mechanism, but only one external function can currently be registered. OS Services uses that registration. The Switch 2 implementation must therefore extend the existing FunctionFS architecture or introduce a carefully designed multiplexed composite function; it must not overwrite OS Services registration or simply change the whole gadget's VID/PID.

A generic HID-only descriptor with Nintendo's VID/PID is insufficient: the console/host may wait for the vendor command interface and start-output command before sending or accepting controller traffic.

## Input model

The browser sends a complete controller state, not independent keypress pulses. The backend owns the authoritative state and serializes reports. State includes:

- Face buttons A/B/X/Y.
- D-pad up/down/left/right.
- L/R, ZL/ZR.
- L-stick and R-stick clicks.
- Plus, minus, Home, Capture.
- GL, GR, and C.
- Two 2-axis analog sticks.

The default keyboard profile should be configurable. Suggested starting layout:

- WASD: left stick.
- Mouse movement with pointer lock: right stick (short-lived deflection); arrow keys remain an alternative.
- J/K/L/I: B/A/Y/X.
- Q/E: L/R.
- U/O: ZL/ZR.
- Enter/Backspace: Plus/Minus.
- Space: L-stick click; Left Shift: R-stick click.
- Escape: Home; Tab: Capture.
- Additional configurable bindings for GL/GR/C.

The web UI must show the live state and allow analog stick movement with pointer/touch controls. Opposing digital directions cancel to neutral. Analog values are clamped and centered on release.

## Implemented groundwork

- `internal/switch2pro` defines the Switch 2 Pro Controller 2 VID/PID, report IDs, descriptor, 64-byte input report encoder/decoder, button bitmap, and packed 12-bit sticks.
- `internal/switchpro` adds the original Switch Pro Controller USB identity, 49-byte 0x30 report encoder/decoder, 12-bit stick packing, initial 0x81 identity packet, a partial 0x80/0x01 handshake responder, and stale-input neutralization.
- HID RPC message types `0x0D` (Switch 1 state) and `0x0E` (Switch 1 enable/disable) carry the same browser control state to the original-controller engine.
- The controller panel lets the user choose Switch 1 Pro Controller or Switch 2 Pro Controller 2 while retaining the same keyboard layout and mouse controls.
- The engine coalesces complete state snapshots and neutralizes stale held inputs after 225 ms.
- HID RPC message types `0x0B` (state) and `0x0C` (enable/disable) carry browser state to the backend.
- The device page has a Pro Controller mode panel with QWERTY/QWERTZ profile selection, live button display, WASD left-stick movement, arrow-key or pointer-locked mouse right-stick movement, mouse-button A/B/C mappings, and pointer/touch button controls.
- The panel explicitly warns that USB transport and complete console handshakes are still pending.
- Switch 1 additionally requires the console setting **Pro Controller Wired Communication** to be enabled.

## Switch 1-specific remaining work

- Add the full 203-byte Switch Pro HID report descriptor and a FunctionFS HID interface with interrupt IN/OUT endpoints.
- Implement the full SPI flash calibration/config image and exact replies for all initialization/subcommands.
- Stream 0x30 reports only after the Switch 1 handshake completes; implement IMU frames, player LEDs, and rumble output handling.
- Validate USB enumeration and the wired-communication setting on a physical Switch 1.

## Protocol and lifecycle requirements

- Implement and test the vendor command handshake and acknowledgement handling before exposing the mode as available.
- Verify report IDs, lengths, offsets, counters, and stick packing against public captures and physical Switch 2 hardware.
- Implement controller output report handling for host-driven rumble and LED commands where supported.
- Generate stable synthetic sensor samples only if the Switch 2 requires them; do not claim physical gyro fidelity from keyboard input.
- Keep report scheduling bounded and non-blocking; coalesce stale browser state rather than queueing an unbounded backlog.
- Clear state on disconnect/rebind and emit a neutral report before stopping.
- Reject malformed state packets and enforce a bounded update rate.

## Acceptance tests

1. Unit tests for report encoding: neutral state, each button, simultaneous buttons, D-pad combinations, stick extrema, center, and counter rollover.
2. Unit tests for command framing, response matching, timeout, and retry behavior.
3. FunctionFS tests for descriptor ordering, endpoint allocation, start/stop, and coexistence with OS Services.
4. UI tests for keydown/keyup, repeated keys, focus loss, browser blur, pointer/touch stick release, and disconnect cleanup.
5. Hardware acceptance on a Switch 2: enumerate as Pro Controller 2, complete initialization, appear in controller settings, pass all button/stick checks, and validate rumble/LED output.
6. Regression test that existing KVM keyboard/mouse and OS Services continue to work when controller mode is disabled and enabled.
7. Hardware acceptance on a Switch 1 with Pro Controller Wired Communication enabled.

## Reverse-engineering references

These are community reverse-engineering references, not official Nintendo specifications:

- https://github.com/novakpetya/linux-switch2/blob/main/PROTOCOL.md
- https://github.com/joshbirnholz/switch2-pico
- https://github.com/XenuIsWatching/hid-nintendo2-dkms

Protocol details can vary by firmware. Hardware validation is required before describing this feature as complete.
