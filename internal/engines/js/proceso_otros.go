//go:build !windows

package js

import "syscall"

func atributosProceso() *syscall.SysProcAttr { return nil }
