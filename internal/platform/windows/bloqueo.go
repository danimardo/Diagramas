//go:build windows

package windows

import (
	"io"

	"golang.org/x/sys/windows"
)

type marca struct{ h windows.Handle }

func (m *marca) Close() error {
	if m.h == windows.InvalidHandle {
		return nil
	}
	err := windows.CloseHandle(m.h)
	m.h = windows.InvalidHandle
	return err
}

// BloquearExclusivo crea ruta y la mantiene abierta sin compartir lectura,
// escritura ni borrado (D-016-1, R-002). Mientras el proceso viva, nadie puede
// borrarla; al cerrar el identificador, también si el proceso termina de forma
// anómala, Windows la borra (FILE_FLAG_DELETE_ON_CLOSE).
func BloquearExclusivo(ruta string) (io.Closer, error) {
	p, err := windows.UTF16PtrFromString(ruta)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_WRITE|windows.DELETE, 0, nil,
		windows.CREATE_ALWAYS, windows.FILE_ATTRIBUTE_TEMPORARY|windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if err != nil {
		return nil, err
	}
	return &marca{h: h}, nil
}
