//go:build windows

// Package jobs contiene procesos hijos en un Job Object de Windows con
// límite de memoria por proceso y muerte del árbol al cerrar (D-007-2,
// R-005). Solo lo usa el motor PlantUML opcional de 007.
package jobs

import (
	"errors"
	"math"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ErrLimite indica un límite de memoria no válido.
var ErrLimite = errors.New("límite de memoria no válido")

// Trabajo es un Job Object abierto.
type Trabajo struct {
	mu sync.Mutex
	h  windows.Handle
}

// Nuevo crea un Job Object que limita la memoria de cada proceso a
// limiteBytes y termina todos sus procesos al cerrarse.
func Nuevo(limiteBytes uint64) (*Trabajo, error) {
	if limiteBytes == 0 {
		return nil, ErrLimite
	}
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, err
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_PROCESS_MEMORY | windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	info.ProcessMemoryLimit = uintptr(limiteBytes)
	//nolint:gosec // G103: la API de Windows recibe la estructura por puntero.
	if _, err = windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		_ = windows.CloseHandle(h)
		return nil, err
	}
	return &Trabajo{h: h}, nil
}

// Asignar mete el proceso pid en el trabajo. Entre el arranque y la
// asignación hay una ventana breve en la que el proceso no está limitado.
func (t *Trabajo) Asignar(pid int) error {
	if pid <= 0 || pid > math.MaxUint32 {
		return windows.ERROR_INVALID_PARAMETER
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.h == 0 {
		return windows.ERROR_INVALID_HANDLE
	}
	p, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		return err
	}
	defer func() { _ = windows.CloseHandle(p) }()
	return windows.AssignProcessToJobObject(t.h, p)
}

// Terminar mata todos los procesos del trabajo (cancelación).
func (t *Trabajo) Terminar() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.h == 0 {
		return nil
	}
	return windows.TerminateJobObject(t.h, 1)
}

// Cerrar libera el trabajo; por KILL_ON_JOB_CLOSE mata los procesos que
// queden. Es idempotente.
func (t *Trabajo) Cerrar() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.h == 0 {
		return nil
	}
	err := windows.CloseHandle(t.h)
	t.h = 0
	return err
}
