package js

import "syscall"

// createNoWindow evita que el escritorio abra una consola para Node.
const createNoWindow = 0x08000000

func atributosProceso() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
