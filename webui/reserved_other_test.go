//go:build !windows

package webui

import "syscall"

var reservedErr = syscall.EACCES
