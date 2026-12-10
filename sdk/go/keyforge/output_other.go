//go:build !linux && !windows

package keyforge

import (
	"context"
	"io"
)

// Native ACL/reparse-point qualification remains outstanding on Windows.
func writeWith(ctx context.Context, path string, b []byte, write func(io.Writer, []byte) (int, error)) error {
	return writePortable(ctx, path, b, write)
}
