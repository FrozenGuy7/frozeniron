package webui

import "syscall"

// the error Windows returns for a reserved port (WSAEACCES)
var reservedErr = syscall.Errno(10013)
