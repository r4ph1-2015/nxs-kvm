# Original Nintendo Switch Pro Controller

JetKVM exposes this mode as a USB HID FunctionFS function with Nintendo’s
identity `VID 057e`, `PID 2009`. It uses the 203-byte Pro Controller report
descriptor and 64-byte reports:

- host output `0x80`: USB initialization;
- host output `0x01`: subcommand plus eight-byte rumble payload;
- host output `0x10`: rumble-only;
- device input `0x81`: initialization reply;
- device input `0x21`: subcommand reply;
- device input `0x30`: input state.

The protocol engine validates report IDs and lengths, provides a stable
locally-administered MAC, deterministic neutral SPI calibration/configuration
data, player-light and vibration state, packed 12-bit sticks, and a 225 ms
input watchdog. Calibration values are neutral synthetic values, not readings
from a physical controller.

## USB transport

The controller is a separate FunctionFS HID interface with interrupt IN and
OUT endpoints. OS Services remains its own vendor/bulk FunctionFS interface;
the gadget registry now supports both functions and keeps endpoint allocation
per function. The controller function is only linked when the browser has
enabled this mode. If endpoint allocation cannot fit the active JetKVM
functions, the controller is left disabled and the existing services remain
available.

The gadget temporarily uses Nintendo’s manufacturer/product strings while the
mode is active and restores the JetKVM identity when disabled. This causes a
normal USB re-enumeration, so the console should be connected after enabling
the mode.

## Nintendo Switch setting

On an original Nintendo Switch, enable **System Settings → Controllers and
Sensors → Pro Controller Wired Communication** before using the emulation.
This setting is required for the console to accept a wired Pro Controller.

## Browser controls

The controller panel supports Switch 1 and Switch 2 selection, QWERTY/QWERTZ
layouts, WASD left-stick control, arrow-key right-stick control, pointer-lock
mouse aiming, mouse button mappings, and explicit release on blur, pointer
lock exit, target switch, close, and RPC teardown.

## Verification status

Protocol encoding, descriptor length/content checks, SPI/handshake responses,
state watchdogs, and FunctionFS descriptor construction are host-testable.
USB enumeration requires Linux FunctionFS and JetKVM endpoint hardware. No
Nintendo Switch console or JetKVM board is present on a macOS development
host, so console acceptance and hardware reconnect behavior remain to be
verified on-device.
