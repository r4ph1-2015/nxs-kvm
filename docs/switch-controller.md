# JetKVM Nintendo controller emulation

The browser controller is an input source for the JetKVM backend; it is not a
generic browser gamepad. HID RPC carries complete snapshots (button bitmap and
two signed 16-bit sticks), while the backend owns timing, stale-input release,
protocol counters, and USB lifecycle.

Supported modes are exactly:

- Original Switch Pro Controller: `057e:2009`, report descriptor 203 bytes.
- Switch 2 Pro Controller 2: `057e:2069`, report descriptor 97 bytes.

Joy-Con and Joy-Con 2 are intentionally out of scope.

## Development setup

The backend follows `go.mod` and the CI toolchain (`Go 1.26.10` in the current
repository). The UI follows `ui/.nvmrc` (`Node 22.21.1`) and uses npm. A Mac
can run protocol/UI tests but cannot reproduce Linux configfs, FunctionFS, UDC
endpoint limits, or a Nintendo console.

Useful checks:

```bash
go test ./internal/switchpro ./internal/switch2pro ./internal/hidrpc
go vet ./...
cd ui && npm run lint && npm run build:device
```

The full firmware image build additionally needs the project’s Linux native
buildkit or Docker; the host does not install either automatically.

## USB architecture

The gadget’s composite identity is switched to the selected Nintendo VID/PID
only while controller emulation is enabled. The controller registers a second
FunctionFS function beside OS Services. Its descriptors declare a class-3 HID
interface, a HID report descriptor, interrupt OUT endpoint `ep1`, and
interrupt IN endpoint `ep2` or `ep3` when the endpoint allocator requires the
spare IN slot. The controller transport has separate event, OUT-reader, and
IN-writer workers and closes them on disable, unbind, endpoint error, or
reconfiguration.

## Console setup

For the original Switch, enable **System Settings → Controllers and Sensors →
Pro Controller Wired Communication**. Then enable the matching mode in the
JetKVM browser panel and wait for USB re-enumeration before opening the
console’s controller settings.

## Validation categories

1. Automated: report encoders/decoders, descriptor structure, handshake,
   deterministic calibration reads, button/stick mapping, rumble/LED state,
   invalid input rejection, and FunctionFS descriptor construction.
2. Compilation: host Go packages and the UI device build.
3. JetKVM hardware: Linux FunctionFS mount, UDC attach/detach, endpoint
   allocation, and coexistence with OS Services.
4. Console: Nintendo Switch 1/2 enumeration, initialization, buttons/sticks,
   LEDs, rumble, and reconnects.

Only the first two categories can be verified on this MacBook.
