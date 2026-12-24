//go:build !windows

package util

import (
	"errors"
	"syscall"
)

// IsPortReserved reports whether a listen error means the OS refuses the port itself (on Linux, a privileged port),
// not that another program holds it.
func IsPortReserved(err error) bool {
	return errors.Is(err, syscall.EACCES)
}

// ReservedPortHelp says how to free a port the OS refuses.
const ReservedPortHelp = "The system doesn't allow this program to use this port."
