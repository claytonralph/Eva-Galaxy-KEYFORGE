package keyforge

import (
	"context"
	"encoding/binary"
	"errors"
	"runtime"
)

const cpuRetryLimit = 1024

// CPUCapabilities describes instructions exposed by CPUID, not entropy provenance.
func CPUCapabilities() map[string]bool {
	flags := cpuFlags()
	return map[string]bool{"rdseed": flags&1 != 0, "rdrand": flags&2 != 0}
}

type cpuWord func() (uint64, bool)

func cpuReader(word cpuWord) hardwareReader {
	return func(ctx context.Context, dst []byte) (err error) {
		defer func() {
			if err != nil {
				clear(dst)
			}
		}()
		for off := 0; off < len(dst); {
			if err = ctx.Err(); err != nil {
				return err
			}
			var v uint64
			ok := false
			for attempt := 0; attempt < cpuRetryLimit; attempt++ {
				if err = ctx.Err(); err != nil {
					return err
				}
				v, ok = word()
				if ok {
					break
				}
				if attempt%16 == 15 {
					runtime.Gosched()
				}
			}
			if !ok {
				return errors.New("CPU randomness instruction exhausted its retry budget")
			}
			var b [8]byte
			binary.LittleEndian.PutUint64(b[:], v)
			off += copy(dst[off:], b[:])
			clear(b[:])
			v = 0
		}
		return ctx.Err()
	}
}

func openCPU(source string) (hardwareReader, func(), error) {
	caps := CPUCapabilities()
	var word cpuWord
	switch source {
	case "cpu-rdseed":
		if caps["rdseed"] {
			word = rdseedWord
		}
	case "cpu-rdrand":
		if caps["rdrand"] {
			word = rdrandWord
		}
	}
	if word == nil {
		return nil, nil, errors.New("selected CPU randomness instruction unavailable")
	}
	return cpuReader(word), func() {}, nil
}
