# tigr_serial

Serial ports (UART / COM) for Tigr on Windows and Linux: list ports, open one, set baud rate, data bits, parity and stop bits, read with a timeout, write, and control the modem lines. A port of [go.bug.st/serial](https://github.com/bugst/go-serial) v1.8.0.

## Install

```sh
daomai install tigr_serial
```

No module dependencies.

## Example (Windows)

```tigr
import sys
from serial import serial_mode_8n1, serial_error_with_cause, SerialRead, SERIAL_E_NONE
from serial_windows import win_open, WinSerial


def main() -> int:
    port: WinSerial = win_open("COM3", serial_mode_8n1(115200))
    if port.error != SERIAL_E_NONE:
        print(serial_error_with_cause(port.error, port.cause))
        return 1
    port.set_read_timeout(500)          # milliseconds
    port.write([0x41, 0x54, 0x0D])      # "AT\r"
    got: SerialRead = port.read(256)    # got.n 0 with no error means the timeout passed
    print("received " + str(got.n) + " bytes")
    port.close()
    return 0


sys.exit(main())
```

On Linux use `serial_linux` (`lx_open`, `LinuxSerial`) and build with `--target linux-x64`.

## Imports

| Import | Contents | Documentation |
| --- | --- | --- |
| `serial` | Modes, error codes, DCB / COMMTIMEOUTS / termios bytes, port naming. No I/O. | [Modes and errors](serial/docs/modes-and-errors.md), [Configuration bytes](serial/docs/configuration-bytes.md) |
| `serial_windows` | Windows COM ports: open, read, write, lines, listing | [Using a port](serial/docs/using-ports.md), [Listing ports](serial/docs/listing-ports.md) |
| `serial_linux` | Linux ttys: the same for `/dev/tty*` | [Using a port](serial/docs/using-ports.md), [Listing ports](serial/docs/listing-ports.md) |

Start at the [documentation index](serial/docs/README.md). What has and has not been tested on hardware is in [Platforms and troubleshooting](serial/docs/platforms.md).

## License

MIT or Apache-2.0 ([LICENSE-MIT](serial/LICENSE-MIT), [LICENSE-APACHE](serial/LICENSE-APACHE)). The ported code is BSD-3-Clause, see [LICENSE-UPSTREAM](serial/LICENSE-UPSTREAM).
