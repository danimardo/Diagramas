//go:build windows

package cli

import (
	"strings"

	"golang.org/x/sys/windows"
)

// rutaReal devuelve la ruta real de un archivo o carpeta existente según el
// sistema: ya sin enlaces simbólicos, uniones, puntos de montaje, nombres
// cortos 8.3, unidades SUBST ni diferencias de mayúsculas (T020, R2-34). La
// obtiene del identificador abierto (GetFinalPathNameByHandle), no de una
// comparación de texto.
func rutaReal(ruta string) (string, error) {
	p, err := windows.UTF16PtrFromString(ruta)
	if err != nil {
		return "", err
	}
	h, err := windows.CreateFile(p, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return "", err
	}
	defer func() { _ = windows.CloseHandle(h) }()
	buf := make([]uint16, 512)
	for {
		n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), volumeNameDOS) //nolint:gosec // len(buf) es 512 o el tamaño que devolvió el sistema
		if err != nil {
			return "", err
		}
		if int(n) <= len(buf) {
			return quitarPrefijoDispositivo(windows.UTF16ToString(buf[:n])), nil
		}
		buf = make([]uint16, n+1)
	}
}

// quitarPrefijoDispositivo convierte «\\?\C:\x» en «C:\x» y «\\?\UNC\s\c» en
// «\\s\c».
func quitarPrefijoDispositivo(r string) string {
	if t, ok := strings.CutPrefix(r, `\\?\UNC\`); ok {
		return `\\` + t
	}
	return strings.TrimPrefix(r, `\\?\`)
}

// rutaNoValida rechaza las rutas que apuntan a dispositivos o a flujos
// alternativos de datos (archivo.ext:flujo), que no son archivos de la
// persona.
func rutaNoValida(ruta string) string {
	if strings.HasPrefix(ruta, `\\.\`) || strings.HasPrefix(ruta, `\\?\GLOBALROOT`) {
		return "dispositivo"
	}
	resto := ruta
	if t, ok := strings.CutPrefix(resto, `\\?\`); ok {
		resto = t
	}
	if len(resto) >= 2 && resto[1] == ':' {
		resto = resto[2:]
	}
	if strings.Contains(resto, ":") {
		return "flujo-alternativo"
	}
	return ""
}

// volumeNameDOS es VOLUME_NAME_DOS: ruta con letra de unidad o UNC.
const volumeNameDOS = 0
