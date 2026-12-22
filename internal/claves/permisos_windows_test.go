//go:build windows

package claves

import (
	"os"
	"path/filepath"
	"testing"
)

// Los archivos privados solo dan acceso al usuario; los públicos conservan los
// permisos heredados.
func TestPrivadasSoloParaElUsuario(t *testing.T) {
	r := generar(t)
	for _, ruta := range []string{r.Politica.ArchivoPrivado, r.Actualizador.ArchivoPrivado} {
		ok, err := SoloElUsuario(ruta)
		if err != nil || !ok {
			t.Fatalf("%s: solo usuario=%v err=%v", ruta, ok, err)
		}
		// El propio usuario sigue pudiendo leerlas.
		if _, err = os.ReadFile(ruta); err != nil {
			t.Fatal(err)
		}
	}
	if ok, _ := SoloElUsuario(r.Politica.ArchivoPublico); ok {
		t.Fatal("la pública no necesita permisos restringidos")
	}
	// La comprobación distingue un archivo normal.
	normal := filepath.Join(t.TempDir(), "x")
	_ = os.WriteFile(normal, []byte("x"), 0o600)
	if ok, _ := SoloElUsuario(normal); ok {
		t.Fatal("un archivo con permisos heredados no es solo del usuario")
	}
}
