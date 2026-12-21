//go:build windows

package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

// T018 (R2-06): el archivo de configuración administrada solo vale si su
// propietario es Administradores o SYSTEM y Usuarios no puede escribirlo.

// Un archivo creado por un usuario estándar no es de confianza: lo posee la
// propia cuenta.
func TestSeguridadRechazaArchivoDeUsuarioEstandar(t *testing.T) {
	if windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("con un token elevado el propietario por defecto es Administradores")
	}
	pd := t.TempDir()
	ruta := escribir(t, RutaAdministrada(pd), `{"formato":1,"raicesLectura":[]}`)
	if err := SeguridadWindows(ruta); err == nil {
		t.Fatal("un archivo de un usuario estándar debe rechazarse")
	}
	_, err := LeerAdministrada(pd, SeguridadWindows)
	if !errors.Is(err, ErrAdministradaInsegura) {
		t.Fatalf("debe ignorarse: %v", err)
	}
}

// La prueba positiva y la de «Usuarios puede escribir» exigen un token
// elevado, que quien ejecuta no siempre tiene.
func TestSeguridadConArchivoDeAdministrador(t *testing.T) {
	if !windows.GetCurrentProcessToken().IsElevated() {
		t.Skip("NO COMPROBADO: exige un proceso elevado para crear un archivo de Administradores")
	}
	pd := t.TempDir()
	ruta := escribir(t, RutaAdministrada(pd), `{"formato":1,"raicesLectura":[]}`)
	if err := SeguridadWindows(ruta); err != nil {
		t.Fatalf("archivo de Administradores con permisos por defecto: %v", err)
	}
	// Se concede escritura a Usuarios con icacls y debe rechazarse.
	if err := ejecutarIcacls(ruta, "/grant", "*S-1-5-32-545:(W)"); err != nil {
		t.Fatal(err)
	}
	if err := SeguridadWindows(ruta); err == nil {
		t.Fatal("Usuarios con escritura debe rechazarse")
	}
}

func TestMascarasDeEscritura(t *testing.T) {
	const (
		lectura  = 0x120089 // FILE_GENERIC_READ
		escritur = 0x120116 // FILE_GENERIC_WRITE
		total    = 0x1F01FF
	)
	if permiteEscribirArchivo(lectura) {
		t.Error("lectura no es escritura")
	}
	if !permiteEscribirArchivo(escritur) || !permiteEscribirArchivo(total) || !permiteEscribirArchivo(0x10000) || !permiteEscribirArchivo(0x40000) {
		t.Error("escritura, control total, DELETE y WRITE_DAC deben contar")
	}
	if !permiteEscribirArchivo(0x40000000) || !permiteEscribirArchivo(0x10000000) {
		t.Error("GENERIC_WRITE y GENERIC_ALL deben contar")
	}
	if permiteBorrarEnCarpeta(0x2) || !permiteBorrarEnCarpeta(0x40) {
		t.Error("en la carpeta, crear archivos (0x2) está permitido y borrar hijos (0x40) no")
	}
}

func TestSeguridadRechazaEnlaceYAusente(t *testing.T) {
	if err := SeguridadWindows(filepath.Join(t.TempDir(), "no-existe.json")); err == nil {
		t.Fatal("ausente")
	}
	if err := SeguridadWindows(os.TempDir()); err == nil {
		t.Fatal("una carpeta no es un archivo de configuración")
	}
}

func ejecutarIcacls(ruta string, args ...string) error {
	return exec.CommandContext(context.Background(), "icacls", append([]string{ruta}, args...)...).Run()
}

// La parte de permisos (sin el propietario) sí se comprueba sin elevar: el
// dueño de un archivo puede cambiar su propia lista de acceso.
func TestSeguridadPermisosDeUsuarios(t *testing.T) {
	ruta := escribir(t, filepath.Join(t.TempDir(), "cli.json"), "{}")
	if err := comprobarObjeto(ruta, permiteEscribirArchivo, false); err != nil {
		t.Skipf("la carpeta temporal ya da acceso a grupos amplios: %v", err)
	}
	for _, sid := range []string{"*S-1-5-32-545", "*S-1-5-11", "*S-1-1-0"} {
		if err := ejecutarIcacls(ruta, "/grant", sid+":(W)"); err != nil {
			t.Fatalf("icacls %s: %v", sid, err)
		}
		if err := comprobarObjeto(ruta, permiteEscribirArchivo, false); err == nil {
			t.Fatalf("%s con escritura debía rechazarse", sid)
		}
		if err := ejecutarIcacls(ruta, "/remove:g", sid); err != nil {
			t.Fatal(err)
		}
		if err := comprobarObjeto(ruta, permiteEscribirArchivo, false); err != nil {
			t.Fatalf("tras retirar %s: %v", sid, err)
		}
	}
	// Solo lectura para Usuarios no es un problema.
	if err := ejecutarIcacls(ruta, "/grant", "*S-1-5-32-545:(R)"); err != nil {
		t.Fatal(err)
	}
	if err := comprobarObjeto(ruta, permiteEscribirArchivo, false); err != nil {
		t.Fatalf("Usuarios con lectura: %v", err)
	}
}
