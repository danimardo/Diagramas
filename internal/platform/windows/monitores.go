//go:build windows

package windows

import (
	"errors"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Rect en píxeles del escritorio virtual.
type Rect struct{ X, Y, Ancho, Alto int }

// Monitor con su área completa y su área de trabajo (sin la barra de tareas).
type Monitor struct {
	ID        string
	Pantalla  Rect
	Trabajo   Rect
	Principal bool
}

type rect struct{ izquierda, arriba, derecha, abajo int32 }

// monitorInfoEx es MONITORINFOEXW.
type monitorInfoEx struct {
	tamano      uint32
	pantalla    rect
	trabajo     rect
	marcas      uint32
	dispositivo [32]uint16
}

const monitorPrincipal = 1 // MONITORINFOF_PRIMARY

var (
	enumDisplayMonitors = user32.NewProc("EnumDisplayMonitors")
	getMonitorInfoW     = user32.NewProc("GetMonitorInfoW")

	// Windows limita las retrollamadas creadas: se crea una sola vez y las
	// lecturas se serializan.
	lectura      sync.Mutex
	encontrados  []uintptr
	retrollamada = windows.NewCallback(func(monitor, _, _, _ uintptr) uintptr {
		encontrados = append(encontrados, monitor)
		return 1
	})
)

func aRect(r rect) Rect {
	return Rect{X: int(r.izquierda), Y: int(r.arriba), Ancho: int(r.derecha - r.izquierda), Alto: int(r.abajo - r.arriba)}
}

// Monitores devuelve los monitores conectados.
func Monitores() ([]Monitor, error) {
	lectura.Lock()
	defer lectura.Unlock()
	encontrados = encontrados[:0]
	if r, _, err := enumDisplayMonitors.Call(0, 0, retrollamada, 0); r == 0 {
		return nil, err
	}
	ms := make([]Monitor, 0, len(encontrados))
	for _, h := range encontrados {
		info := monitorInfoEx{tamano: uint32(unsafe.Sizeof(monitorInfoEx{}))}
		if r, _, _ := getMonitorInfoW.Call(h, uintptr(unsafe.Pointer(&info))); r == 0 { //nolint:gosec // GetMonitorInfoW exige un puntero a la estructura de salida
			continue
		}
		ms = append(ms, Monitor{
			ID:        windows.UTF16ToString(info.dispositivo[:]),
			Pantalla:  aRect(info.pantalla),
			Trabajo:   aRect(info.trabajo),
			Principal: info.marcas&monitorPrincipal != 0,
		})
	}
	if len(ms) == 0 {
		return nil, errors.New("sin monitores")
	}
	return ms, nil
}
