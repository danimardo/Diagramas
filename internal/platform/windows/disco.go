//go:build windows

package windows

import "golang.org/x/sys/windows"

// EspacioLibre devuelve los bytes disponibles para el usuario en el volumen de
// dir (CA-016-A: espacio del paquete más 50 MB).
func EspacioLibre(dir string) (uint64, error) {
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	var libre, total, totalLibre uint64
	if err := windows.GetDiskFreeSpaceEx(p, &libre, &total, &totalLibre); err != nil {
		return 0, err
	}
	return libre, nil
}
