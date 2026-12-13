package main

import (
	"errors"
	"syscall"
)

// wsaeaddrinuse is the Winsock error for a port that is taken; Go's
// syscall.EADDRINUSE on Windows is a stand-in that bind never returns.
const wsaeaddrinuse syscall.Errno = 10048

// addrInUse reports whether a listen error means the port is taken.
func addrInUse(err error) bool {
	return errors.Is(err, wsaeaddrinuse) || errors.Is(err, syscall.EADDRINUSE)
}
