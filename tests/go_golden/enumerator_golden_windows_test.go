//go:build windows

package enumerator

import (
	"fmt"
	"os"
	"testing"
)

func TestGolden(t *testing.T) {
	out, _ := os.Create(os.Getenv("GOLDEN_OUT"))
	defer out.Close()
	for _, id := range []string{
		"USB\\VID_2341&PID_0043\\85735313393351A0D1C0", "USB\\VID_0403&PID_6001\\A50285BI", "USB\\VID_1A86&PID_7523\\5&1b4c3f&0&3", "USB\\VID_ABCD&PID_1234", "USB\\VID_ABCD&PID_1234\\", "USB\\VID_AB&PID_1234",
		"USB\\VID_2341&PID_0043&MI_00\\6&2c0b5f4&0&0000", "FTDIBUS\\VID_0403+PID_6001+A50285BIA\\0000", "FTDIBUS\\VID_0403+PID_6001", "FTDIBUS\\VID_0403+PID_6001+", "FTDIBUS\\VID_04",
		"ACPI\\PNP0501\\1", "", "US", "USB", "usb\\VID_2341&PID_0043", "BTHENUM\\{00001101-0000-1000-8000-00805F9B34FB}_LOCALMFG&0000\\7&3A9C5B6&0&000000000000_00000000",
		"USB\\VID_0000&PID_0000\\0", "xUSB\\VID_2341&PID_0043", "USB\\VID_2341&PID_0043\\a b", "USB\\VID_2341&PID_0043\\x_y",
	} {
		d := &PortDetails{}
		parseDeviceID(id, d)
		fmt.Fprintf(out, "devid|%s|%v|%s|%s|%s\n", id, d.IsUSB, d.VID, d.PID, d.SerialNumber)
	}
}