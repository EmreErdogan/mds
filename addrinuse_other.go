//go:build !windows

package main

import (
	"errors"
	"syscall"
)

// addrInUse reports whether a listen error means the port is taken.
func addrInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE)
}
