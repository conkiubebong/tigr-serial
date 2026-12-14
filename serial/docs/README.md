# tigr-serial documentation

| Page | Read it to |
| --- | --- |
| [Using a port](using-ports.md) | Open, read, write, set timeouts, drive the modem lines |
| [Listing ports](listing-ports.md) | Find ports and their USB identifiers |
| [Modes and errors](modes-and-errors.md) | Describe a port setup and interpret failures |
| [Configuration bytes](configuration-bytes.md) | Build Windows DCB, COMMTIMEOUTS and Linux termios buffers without a device |
| [Platforms and troubleshooting](platforms.md) | See what is verified and solve common problems |
| [Design](design.md) | Architecture, differences from the Go package, compiler notes, tests, origin |

## Imports

```tigr
import sys
from serial import serial_mode_8n1, SerialMode


def main() -> int:
    mode: SerialMode = serial_mode_8n1(9600)
    print(str(mode.baud_rate) + " baud, " + str(mode.data_bits) + " data bits")
    return 0


sys.exit(main())
```

`serial` performs no I/O. To talk to a device, also import `serial_windows` or `serial_linux`, whichever matches the build target.
