# Design

## Architecture

```mermaid
flowchart LR
    core["serial (no I/O): modes, errors, bytes, names"]
    win["serial_windows"] --> core
    lin["serial_linux"] --> core
    win --> winapi["Win32: kernel32, advapi32, setupapi, cfgmgr32"]
    lin --> libc["libc.so.6"]
```

`serial` holds everything decided before a byte reaches the operating system: the mode, error codes, the bytes of the Windows `DCB` and `COMMTIMEOUTS`, the Linux termios buffer, and the naming rules of the enumerator. That is where a serial library goes wrong (a flag left set, a speed bit not cleared, 1.5 stop bits on Linux), so it is tested without hardware. The adapters hand the bytes to `SetCommState`, `SetCommTimeouts`, `ioctl(TCSETS)` and related calls.

A program imports the adapter that matches its build target.

## Differences from go.bug.st/serial

- One thread. Go reads and writes from several goroutines; a Tigr program has one thread, so there is no close-signal pipe and no goroutine safety.
- Windows: a synchronous handle instead of overlapped I/O, so `read` blocks inside `ReadFile`.
- Windows: the opt-in USB hub probing for manufacturer and configuration strings is not ported. Linux reads them from sysfs, as in Go.
- Linux: a missing device is `SERIAL_E_NOT_FOUND` (Go returns the bare `ENOENT`).
- macOS and the BSDs are not ported.

## Compiler notes

Found with daomai 0.2.4 on the Linux target while the module was written: an `@extern` argument of type `list[u8]` crashes the program, `mem.alloc` and `mem.address_of` are not available, and `fs.list_dir` uses a Windows API. `serial_linux.tg` therefore allocates buffers with libc `calloc`, passes raw addresses, and lists folders with `opendir` / `readdir`.

## Tests

From the repository root:

```sh
powershell -ExecutionPolicy Bypass -File tests\run_tests.ps1 -Daomai <path to daomai.exe>
```

The Linux part runs in WSL (distribution `Debian` by default, `-Wsl` to change it) and is skipped when WSL is not available.

| File | Covers |
| --- | --- |
| `tests/test_serial_core.tg` | Vectors from the Go code: DCB, COMMTIMEOUTS, termios operations, port name filter, device ID parsing, constants. Run on Windows and as a linux-x64 build |
| `tests/test_windows_adapter.tg` | Port listing, opening a missing port and `NUL`. No real COM port is opened |
| `tests/test_linux_pty.tg` | The Linux adapter on a pseudo terminal pair |
| `tests/go_golden/` | The Go test files that generate `tests/golden_*.txt` |

## Origin

Ported from [go.bug.st/serial](https://github.com/bugst/go-serial) v1.8.0, BSD-3-Clause, Copyright (c) 2014-2026 Cristian Maglie. The upstream license text is in [LICENSE-UPSTREAM](../LICENSE-UPSTREAM). The Rust crate `serialport` (MPL-2.0) was not used. This module is dual licensed [MIT](../LICENSE-MIT) or [Apache-2.0](../LICENSE-APACHE).
