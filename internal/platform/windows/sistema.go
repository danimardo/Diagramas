//go:build windows

package windows

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// VersionSistema describe la versión de Windows para el paquete de
// diagnóstico (RF-077), sin datos del usuario ni del equipo.
func VersionSistema() string {
	v := windows.RtlGetVersion()
	return fmt.Sprintf("Windows %d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
}

// CarpetaDocumentos es la carpeta Documentos del usuario, o "" si Windows no
// la da.
func CarpetaDocumentos() string {
	ruta, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0)
	if err != nil {
		return ""
	}
	return ruta
}
