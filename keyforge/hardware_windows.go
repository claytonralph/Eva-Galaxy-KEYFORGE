package keyforge

import (
	"context"
	"errors"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

type serialDCB struct {
	Length, Baud, Flags                                                        uint32
	Reserved, XonLim, XoffLim                                                  uint16
	ByteSize, Parity, StopBits, XonChar, XoffChar, ErrorChar, EofChar, EvtChar byte
	Reserved1                                                                  uint16
}
type serialTimeouts struct{ ReadInterval, ReadMultiplier, ReadConstant, WriteMultiplier, WriteConstant uint32 }

func openHardware(ctx context.Context, source string) (hardwareReader, func(), error) {
	port, ok := strings.CutPrefix(source, "serial:COM")
	n, e := strconv.Atoi(port)
	if !ok || e != nil || n < 1 || n > 256 || strconv.Itoa(n) != port {
		return nil, nil, errors.New("select serial:COM1 through serial:COM256")
	}
	path, e := syscall.UTF16PtrFromString(`\\.\COM` + port)
	if e != nil {
		return nil, nil, e
	}
	h, e := syscall.CreateFile(path, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		return nil, nil, errors.New("cannot open serial entropy device")
	}
	closeSource := func() { syscall.CloseHandle(h) }
	dll := syscall.NewLazyDLL("kernel32.dll")
	d := serialDCB{Length: uint32(unsafe.Sizeof(serialDCB{})), Baud: 115200, Flags: 1, ByteSize: 8}
	t := serialTimeouts{ReadInterval: 50, ReadConstant: 200, WriteConstant: 200}
	setState := dll.NewProc("SetCommState")
	setTimeout := dll.NewProc("SetCommTimeouts")
	purge := dll.NewProc("PurgeComm")
	r, _, _ := setState.Call(uintptr(h), uintptr(unsafe.Pointer(&d)))
	if r == 0 {
		closeSource()
		return nil, nil, errors.New("cannot configure raw serial entropy device")
	}
	r, _, _ = setTimeout.Call(uintptr(h), uintptr(unsafe.Pointer(&t)))
	if r == 0 {
		closeSource()
		return nil, nil, errors.New("cannot configure serial timeout")
	}
	r, _, _ = purge.Call(uintptr(h), 8)
	if r == 0 {
		closeSource()
		return nil, nil, errors.New("cannot flush serial input")
	}
	runtime.KeepAlive(&d)
	runtime.KeepAlive(&t)
	read := func(c context.Context, b []byte) error {
		for off := 0; off < len(b); {
			if e := c.Err(); e != nil {
				return e
			}
			var got uint32
			if e := syscall.ReadFile(h, b[off:], &got, nil); e != nil {
				return errors.New("serial entropy read failed")
			}
			off += int(got)
		}
		return c.Err()
	}
	return read, closeSource, nil
}
