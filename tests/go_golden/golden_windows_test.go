//go:build windows

package serial

import (
	"fmt"
	"math/rand"
	"os"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func dbytes(d *windows.DCB) string {
	if unsafe.Sizeof(*d) != 28 {
		panic("DCB size")
	}
	b := (*[28]byte)(unsafe.Pointer(d))[:]
	return fmt.Sprintf("%x", b)
}

func tobytes(c *windows.CommTimeouts) string {
	b := (*[20]byte)(unsafe.Pointer(c))[:]
	return fmt.Sprintf("%x", b)
}

// openParams mirrors the DCB statements of nativeOpen (after GetCommState) verbatim.
func openParams(port *windowsPort, mode *Mode, params *windows.DCB) {
	port.setModeParams(mode, params)
	params.Flags &= dcbDTRControlDisableMask
	params.Flags &= dcbRTSControlDisableMask
	if mode.InitialStatusBits == nil {
		params.Flags |= windows.DTR_CONTROL_ENABLE
		params.Flags |= windows.RTS_CONTROL_ENABLE
	} else {
		if mode.InitialStatusBits.DTR {
			params.Flags |= windows.DTR_CONTROL_ENABLE
		}
		if mode.InitialStatusBits.RTS {
			params.Flags |= windows.RTS_CONTROL_ENABLE
		}
	}
	params.Flags &^= dcbOutXCTSFlow
	params.Flags &^= dcbOutXDSRFlow
	params.Flags &^= dcbDSRSensitivity
	params.Flags |= dcbTXContinueOnXOFF
	params.Flags &^= dcbInX
	params.Flags &^= dcbOutX
	params.Flags &^= dcbErrorChar
	params.Flags &^= dcbNull
	params.Flags &^= dcbAbortOnError
	params.XonLim = 2048
	params.XoffLim = 512
	params.XonChar = 17  // DC1
	params.XoffChar = 19 // C3
}

func TestGolden(t *testing.T) {
	out, _ := os.Create(os.Getenv("GOLDEN_OUT"))
	defer out.Close()
	r := rand.New(rand.NewSource(99))
	port := &windowsPort{}
	randDCB := func() *windows.DCB {
		d := &windows.DCB{}
		b := (*[28]byte)(unsafe.Pointer(d))[:]
		for i := range b {
			b[i] = byte(r.Intn(256))
		}
		d.DCBlength = 28
		return d
	}
	for i := 0; i < 30; i++ {
		var s *windows.DCB
		if i == 0 {
			s = &windows.DCB{}
		} else {
			s = randDCB()
		}
		cp := func() *windows.DCB { c := *s; return &c }
		for _, baud := range []int{0, 110, 9600, 115200, 250000, 4000000, -1} {
			for _, bits := range []int{0, 5, 6, 7, 8, 9} {
				for _, par := range []int{0, 1, 2, 3, 4, 5, -1} {
					for _, sb := range []int{0, 1, 2, 3, -1} {
						if (baud+bits+par+sb+i)%5 != 0 {
							continue
						}
						m := &Mode{BaudRate: baud, DataBits: bits, Parity: Parity(par), StopBits: StopBits(sb)}
						c := cp()
						port.setModeParams(m, c)
						fmt.Fprintf(out, "setmode|%d,%d,%d,%d|%s|%s\n", baud, bits, par, sb, dbytes(s), dbytes(c))
					}
				}
			}
		}
		for _, ib := range []*ModemOutputBits{nil, {DTR: false, RTS: false}, {DTR: true, RTS: false}, {DTR: false, RTS: true}, {DTR: true, RTS: true}} {
			for _, baud := range []int{0, 115200} {
				m := &Mode{BaudRate: baud, DataBits: 8, InitialStatusBits: ib}
				c := cp()
				openParams(port, m, c)
				tag := "nil"
				if ib != nil {
					tag = fmt.Sprintf("%v/%v", ib.DTR, ib.RTS)
				}
				fmt.Fprintf(out, "open|%d,%s|%s|%s\n", baud, tag, dbytes(s), dbytes(c))
			}
		}
		for _, v := range []bool{false, true} {
			c := cp()
			c.Flags &= dcbDTRControlDisableMask
			if v {
				c.Flags |= windows.DTR_CONTROL_ENABLE
			}
			fmt.Fprintf(out, "dtr|%v|%s|%s\n", v, dbytes(s), dbytes(c))
			c = cp()
			c.Flags &= dcbRTSControlDisableMask
			if v {
				c.Flags |= windows.RTS_CONTROL_ENABLE
			}
			fmt.Fprintf(out, "rts|%v|%s|%s\n", v, dbytes(s), dbytes(c))
		}
	}
	// timeouts: mirror SetReadTimeout without the syscall
	for _, ms := range []int64{-1000, -2, 0, 1, 50, 1000, 0x7FFFFFFE, 0x7FFFFFFF, 0x80000000, 0xFFFFFFFE, 0xFFFFFFFF, 0x100000000, 86400000} {
		timeout := time.Duration(ms) * time.Millisecond
		if ms == -1000 {
			timeout = NoTimeout
		}
		const MaxReadTotalTimeoutConstant = 0x7FFFFFFE
		commTimeouts := &windows.CommTimeouts{
			ReadIntervalTimeout:         0xFFFFFFFF,
			ReadTotalTimeoutMultiplier:  0xFFFFFFFF,
			ReadTotalTimeoutConstant:    MaxReadTotalTimeoutConstant,
			WriteTotalTimeoutConstant:   0,
			WriteTotalTimeoutMultiplier: 0,
		}
		res := "ok"
		if timeout != NoTimeout {
			m := timeout.Milliseconds()
			if m > 0xFFFFFFFE || m < 0 {
				res = "err8"
			} else {
				if m > MaxReadTotalTimeoutConstant {
					m = MaxReadTotalTimeoutConstant
				}
				commTimeouts.ReadTotalTimeoutConstant = uint32(m)
			}
		}
		arg := fmt.Sprint(ms)
		if ms == -1000 {
			arg = "none"
		}
		fmt.Fprintf(out, "timeout|%s||%s:%s\n", arg, res, tobytes(commTimeouts))
	}
	// constants used by the Windows adapter
	fmt.Fprintf(out, "const|NOPARITY|%d|\n", windows.NOPARITY)
	fmt.Fprintf(out, "const|ODDPARITY|%d|\n", windows.ODDPARITY)
	fmt.Fprintf(out, "const|EVENPARITY|%d|\n", windows.EVENPARITY)
	fmt.Fprintf(out, "const|MARKPARITY|%d|\n", windows.MARKPARITY)
	fmt.Fprintf(out, "const|SPACEPARITY|%d|\n", windows.SPACEPARITY)
	fmt.Fprintf(out, "const|ONESTOPBIT|%d|\n", windows.ONESTOPBIT)
	fmt.Fprintf(out, "const|ONE5STOPBITS|%d|\n", windows.ONE5STOPBITS)
	fmt.Fprintf(out, "const|TWOSTOPBITS|%d|\n", windows.TWOSTOPBITS)
	fmt.Fprintf(out, "const|DTR_CONTROL_ENABLE|%x|\n", windows.DTR_CONTROL_ENABLE)
	fmt.Fprintf(out, "const|RTS_CONTROL_ENABLE|%x|\n", windows.RTS_CONTROL_ENABLE)
}