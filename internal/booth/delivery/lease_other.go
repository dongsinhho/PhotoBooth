//go:build !windows && !linux

package delivery

import (
	"errors"
	"io"
)

func acquireLANLease() (io.Closer, error) {
	return nil, errors.New("LAN coordination is unsupported on this platform")
}
