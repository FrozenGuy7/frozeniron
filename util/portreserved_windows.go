package util

import (
	"errors"
	"syscall"
)

// wsaeacces is what bind returns for a port in a range Windows has reserved (Hyper-V, WinNAT, Docker): "An attempt
// was made to access a socket in a way forbidden by its access permissions."
const wsaeacces = syscall.Errno(10013)

// IsPortReserved reports whether a listen error means the OS refuses the port itself, not that another program holds
// it.
func IsPortReserved(err error) bool {
	return errors.Is(err, wsaeacces)
}

// ReservedPortHelp says how to free a port Windows has reserved.
const ReservedPortHelp = "Windows has reserved this port, usually for Hyper-V or WinNAT. To free it, run " +
	"`net stop winnat` and then `net start winnat` in a Command Prompt opened as administrator. " +
	"`netsh interface ipv4 show excludedportrange protocol=tcp` lists the reserved ranges."
