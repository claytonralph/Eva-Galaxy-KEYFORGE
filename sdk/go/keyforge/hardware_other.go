//go:build !linux && !windows

package keyforge

import (
	"context"
	"errors"
)

func openHardware(ctx context.Context, source string) (hardwareReader, func(), error) {
	return nil, nil, errors.New("hardware adapter not supported on this platform")
}
