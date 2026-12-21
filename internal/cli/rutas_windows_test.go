//go:build windows

package cli

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// T020 (R2-34): uniones, puntos de montaje, rutas UNC, nombres cortos y
// flujos alternativos, con la ruta real comprobada tras resolver.

func TestFlujosAlternativosYDispositivosSeRechazan(t *testing.T) {
	base := t.TempDir()
	doc := escribir(t, filepath.Join(base, "a.dbml"), "x")
	for _, ruta := range []string{doc + ":secreto", doc + "::$DATA", `\\.\NUL`, `\\.\C:`, `\\?\GLOBALROOT\Device\x`} {
		if _, err := rutaSegura(ruta); !errors.Is(err, errRutaNoValida(err)) || err == nil {
			t.Errorf("%q debía rechazarse: %v", ruta, err)
		}
	}
	r, err := NuevasRaices([]string{base}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Cerrar()
	if _, err := r.Leer(doc+":secreto", 10); err == nil {
		t.Fatal("un flujo alternativo no debe leerse")
	}
	if _, _, err := Recorrer(doc+":flujo", OpcionesRecorrido{MaxProfundidad: -1}); err == nil {
		t.Fatal("una entrada con flujo alternativo debe rechazarse")
	}
	// Un flujo real existente tampoco se alcanza.
	if err := os.WriteFile(doc+":oculto", []byte("flujo"), 0o600); err == nil {
		if b, err := r.Leer(doc+":oculto", 10); err == nil {
			t.Fatalf("se leyó un flujo alternativo: %q", b)
		}
	}
}

func errRutaNoValida(err error) error { return err }

func TestNombresCortosYMayusculas(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "Carpeta con nombre largo")
	doc := escribir(t, filepath.Join(dir, "Documento Largo.dbml"), "x")
	fuera := escribir(t, filepath.Join(base, "Otra carpeta larga", "secreto.txt"), "no")

	corto := func(p string) string {
		u, _ := windows.UTF16PtrFromString(p)
		buf := make([]uint16, 512)
		n, err := windows.GetShortPathName(u, &buf[0], uint32(len(buf)))
		if err != nil || n == 0 {
			return p
		}
		return windows.UTF16ToString(buf[:n])
	}
	cortoDoc := corto(doc)
	if cortoDoc == doc {
		t.Skip("el volumen no genera nombres cortos 8.3: NO COMPROBADO aquí")
	}
	r, err := NuevasRaices([]string{dir}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Cerrar()
	if b, errL := r.Leer(cortoDoc, 10); errL != nil || string(b) != "x" {
		t.Fatalf("nombre corto dentro de la raíz: %q %v (%s)", b, errL, cortoDoc)
	}
	if _, errL := r.Leer(corto(fuera), 10); !errors.Is(errL, ErrLecturaDenegada) {
		t.Fatalf("nombre corto fuera de la raíz: %v", errL)
	}
	// La raíz abierta por su nombre corto equivale a la larga.
	r2, err := NuevasRaices([]string{corto(dir)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Cerrar()
	if !iguales(r2.Reales()[0], r.Reales()[0]) {
		t.Fatalf("raíces distintas: %v y %v", r2.Reales(), r.Reales())
	}
	// Mayúsculas y minúsculas.
	if _, err := r.Leer(strings.ToUpper(doc), 10); err != nil {
		t.Fatalf("mayúsculas: %v", err)
	}
}

func TestUnidadSubstSeResuelveAlDestinoReal(t *testing.T) {
	base := t.TempDir()
	escribir(t, filepath.Join(base, "a.dbml"), "x")
	letra := ""
	for _, l := range "XYZWVU" {
		if _, err := os.Stat(string(l) + `:\`); err != nil {
			letra = string(l) + ":"
			break
		}
	}
	if letra == "" {
		t.Skip("sin letra de unidad libre")
	}
	if err := exec.CommandContext(context.Background(), "subst", letra, base).Run(); err != nil {
		t.Skipf("subst no disponible: %v", err)
	}
	defer func() { _ = exec.CommandContext(context.Background(), "subst", letra, "/d").Run() }()
	real, err := rutaSegura(letra + `\a.dbml`)
	if err != nil {
		t.Fatal(err)
	}
	if !iguales(filepath.Dir(real), mustReal(t, base)) {
		t.Fatalf("la unidad SUBST no se resolvió: %s", real)
	}
}

func mustReal(t *testing.T, p string) string {
	t.Helper()
	r, err := rutaReal(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestPrefijosUNC(t *testing.T) {
	casos := map[string]string{
		`\\?\C:\a\b`:               `C:\a\b`,
		`\\?\UNC\servidor\rec\a`:   `\\servidor\rec\a`,
		`C:\sin\prefijo`:           `C:\sin\prefijo`,
		`\\servidor\recurso\x.txt`: `\\servidor\recurso\x.txt`,
	}
	for in, quiere := range casos {
		if got := quitarPrefijoDispositivo(in); got != quiere {
			t.Errorf("%q → %q, quiero %q", in, got, quiere)
		}
	}
	// Una raíz UNC contiene a sus archivos y no a los de otro recurso.
	if _, ok := relativaDentro(`\\srv\rec`, `\\srv\rec\a\b.dbml`); !ok {
		t.Error(`\\srv\rec debe contener \\srv\rec\a\b.dbml`)
	}
	if _, ok := relativaDentro(`\\srv\rec`, `\\srv\otro\a.dbml`); ok {
		t.Error("otro recurso del mismo servidor no está dentro")
	}
	if _, ok := relativaDentro(`\\srv\rec`, `\\srv\recurso\a.dbml`); ok {
		t.Error("un prefijo de texto no es contención")
	}
}

// Un recurso compartido real: el recurso administrativo C$ de la propia
// máquina. Normalmente exige administrador; si no se puede abrir, la prueba
// queda sin comprobar.
func TestRutaUNCReal(t *testing.T) {
	base := t.TempDir()
	doc := escribir(t, filepath.Join(base, "a.dbml"), "x")
	vol := filepath.VolumeName(doc)
	if len(vol) != 2 {
		t.Skip("volumen no estándar")
	}
	unc := `\\localhost\` + vol[:1] + `$` + doc[2:]
	if _, err := os.Stat(unc); err != nil {
		t.Skipf("NO COMPROBADO: no hay acceso a %s sin administrador: %v", `\\localhost\`+vol[:1]+`$`, err)
	}
	real, err := rutaSegura(unc)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(real, `\\`) && !iguales(real, mustReal(t, doc)) {
		t.Fatalf("ruta real inesperada %q", real)
	}
}

func TestUnionDeDirectoriosComoRaiz(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	escribir(t, filepath.Join(real, "a.dbml"), "x")
	unir(t, filepath.Join(base, "atajo"), real)
	// Entrada explícita a través de una unión: la persona la eligió; la raíz
	// es el destino real.
	hs, _, err := Recorrer(filepath.Join(base, "atajo"), OpcionesRecorrido{MaxProfundidad: -1})
	if err != nil || len(hs) != 1 || !iguales(filepath.Dir(hs[0].Ruta), mustReal(t, real)) {
		t.Fatalf("%+v %v", hs, err)
	}
}

// El volumen de las pruebas no crea nombres 8.3, pero el del sistema ya los
// tiene: PROGRA~1 debe resolverse a la carpeta real.
func TestNombreCortoDelSistema(t *testing.T) {
	sistema := os.Getenv("SystemDrive")
	if sistema == "" {
		sistema = "C:"
	}
	if _, err := os.Stat(sistema + `\PROGRA~1`); err != nil {
		t.Skip("NO COMPROBADO: sin PROGRA~1 en este equipo")
	}
	corto, err := rutaSegura(sistema + `\PROGRA~1`)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(corto, "~") {
		t.Fatalf("el nombre corto no se resolvió: %s", corto)
	}
}
