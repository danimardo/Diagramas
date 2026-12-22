//go:build windows

package claves

import (
	"errors"

	"golang.org/x/sys/windows"
)

// restringirAlUsuario sustituye la lista de control de acceso del archivo por
// una sola entrada, la del usuario actual, y corta la herencia: ni
// Administradores, ni SYSTEM, ni Usuarios, ni la carpeta madre dan acceso.
func restringirAlUsuario(ruta string) error {
	sid, err := sidUsuario()
	if err != nil {
		return err
	}
	acl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{{
		AccessPermissions: windows.GENERIC_ALL,
		AccessMode:        windows.GRANT_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee: windows.TRUSTEE{
			TrusteeForm:  windows.TRUSTEE_IS_SID,
			TrusteeType:  windows.TRUSTEE_IS_USER,
			TrusteeValue: windows.TrusteeValueFromSID(sid),
		},
	}}, nil)
	if err != nil {
		return err
	}
	return windows.SetNamedSecurityInfo(ruta, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil)
}

func sidUsuario() (*windows.SID, error) {
	t := windows.GetCurrentProcessToken()
	u, err := t.GetTokenUser()
	if err != nil {
		return nil, err
	}
	return u.User.Sid, nil
}

// SoloElUsuario dice si el archivo solo concede acceso al usuario actual: una
// única entrada de acceso permitido con su SID y la herencia cortada. Lo usan
// las pruebas y la comprobación de la propia herramienta.
func SoloElUsuario(ruta string) (bool, error) {
	sd, err := windows.GetNamedSecurityInfo(ruta, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, err
	}
	control, _, err := sd.Control()
	if err != nil {
		return false, err
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		return false, nil
	}
	dacl, _, err := sd.DACL()
	if err != nil || dacl == nil {
		return false, err
	}
	if dacl.AceCount != 1 {
		return false, nil
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err = windows.GetAce(dacl, 0, &ace); err != nil {
		return false, err
	}
	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
		return false, nil
	}
	yo, err := sidUsuario()
	if err != nil {
		return false, err
	}
	otro := (*windows.SID)(unsafePointer(&ace.SidStart))
	if otro == nil {
		return false, errors.New("ACE sin SID")
	}
	return windows.EqualSid(yo, otro), nil
}
