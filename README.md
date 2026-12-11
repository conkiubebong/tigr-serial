# tigr-serial

Serial port (UART/COM) communication for Windows and Linux. Port of go.bug.st/serial v1.8.0: mode building, baud rate, parity, stop bits, modem lines, port enumeration and platform-specific DCB/termios configuration.

## Install

```
daomai install tigr-serial
```

## Quick start

```tigr
import serial

# 9600 8N1 mode
mode = serial.serial_mode_8n1(9600)

# build a Windows DCB for the mode
dcb = serial.serial_dcb_new()
serial.serial_dcb_open_params(dcb, mode)

# build Linux termios for the mode
t = serial.serial_termios_new()
serial.serial_termios_open(t)
result = serial.serial_termios_mode(t, mode)
```

## API

### `SerialMode`
Port settings: `baud_rate`, `data_bits`, `parity`, `stop_bits`, `has_initial_bits`, `init_dtr`, `init_rts`.

### `serial_mode_8n1(baud_rate: int) -> SerialMode`
Create a mode for 8 data bits, no parity, one stop bit.

### `SerialRead`
Result of a read. Fields: `n`, `data`, `error`, `cause`.

### `SerialModemBits`
Modem status lines: `cts`, `dsr`, `ri`, `dcd`.

### `SerialPortDetails`
Enumerated port info: `name`, `is_usb`, `vid`, `pid`, `serial_number`, `manufacturer`, `product`.

### `serial_error_text(code: int) -> str`
Human-readable message for a `SERIAL_E_*` error code.

### `serial_error_with_cause(code: int, cause: str) -> str`
`"message: cause"` like `PortError.Error`.

### `serial_dcb_new() -> list[int]`
Zeroed 28-byte Windows DCB with `DCBlength` set.

### `serial_dcb_set_mode(dcb: list[int], mode: SerialMode) -> None`
Apply baud rate, byte size, stop bits and parity to a DCB.

### `serial_dcb_open_params(dcb: list[int], mode: SerialMode) -> None`
Full DCB setup after opening: mode, DTR/RTS, no flow control.

### `serial_comm_timeouts(timeout_ms: int) -> SerialTimeouts`
Build a 20-byte Windows COMMTIMEOUTS structure.

### `serial_termios_new() -> list[int]`
Zeroed 44-byte Linux termios buffer.

### `serial_termios_open(t: list[int]) -> None`
Apply raw mode and no RTS/CTS after opening.

### `serial_termios_mode(t: list[int], mode: SerialMode) -> SerialTermiosResult`
Apply a full mode (parity, data bits, stop bits, speed) to a termios buffer.

### `serial_sort_names(names: list[str]) -> list[str]`
Sort port names by number and drop duplicates (`COM3` before `COM12`).

### `serial_linux_port_name_ok(name: str) -> bool`
True for a name that belongs to a real Linux serial device.

### `serial_parse_device_id(device_id: str, d: SerialPortDetails) -> None`
Fill USB VID/PID/serial from a Windows device instance ID.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.
