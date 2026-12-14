# Configuration bytes

`serial` builds the exact bytes the adapters hand to the operating system. Nothing here opens a device, so it works on any target and is tested against vectors produced by the Go code.

```tigr
import sys
from serial import *


def main() -> int:
    mode: SerialMode = serial_mode_8n1(115200)

    dcb: list[int] = serial_dcb_new()
    serial_dcb_open_params(dcb, mode)
    print("DCB baud " + str(serial_get32(dcb, DCB_OFF_BAUD)))

    timeouts: SerialTimeouts = serial_comm_timeouts(100)
    print("COMMTIMEOUTS " + str(len(timeouts.bytes)) + " bytes")

    t: list[int] = serial_termios_new()
    serial_termios_open(t)
    result: SerialTermiosResult = serial_termios_mode(t, mode)
    if result.error != SERIAL_E_NONE:
        print(serial_error_text(result.error))
        return 1
    if result.special:
        serial_termios_special_baud(t, mode.baud_rate)
    print("c_cflag " + str(serial_termios_get(t, TERMIOS_OFF_CFLAG)))
    return 0


sys.exit(main())
```

## Windows

`DCB` is 28 bytes and `COMMTIMEOUTS` 20 bytes, both little endian. The offsets and flag bits are the `DCB_OFF_*`, `DCB_FLAG_*`, `DCB_SIZE`, `COMMTIMEOUTS_SIZE` and `COMM_MAX_READ_TOTAL_TIMEOUT` constants.

| Function | Effect |
| --- | --- |
| `serial_dcb_new()` | Zeroed DCB with `DCBlength` set |
| `serial_dcb_set_mode(dcb, mode)` | Baud rate, byte size, stop bits, parity. An out-of-range parity or stop bit value becomes 0 |
| `serial_dcb_open_params(dcb, mode)` | The mode plus DTR/RTS, no hardware or software flow control, XON/XOFF limits 2048/512 and characters 17/19 |
| `serial_dcb_set_dtr(dcb, on)`, `serial_dcb_set_rts(dcb, on)` | One control line |
| `serial_comm_timeouts(ms)` | Returns `SerialTimeouts` (`error`, `bytes`). Waits are capped at 0x7FFFFFFE ms because a value with the top bit set makes the CH340 driver behave as if the timeout were 0 |

## Linux

The termios buffer is 44 bytes in the layout of golang.org/x/sys `Termios`: `c_iflag`, `c_oflag`, `c_cflag`, `c_lflag` (32 bits each at 0, 4, 8, 12), `c_line` (16), `c_cc` (17 to 35), `c_ispeed` (36), `c_ospeed` (40). The offsets are `TERMIOS_OFF_*` and the size `TERMIOS_SIZE`. The values are the x86-64 ones.

| Function | Effect |
| --- | --- |
| `serial_termios_new()` | Zeroed buffer |
| `serial_termios_get(t, off)`, `serial_termios_set(t, off, v)` | Read or write a 32-bit field |
| `serial_termios_open(t)` | Raw mode and no RTS/CTS |
| `serial_termios_raw(t)` | Raw mode only; reads wait for one byte (`VMIN` 1, `VTIME` 0) |
| `serial_termios_ctsrts(t, enable)` | Hardware flow control on or off |
| `serial_termios_parity(t, parity)`, `serial_termios_data_bits(t, bits)`, `serial_termios_stop_bits(t, stop_bits)` | Set one item; return `SERIAL_E_NONE` or the matching error |
| `serial_termios_mode(t, mode)` | Parity, data bits, stop bits, speed; returns `SerialTermiosResult` (`error`, `special`) and stops at the first error |
| `serial_termios_baud(t, baud)` | Standard speed; returns True, changing nothing, when the speed is not standard |
| `serial_termios_special_baud(t, speed)` | Any speed through termios2 (`BOTHER`) |
| `serial_baud_code(baud)` | The `Bxxx` constant, or -1. `BAUD_RATES` and `BAUD_CODES` hold the table |

Constants for flags, ioctl requests and `open` flags are `T_*`, `IOCTL_*`, `TIOCM_*`, `TCIFLUSH`, `TCOFLUSH`, `O_NOCTTY`, `O_NDELAY` and `O_RDWR`.

## Byte helpers

`serial_get32(b, off)` and `serial_put32(b, off, v)` read and write little-endian 32-bit values, `serial_clear(v, mask)` clears bits, and `serial_zeros(n)` makes a zeroed list.
