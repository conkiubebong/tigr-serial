# Listing ports

## Windows

```tigr
import sys
from serial import SerialPortDetails, serial_sort_names
from serial_windows import win_ports_list, win_detailed_ports, win_ch340_needs_driver


def main() -> int:
    for name in serial_sort_names(win_ports_list()):
        print(name)
    for d in win_detailed_ports():
        if d.is_usb:
            print(d.name + " " + d.vid + ":" + d.pid + " " + d.product)
        else:
            print(d.name + " " + d.product)
    if win_ch340_needs_driver():
        print("A CH340 family chip is present but its driver has a problem")
    return 0


sys.exit(main())
```

| Function | Source | Result |
| --- | --- | --- |
| `win_ports_list()` | Registry key `HARDWARE\DEVICEMAP\SERIALCOMM` | Names in registry order; empty when the key does not exist |
| `win_detailed_ports()` | SetupAPI, present devices of the `Ports` class whose name starts with `COM` | `name`, `is_usb`, `vid`, `pid`, `serial_number`, `product` (friendly name) |
| `win_ch340_needs_driver()` | SetupAPI and Configuration Manager | True when a CH340, CH341A, CH340K or CH330 chip is present and Windows reports a driver problem |

The two lists come from different sources and need not have the same length. On a composite device the serial number is taken from the parent device when its VID and PID match.

## Linux

```tigr
import sys
from serial_linux import lx_detailed_ports


def main() -> int:
    for d in lx_detailed_ports():
        if d.is_usb:
            print(d.name + " " + d.vid + ":" + d.pid + " " + d.manufacturer + " " + d.product)
        else:
            print(d.name)
    return 0


sys.exit(main())
```

| Function | Result |
| --- | --- |
| `lx_ports_list()` | `/dev/<name>` for names accepted by `serial_linux_port_name_ok`, sorted by name |
| `lx_port_details(path)` | Details of one port from sysfs; USB ports get VID, PID, serial number, configuration, manufacturer and product |
| `lx_detailed_ports()` | `lx_port_details` for every listed port |

`ttyS...` and `ttyHS...` entries exist for every possible UART, so `lx_ports_list` opens each one (and closes it) and keeps only those that open. `lx_port_details` returns an empty `name` when the port has no sysfs device entry.

## Naming helpers in `serial`

These are pure functions; the adapters use them and you can call them directly.

| Function | Result |
| --- | --- |
| `serial_sort_names(names)` | Sorted by trailing number (`COM3` before `COM12`), duplicates removed |
| `serial_port_number(name)` | The trailing number, or 9999 when there is none or it does not fit 32 bits |
| `serial_linux_port_name_ok(name)` | True when the name contains one of `LINUX_PORT_PREFIXES` followed by a digit |
| `serial_linux_port_is_placeholder(name)` | True for names starting with `ttyS` or `ttyHS` |
| `serial_parse_device_id(id, details)` | Fills `is_usb`, `vid`, `pid`, `serial_number` from a `USB` or `FTDIBUS` device instance ID |
| `serial_hardware_ids_ch340(ids_upper)` | True for an upper-case hardware ID list naming a CH340 family chip |
| `serial_is_word(s)`, `serial_word_prefix(s)` | Letters, digits and underscore tests used by the ID parser |

`SerialPortDetails` has `name`, `is_usb`, `vid`, `pid`, `serial_number`, `configuration`, `manufacturer` and `product`. Which of them are filled depends on the platform, as listed above.

The adapter modules also expose the steps behind the lists: `win_info_buffer`, `win_registry_text`, `win_port_name_of`, `win_instance_id`, `win_parent_id`, and `lx_list_dir`, `lx_real_path`, `lx_read_line`, `lx_dirname`, `lx_basename`.
