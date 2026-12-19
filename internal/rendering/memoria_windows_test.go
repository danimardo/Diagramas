package rendering_test

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

// contadoresMemoria es PROCESS_MEMORY_COUNTERS de psapi.
type contadoresMemoria struct {
	cb                         uint32
	pageFaultCount             uint32
	peakWorkingSetSize         uintptr
	workingSetSize             uintptr
	quotaPeakPagedPoolUsage    uintptr
	quotaPagedPoolUsage        uintptr
	quotaPeakNonPagedPoolUsage uintptr
	quotaNonPagedPoolUsage     uintptr
	pagefileUsage              uintptr
	peakPagefileUsage          uintptr
}

var procMemoria = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

// picoMemoriaMB devuelve el pico del conjunto de trabajo de un proceso en
// MiB (el de este proceso con pid 0), la misma medida que R-008.
func picoMemoriaMB(pid int) (float64, error) {
	h := windows.CurrentProcess()
	if pid != 0 {
		var err error
		h, err = windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
		if err != nil {
			return 0, err
		}
		defer func() { _ = windows.CloseHandle(h) }()
	}
	var c contadoresMemoria
	c.cb = uint32(unsafe.Sizeof(c))
	r, _, err := procMemoria.Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.cb))
	if r == 0 {
		return 0, errors.Join(errors.New("K32GetProcessMemoryInfo"), err)
	}
	return float64(c.peakWorkingSetSize) / (1 << 20), nil
}
