package keyforge

import (
	"context"
	"errors"
	"syscall"
	"time"
)

func openHardware(ctx context.Context, source string) (hardwareReader, func(), error) {
	if source != "linux-hwrng" {
		return nil, nil, errors.New("select linux-hwrng")
	}
	fd, e := syscall.Open("/dev/hwrng", syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, nil, errors.New("cannot open /dev/hwrng")
	}
	closeSource := func() { syscall.Close(fd) }
	var st syscall.Stat_t
	if e = syscall.Fstat(fd, &st); e != nil || st.Mode&syscall.S_IFMT != syscall.S_IFCHR || st.Rdev != 0x0ab7 {
		closeSource()
		return nil, nil, errors.New("unexpected hardware device identity")
	}
	read := func(c context.Context, b []byte) error {
		for off := 0; off < len(b); {
			if e := c.Err(); e != nil {
				return e
			}
			n, e := syscall.Read(fd, b[off:])
			if e == nil && n > 0 {
				off += n
				continue
			}
			if e != syscall.EAGAIN && e != syscall.EINTR {
				return errors.New("hardware read failed or ended")
			}
			select {
			case <-c.Done():
				return c.Err()
			case <-time.After(10 * time.Millisecond):
			}
		}
		return c.Err()
	}
	return read, closeSource, nil
}
