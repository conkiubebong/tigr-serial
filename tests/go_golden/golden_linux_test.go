//go:build linux

package serial

import (
	"fmt"
	"math/rand"
	"os"
	"testing"

	"golang.org/x/sys/unix"
)

func tbytes(t *unix.Termios) string {
	b := make([]byte, 44)
	put := func(off int, v uint32) {
		b[off] = byte(v)
		b[off+1] = byte(v >> 8)
		b[off+2] = byte(v >> 16)
		b[off+3] = byte(v >> 24)
	}
	put(0, t.Iflag)
	put(4, t.Oflag)
	put(8, t.Cflag)
	put(12, t.Lflag)
	b[16] = t.Line
	copy(b[17:36], t.Cc[:])
	put(36, t.Ispeed)
	put(40, t.Ospeed)
	return fmt.Sprintf("%x", b)
}

func errcode(err error) string {
	if err == nil {
		return "ok"
	}
	if pe, ok := err.(*PortError); ok {
		return fmt.Sprintf("err%d", pe.code)
	}
	return "err?"
}

func TestGolden(t *testing.T) {
	out, _ := os.Create(os.Getenv("GOLDEN_OUT"))
	defer out.Close()
	r := rand.New(rand.NewSource(1234))
	start := func() *unix.Termios {
		s := &unix.Termios{Iflag: r.Uint32(), Oflag: r.Uint32(), Cflag: r.Uint32(), Lflag: r.Uint32(), Line: byte(r.Intn(256)), Ispeed: r.Uint32(), Ospeed: r.Uint32()}
		for i := range s.Cc {
			s.Cc[i] = byte(r.Intn(256))
		}
		return s
	}
	line := func(op, arg string, s0 *unix.Termios, res string) {
		fmt.Fprintf(out, "%s|%s|%s|%s\n", op, arg, tbytes(s0), res)
	}
	zero := &unix.Termios{}
	for i := 0; i < 40; i++ {
		var s *unix.Termios
		if i == 0 {
			s = zero
		} else {
			s = start()
		}
		cp := func() *unix.Termios { c := *s; return &c }
		// raw mode, ctsrts
		c := cp()
		setRawMode(c)
		line("raw", "", s, "ok:"+tbytes(c))
		for _, en := range []bool{false, true} {
			c = cp()
			setTermSettingsCtsRts(en, c)
			line("ctsrts", fmt.Sprint(en), s, "ok:"+tbytes(c))
		}
		for p := -1; p <= 5; p++ {
			c = cp()
			err := setTermSettingsParity(Parity(p), c)
			line("parity", fmt.Sprint(p), s, errcode(err)+":"+tbytes(c))
		}
		for _, d := range []int{-1, 0, 4, 5, 6, 7, 8, 9} {
			c = cp()
			err := setTermSettingsDataBits(d, c)
			line("databits", fmt.Sprint(d), s, errcode(err)+":"+tbytes(c))
		}
		for sb := -1; sb <= 3; sb++ {
			c = cp()
			err := setTermSettingsStopBits(StopBits(sb), c)
			line("stopbits", fmt.Sprint(sb), s, errcode(err)+":"+tbytes(c))
		}
		for _, b := range []int{-5, 0, 50, 75, 110, 134, 150, 200, 300, 600, 1200, 1800, 2400, 4800, 9600, 19200, 38400, 57600, 115200, 230400, 460800, 500000, 576000, 921600, 1000000, 1152000, 1500000, 2000000, 2500000, 3000000, 3500000, 4000000, 4000001, 12345, 250000} {
			c = cp()
			err, special := setTermSettingsBaudrate(b, c)
			sp := 0
			if special {
				sp = 1
			}
			line("baud", fmt.Sprint(b), s, fmt.Sprintf("%s%d:%s", errcode(err), sp, tbytes(c)))
		}
		for _, sp := range []uint32{0, 1, 12345, 250000, 4000001, 0xFFFFFFFF} {
			c = cp()
			c.Cflag &^= unix.CBAUD
			c.Cflag |= unix.BOTHER
			c.Ispeed = sp
			c.Ospeed = sp
			line("special", fmt.Sprint(sp), s, "ok:"+tbytes(c))
		}
		// SetMode order: parity, databits, stopbits, baud
		for k := 0; k < 8; k++ {
			m := &Mode{BaudRate: []int{0, 9600, 115200, 12345, -1, 38400, 4000000, 250000}[r.Intn(8)], DataBits: []int{0, 5, 6, 7, 8, 9}[r.Intn(6)], Parity: Parity(r.Intn(6)), StopBits: StopBits(r.Intn(4))}
			c = cp()
			res := ""
			special := false
			if err := setTermSettingsParity(m.Parity, c); err != nil {
				res = errcode(err)
			} else if err := setTermSettingsDataBits(m.DataBits, c); err != nil {
				res = errcode(err)
			} else if err := setTermSettingsStopBits(m.StopBits, c); err != nil {
				res = errcode(err)
			} else {
				_, special = setTermSettingsBaudrate(m.BaudRate, c)
				res = "ok"
			}
			sp := 0
			if special {
				sp = 1
			}
			line("mode", fmt.Sprintf("%d,%d,%d,%d", m.BaudRate, m.DataBits, m.Parity, m.StopBits), s, fmt.Sprintf("%s%d:%s", res, sp, tbytes(c)))
		}
	}
	// constants
	fmt.Fprintf(out, "const|B9600|%x|\n", unix.B9600)
	fmt.Fprintf(out, "const|B115200|%x|\n", unix.B115200)
	fmt.Fprintf(out, "const|B4000000|%x|\n", unix.B4000000)
	fmt.Fprintf(out, "const|CBAUD|%x|\n", unix.CBAUD)
	fmt.Fprintf(out, "const|BOTHER|%x|\n", unix.BOTHER)
	fmt.Fprintf(out, "const|TCGETS|%x|\n", unix.TCGETS)
	fmt.Fprintf(out, "const|TCSETS|%x|\n", unix.TCSETS)
	fmt.Fprintf(out, "const|TCGETS2|%x|\n", unix.TCGETS2)
	fmt.Fprintf(out, "const|TCSETS2|%x|\n", unix.TCSETS2)
	fmt.Fprintf(out, "const|TIOCMGET|%x|\n", unix.TIOCMGET)
	fmt.Fprintf(out, "const|TIOCMSET|%x|\n", unix.TIOCMSET)
	fmt.Fprintf(out, "const|TIOCEXCL|%x|\n", unix.TIOCEXCL)
	fmt.Fprintf(out, "const|TIOCNXCL|%x|\n", unix.TIOCNXCL)
	fmt.Fprintf(out, "const|TCSBRK|%x|\n", unix.TCSBRK)
	fmt.Fprintf(out, "const|TCFLSH|%x|\n", unix.TCFLSH)
	fmt.Fprintf(out, "const|TIOCSBRK|%x|\n", unix.TIOCSBRK)
	fmt.Fprintf(out, "const|TIOCCBRK|%x|\n", unix.TIOCCBRK)
	fmt.Fprintf(out, "const|TIOCM_DTR|%x|\n", unix.TIOCM_DTR)
	fmt.Fprintf(out, "const|TIOCM_RTS|%x|\n", unix.TIOCM_RTS)
	fmt.Fprintf(out, "const|TIOCM_CTS|%x|\n", unix.TIOCM_CTS)
	fmt.Fprintf(out, "const|TIOCM_CD|%x|\n", unix.TIOCM_CD)
	fmt.Fprintf(out, "const|TIOCM_DSR|%x|\n", unix.TIOCM_DSR)
	fmt.Fprintf(out, "const|TIOCM_RI|%x|\n", unix.TIOCM_RI)
	fmt.Fprintf(out, "const|O_NOCTTY|%x|\n", unix.O_NOCTTY)
	fmt.Fprintf(out, "const|O_NDELAY|%x|\n", unix.O_NDELAY)
	fmt.Fprintf(out, "const|TCIFLUSH|%x|\n", unix.TCIFLUSH)
	fmt.Fprintf(out, "const|TCOFLUSH|%x|\n", unix.TCOFLUSH)
	// port name filter
	for _, n := range []string{"ttyUSB0", "ttyACM12", "ttyS3", "ttyHS1", "ttyAMA0", "rfcomm5", "ttyO2", "ttymxc1", "ttyUSB", "ttyUSB1234", "tty0", "ttyXYZ1", "xttyS1y", "console", "ttyUSB0x", "pts", "ttyUSBx1", "ttyS", "ttyS999", "ttyS1000"} {
		fmt.Fprintf(out, "filter|%s|%v|\n", n, osPortFilter.MatchString(n))
	}
}