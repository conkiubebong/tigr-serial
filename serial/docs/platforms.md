# Platforms and troubleshooting

## What is verified

| Target | Verified | Not verified |
| --- | --- | --- |
| Windows x64 | Byte builders, port listing, opening a missing port and `NUL` | Read, write and timeouts on a real COM port |
| Linux x64 | Byte builders; on a pseudo terminal in WSL: open, settings, read, write, timeouts, special speeds, buffer reset, closed port | A real serial or USB serial device; sysfs details of a USB port |

The Linux adapter uses x86-64 ioctl numbers and glibc (`libc.so.6`). macOS, the BSDs and Android are not supported.

A pseudo terminal always keeps 8 data bits and no parity, so those settings are checked only in the byte tests.

## Troubleshooting

| Symptom | Meaning |
| --- | --- |
| `Serial port busy` | On Windows, `CreateFile` returned access denied: usually another program holds the port. On Linux the device reported `EBUSY` |
| `Permission denied` (Linux) | `open` returned `EACCES`: check the permissions of the device file |
| `Serial port not found` | No such COM port or device path. Use [port listing](listing-ports.md) |
| `Invalid serial port` | The path opened but is not a serial device, or it rejected the settings. Read `cause` |
| `read` returns `n == 0` without error | The read timeout passed |
| `read` returns `Port has been closed` (Linux) | The port was closed, or the device reported readable with no data, as after unplugging |
| `read` never returns | The default is no timeout; call `set_read_timeout` |
