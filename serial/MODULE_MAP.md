# Module map

## Capabilities

Distribution `tigr-serial` installs with `daomai install tigr-serial` and exposes `import serial`, `import serial_windows` and `import serial_linux`. No module dependencies. See the [documentation](docs/README.md).

| Capability | Public API | Verified targets |
| --- | --- | --- |
| Port settings, error codes, DCB / COMMTIMEOUTS / termios bytes, port naming | `serial/__init__.tg` | Windows x64, Linux x64 |
| Windows COM ports: open, read, write, timeouts, lines, listing | `serial_windows.tg` | Windows x64 (compile and listing tested; no real port opened) |
| Linux tty: open, read, write, timeouts, lines, listing | `serial_linux.tg` | Linux x64 (pty tested in WSL) |

## Source ownership

- `serial/__init__.tg`
- `serial_windows.tg`
- `serial_linux.tg`

## Dependencies

- `serial_windows.tg` and `serial_linux.tg` import `serial`. No other modules.
