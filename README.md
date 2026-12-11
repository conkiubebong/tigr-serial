# tigr-serial

Serial ports for Tigr: list ports, open one, set baud rate, data bits, parity and stop bits, read with a timeout, write, control the DTR and RTS lines, on Windows and Linux. A port of the generic layer of [go.bug.st/serial](https://github.com/bugst/go-serial) v1.8.0.

## Capabilities

Install with `daomai install tigr-serial`. Imports: `serial` (no I/O), `serial_windows`, `serial_linux`. No module dependencies.

| Task | Public API | Source |
| --- | --- | --- |
| Describe a port setup: baud rate, data bits, parity, stop bits, initial DTR/RTS | `SerialMode`, `serial_mode_8n1`, `SERIAL_PARITY_*`, `SERIAL_STOP_*` | `serial.tg` |
| Error codes and the Go messages | `SERIAL_E_*`, `serial_error_text`, `serial_error_with_cause`, `SerialRead` | `serial.tg` |
| Build the Windows DCB and COMMTIMEOUTS bytes | `serial_dcb_set_mode`, `serial_dcb_open_params`, `serial_dcb_set_dtr`, `serial_dcb_set_rts`, `serial_comm_timeouts` | `serial.tg` |
| Build the Linux termios bytes (raw mode, parity, data bits, stop bits, speeds, special speeds, RTS/CTS) | `serial_termios_open`, `serial_termios_mode`, `serial_termios_raw`, `serial_termios_baud`, `serial_termios_special_baud`, `serial_termios_ctsrts` | `serial.tg` |
| Port names: Linux device filter, USB id parsing, natural sort, CH340 driver ids | `serial_linux_port_name_ok`, `serial_parse_device_id`, `SerialPortDetails`, `serial_sort_names`, `serial_hardware_ids_ch340` | `serial.tg` |
| Open and use a Windows COM port | `win_open`, `WinSerial` (`set_mode`, `read`, `write`, `drain`, `set_read_timeout`, `set_dtr`, `set_rts`, `modem_status`, `reset_input`, `reset_output`, `send_break`, `close`) | `serial_windows.tg` |
| List Windows ports | `win_ports_list` (registry), `win_detailed_ports` (name, USB VID/PID/serial, friendly name), `win_ch340_needs_driver` | `serial_windows.tg` |
| Open and use a Linux tty | `lx_open`, `LinuxSerial` (same methods as `WinSerial`) | `serial_linux.tg` |
| List Linux ports | `lx_ports_list`, `lx_detailed_ports`, `lx_port_details` (sysfs: VID/PID/serial/manufacturer/product) | `serial_linux.tg` |

## Install and use

```sh
daomai install tigr-serial
```

```tigr
from serial import SerialMode, serial_mode_8n1, SerialRead, SERIAL_E_NONE
from serial_windows import win_open, win_ports_list, WinSerial

names: list[str] = win_ports_list()
port: WinSerial = win_open("COM3", serial_mode_8n1(115200))
if port.error == SERIAL_E_NONE:
    port.set_read_timeout(50)          # 50 ms; -1 waits for a byte, 0 returns what is there
    port.write([0x01, 0x02])
    got: SerialRead = port.read(256)   # got.n bytes in got.data; n 0 and no error = timeout
    port.close()
```

On Linux import `serial_linux` (`lx_open`, `lx_ports_list`) and build with `--target linux-x64`. The two adapters have the same method names; choose one per target, as the rest of a Tigr program chooses its `*_windows` / `*_linux` files.

## Design

* Sans-IO core. `serial.tg` holds everything that is decided before a byte reaches the operating system: the mode, error codes, and the exact bytes of the Windows `DCB` (28 bytes), `COMMTIMEOUTS` (20 bytes) and the Linux termios buffer (44 bytes, the layout of golang.org/x/sys `Termios`), plus the naming rules of the enumerator. That is where a serial library goes wrong (a flag left set, a speed bit not cleared, 1.5 stop bits on Linux), so it is tested without hardware against vectors produced by the Go code: 12,217 checks. The adapters only hand the bytes to `SetCommState`, `SetCommTimeouts`, `ioctl(TCSETS)` and friends.
* One thread. Go reads and writes from several goroutines (overlapped I/O on Windows, a close pipe on Unix). A Tigr program has one thread, so the Windows handle is synchronous and `read` blocks inside `ReadFile` / `poll` for as long as the timeout says; use `set_read_timeout(0)` or a short timeout to poll from a UI loop.
* Timeouts follow Go. `-1` (`SERIAL_NO_TIMEOUT`) waits for at least one byte, `0` returns what is available, a positive value waits that many ms for the first byte. Windows caps the wait at 0x7FFFFFFE ms (a value with the top bit set makes CH340 drivers act as if the timeout were 0).
* Errors are numbers, not exceptions: functions return `SERIAL_E_NONE` (-1) or a code, and the operating system's text is in `cause` (`... (os error N)`). Messages equal Go's (`Serial port busy`, `Port speed invalid or not supported`...). `SERIAL_E_OTHER` (100) is added for bare operating system errors.
* Buffers are `list[int]` bytes (0..255).

## Differences from go.bug.st/serial

* No close-signal pipe and no goroutine safety (single thread).
* Windows: synchronous handle instead of overlapped I/O; the opt-in USB hub probing for manufacturer / configuration strings is not ported (Linux reads them from sysfs, as in Go).
* Linux: a missing device is `SERIAL_E_NOT_FOUND` (Go returns the bare ENOENT). macOS and the BSDs are not ported.
* `win_detailed_ports` reads the port name from the device registry key like Go; `win_ports_list` reads the SERIALCOMM registry key like Go.

## Compiler notes (daomai 0.2.4, Linux target)

The Linux build links libc dynamically and `@extern` calls work, with limits found while writing this module: an extern argument of type `list[u8]` crashes the program, `mem.alloc` / `mem.address_of` are not available, and `fs.list_dir` uses a Windows API. `serial_linux.tg` therefore allocates buffers with libc `calloc`, passes raw addresses, and lists folders with `opendir` / `readdir`. Reduce to `strlen(list[u8])` for the crash.

## Tests

```sh
powershell -ExecutionPolicy Bypass -File tests\run_tests.ps1 -Daomai <path to daomai.exe>
```

* `tests/test_serial_core.tg`: 12,217 checks against Go (DCB after `setModeParams` and the open sequence, DTR/RTS flags, COMMTIMEOUTS, every termios operation including special speeds, the Linux port name filter, Windows device id parsing, the ioctl and flag constants). Run on Windows and as a linux-x64 build.
* `tests/test_windows_adapter.tg`: lists ports (registry and SetupAPI) and opens a missing port and `NUL`. It never opens a real COM port.
* `tests/test_linux_pty.tg`: a pseudo terminal pair in WSL: opens the slave, checks termios with `stty`, a read/write round trip, timeouts, baud/parity/stop bit errors, special speed through termios2, buffer reset, closed-port behavior.
* `tests/go_golden/`: the Go test files that generate `tests/golden_*.txt` (see its README.txt).

What is not tested: reads, writes and timeouts on a real Windows COM port or a real Linux USB serial device (no device was opened); the sysfs details of a USB port (WSL has none).

## Origin

Ported from go.bug.st/serial v1.8.0, https://github.com/bugst/go-serial, BSD-3-Clause, Copyright (c) 2014-2026 Cristian Maglie. The upstream license text is in `LICENSE-UPSTREAM`. The Rust crate `serialport` (MPL-2.0) was not used. This module is dual licensed MIT or Apache-2.0 (`LICENSE-MIT`, `LICENSE-APACHE`).