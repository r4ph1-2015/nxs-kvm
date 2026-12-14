# Switch 1 Pro Controller support (foundation)

The original Switch Pro Controller is a separate protocol from the Switch 2 Pro Controller 2.

- USB identity: VID 0x057e, PID 0x2009.
- Host output reports: 0x80 initialization, 0x01 subcommand/rumble, 0x10 rumble-only.
- Device input reports: 0x81 initialization reply, 0x21 subcommand reply, 0x30 standard input.
- Standard 0x30 input report: 64 bytes including report ID; 12-bit packed sticks and three IMU frames.

The new internal/switchpro package contains an isolated input-report encoder/decoder, an initialization-state foundation, input keepalive timeout, and unit tests. It is not yet a complete emulator: the full 203-byte HID report descriptor, complete SPI flash calibration/config image, complete subcommand responses, FunctionFS HID interrupt endpoints, and real Switch hardware validation are still required. JetKVM's existing OS-services FunctionFS function is a bulk vendor interface, not a gamepad HID interface, so it cannot be reused as-is.
