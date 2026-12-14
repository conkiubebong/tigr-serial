# Using a port

`serial_windows` provides `win_open` and `WinSerial`; `serial_linux` provides `lx_open` and `LinuxSerial`. Both take a [`SerialMode`](modes-and-errors.md) and report failures as numbers, not exceptions.

## Windows

The name is `COM3` or a full device path starting with `\\.\`. The port is opened for exclusive access, without flow control, and with no read timeout.

```tigr
import sys
from serial import SerialMode, SerialRead, SerialModemBits, serial_error_with_cause, SERIAL_PARITY_EVEN, SERIAL_STOP_1, SERIAL_E_NONE
from serial_windows import win_open, WinSerial


def main() -> int:
    mode: SerialMode = SerialMode(19200, 7, SERIAL_PARITY_EVEN, SERIAL_STOP_1)
    port: WinSerial = win_open("COM3", mode)
    if port.error != SERIAL_E_NONE:
        print(serial_error_with_cause(port.error, port.cause))
        return 1
    port.set_dtr(True)
    port.set_rts(False)
    lines: SerialModemBits = port.modem_status()
    print("CTS=" + str(lines.cts) + " DSR=" + str(lines.dsr))
    port.set_read_timeout(200)
    sent: SerialRead = port.write([0x01, 0x02])
    port.drain()
    got: SerialRead = port.read(256)
    if got.error != SERIAL_E_NONE:
        print(serial_error_with_cause(got.error, got.cause))
    print("sent " + str(sent.n) + ", received " + str(got.n))
    port.close()
    return 0


sys.exit(main())
```

## Linux

The name is a device path such as `/dev/ttyUSB0`. The port is put into raw mode without RTS/CTS flow control, then the mode is applied and exclusive access (`TIOCEXCL`) is requested. Build with `--target linux-x64`.

```tigr
import sys
from serial import serial_mode_8n1, serial_error_with_cause, SerialRead, SERIAL_E_NONE
from serial_linux import lx_open, LinuxSerial


def main() -> int:
    port: LinuxSerial = lx_open("/dev/ttyUSB0", serial_mode_8n1(115200))
    if port.error != SERIAL_E_NONE:
        print(serial_error_with_cause(port.error, port.cause))
        return 1
    port.set_read_timeout(200)
    sent: SerialRead = port.write_all([0x01, 0x02, 0x03])
    got: SerialRead = port.read(256)
    print("sent " + str(sent.n) + ", received " + str(got.n))
    port.close()
    return 0


sys.exit(main())
```

## Methods

Buffers are `list[int]` with values 0..255.

| Method | Effect |
| --- | --- |
| `is_open()` | True while the handle or descriptor is valid |
| `read(max_len)` | Returns a `SerialRead` with up to `max_len` bytes |
| `write(data)` | Returns a `SerialRead` whose `n` is the number of bytes written |
| `write_all(data)` | Linux only: repeats `write` until every byte is written or an error occurs |
| `set_read_timeout(ms)` | See [timeouts](#read-timeouts) |
| `set_mode(mode)` | Change baud rate, data bits, parity and stop bits of an open port |
| `set_dtr(on)`, `set_rts(on)` | Drive the output lines |
| `modem_status()` | Returns `SerialModemBits` (`cts`, `dsr`, `ri`, `dcd`); all False on failure |
| `drain()` | Wait until written data has been sent |
| `reset_input()`, `reset_output()` | Discard unread input or unsent output |
| `send_break(ms)` | Hold the break condition for `ms` milliseconds |
| `close()` | Close the port; calling it twice is fine |

Methods that return a number return `SERIAL_E_NONE` or an error code. On Linux, `write` makes a single `write(2)` call, so it can write fewer bytes than given.

A failed `set_mode` behaves differently per platform. On Windows the port is closed and `SERIAL_E_INVALID_PORT` is returned, as in Go. On Linux the port stays open and the specific code is returned, for example `SERIAL_E_INVALID_STOP_BITS`.

## Read timeouts

| Value | `read` |
| --- | --- |
| `SERIAL_NO_TIMEOUT` (-1, the default) | Waits for at least one byte |
| `0` | Returns what is available |
| Positive | Waits up to that many milliseconds for data |

A read that times out returns `n == 0` and `error == SERIAL_E_NONE`. Other negative values give `SERIAL_E_INVALID_TIMEOUT`. A Tigr program has one thread, so `read` blocks it; use a short timeout to poll from a loop.

## Lower-level methods

`WinSerial.get_dcb` / `put_dcb` and `LinuxSerial.get_termios` / `put_termios` / `modem_bits` / `set_modem_bits` / `set_line` read and write the raw settings used above; `fail(code, what)` closes the port and records an error. The buffers are described in [Configuration bytes](configuration-bytes.md).

`serial_linux` also exposes the libc helpers it is built on: `lx_open_path`, `lx_write_fd`, `lx_read_fd`, `lx_close_fd`, `lx_alloc`, `lx_free`, `lx_cstr`, `lx_errno` and `lx_cause`. `serial_windows` has `win_error_text`.
