//go:build windows

package cli

import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Derechos de acceso que importan (winnt.h).
const (
	fileWriteData       = 0x0002
	fileAppendData      = 0x0004
	fileWriteEA         = 0x0010
	fileDeleteChild     = 0x0040
	fileWriteAttributes = 0x0100
	deleteAcceso        = 0x00010000
	writeDAC            = 0x00040000
	writeOwner          = 0x00080000
	genericWrite        = 0x40000000
	genericAll          = 0x10000000
	inheritOnlyACE      = 0x08
)

// permiteEscribirArchivo indica si la máscara concede modificar, borrar o
// cambiar permisos o propietario de un archivo.
func permiteEscribirArchivo(m uint32) bool {
	return m&(fileWriteData|fileAppendData|fileWriteEA|fileWriteAttributes|deleteAcceso|writeDAC|writeOwner|genericWrite|genericAll) != 0
}

// permiteBorrarEnCarpeta indica si la máscara permite sustituir lo que hay
// en una carpeta (borrar hijos) o cambiar sus permisos. Crear archivos
// nuevos no cuenta: ProgramData lo concede a Usuarios por defecto y no
// permite reemplazar un archivo ajeno.
func permiteBorrarEnCarpeta(m uint32) bool {
	return m&(fileDeleteChild|deleteAcceso|writeDAC|writeOwner|genericAll) != 0
}

var sidsNoConfiables = []windows.WELL_KNOWN_SID_TYPE{
	windows.WinBuiltinUsersSid,
	windows.WinAuthenticatedUserSid,
	windows.WinWorldSid,
	windows.WinInteractiveSid,
}

// SeguridadWindows exige que la ruta sea un archivo normal cuyo propietario
// sea Administradores o SYSTEM, sin escritura para Usuarios, Usuarios
// autenticados, Todos ni Interactivo, y que su carpeta no permita a esos
// grupos sustituirlo (T018, R2-06).
func SeguridadWindows(ruta string) error {
	st, err := os.Lstat(ruta)
	if err != nil || !st.Mode().IsRegular() {
		return errors.New("no es un archivo normal")
	}
	if err := comprobarObjeto(ruta, permiteEscribirArchivo, true); err != nil {
		return err
	}
	return comprobarObjeto(filepath.Dir(ruta), permiteBorrarEnCarpeta, false)
}

func comprobarObjeto(ruta string, peligrosa func(uint32) bool, exigirPropietario bool) error {
	sd, err := windows.GetNamedSecurityInfo(ruta, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return errors.New("no se pudo leer la seguridad")
	}
	if exigirPropietario {
		owner, _, errO := sd.Owner()
		if errO != nil || owner == nil || (!owner.IsWellKnown(windows.WinBuiltinAdministratorsSid) && !owner.IsWellKnown(windows.WinLocalSystemSid)) {
			return errors.New("el propietario no es Administradores ni SYSTEM")
		}
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return errors.New("sin lista de control de acceso: acceso sin restricciones")
	}
	for i := range uint32(dacl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return errors.New("no se pudo leer la lista de control de acceso")
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE || ace.Header.AceFlags&inheritOnlyACE != 0 {
			continue
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart)) //nolint:gosec // el SID sigue a la cabecera del ACE (winnt.h)
		for _, t := range sidsNoConfiables {
			if sid.IsWellKnown(t) && peligrosa(uint32(ace.Mask)) {
				return errors.New("un grupo sin privilegios puede modificarlo")
			}
		}
	}
	return nil
}
