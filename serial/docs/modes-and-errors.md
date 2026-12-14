# Modes and errors

## Port mode

`SerialMode(baud_rate, data_bits, parity, stop_bits)` describes a port setup. `serial_mode_8n1(baud_rate)` is the usual 8 data bits, no parity, one stop bit.

| Field | Values |
| --- | --- |
| `baud_rate` | Bits per second; 0 means 9600 |
| `data_bits` | 5 to 8; 0 means 8 |
| `parity` | `SERIAL_PARITY_NONE`, `_ODD`, `_EVEN`, `_MARK`, `_SPACE` |
| `stop_bits` | `SERIAL_STOP_1`, `SERIAL_STOP_1_5`, `SERIAL_STOP_2` |
| `has_initial_bits` | False (default): DTR and RTS are both on after opening on Windows, and left as the system sets them on Linux |
| `init_dtr`, `init_rts` | Used when `has_initial_bits` is True |

Linux does not support 1.5 stop bits. Linux accepts baud rates outside the standard table through termios2.

```tigr
import sys
from serial import serial_mode_8n1, SerialMode


def main() -> int:
    mode: SerialMode = serial_mode_8n1(57600)
    mode.has_initial_bits = True
    mode.init_dtr = False
    mode.init_rts = True
    print(str(mode.baud_rate) + " DTR=" + str(mode.init_dtr))
    return 0


sys.exit(main())
```

## Errors

Functions return `SERIAL_E_NONE` (-1) or a code. Opened port objects carry `error` and `cause`; `SerialRead` carries `n`, `data`, `error` and `cause`. The operating system error number appears in `cause` as `(os error N)` when a system call failed.

`serial_error_text(code)` gives the message and `serial_error_with_cause(code, cause)` gives `message: cause`.

| Code | Value | Message |
| --- | --- | --- |
| `SERIAL_E_BUSY` | 0 | Serial port busy |
| `SERIAL_E_NOT_FOUND` | 1 | Serial port not found |
| `SERIAL_E_INVALID_PORT` | 2 | Invalid serial port |
| `SERIAL_E_PERMISSION` | 3 | Permission denied |
| `SERIAL_E_INVALID_SPEED` | 4 | Port speed invalid or not supported |
| `SERIAL_E_INVALID_DATA_BITS` | 5 | Port data bits invalid or not supported |
| `SERIAL_E_INVALID_PARITY` | 6 | Port parity invalid or not supported |
| `SERIAL_E_INVALID_STOP_BITS` | 7 | Port stop bits invalid or not supported |
| `SERIAL_E_INVALID_TIMEOUT` | 8 | Timeout value invalid or not supported |
| `SERIAL_E_ENUMERATING` | 9 | Could not enumerate serial ports |
| `SERIAL_E_CLOSED` | 10 | Port has been closed |
| `SERIAL_E_NOT_IMPLEMENTED` | 11 | Function not implemented |
| `SERIAL_E_OTHER` | 100 | Other error |

The codes and messages are those of go.bug.st/serial, except `SERIAL_E_OTHER`, which is added for bare operating system errors. Not every code is produced by the adapters.

On open, a mode that the port rejects is reported as `SERIAL_E_INVALID_PORT`; the reason is in `cause`.

```tigr
import sys
from serial import serial_error_with_cause, SERIAL_E_BUSY


def main() -> int:
    print(serial_error_with_cause(SERIAL_E_BUSY, "CreateFile COM3 (os error 5)"))
    return 0


sys.exit(main())
```
