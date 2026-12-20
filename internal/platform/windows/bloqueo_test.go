//go:build windows

package windows

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBloquearExclusivoImpideBorrarYSeLiberaAlCerrar(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "en-uso", "cli-1")
	if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
		t.Fatal(err)
	}
	c, err := BloquearExclusivo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(ruta); err == nil {
		t.Fatal("un archivo bloqueado no se puede borrar")
	}
	if err := c.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ruta); !os.IsNotExist(err) {
		t.Fatal("al cerrar, la marca desaparece (FILE_FLAG_DELETE_ON_CLOSE)")
	}
}

func TestEspacioLibre(t *testing.T) {
	n, err := EspacioLibre(t.TempDir())
	if err != nil || n == 0 {
		t.Fatalf("%d %v", n, err)
	}
	if _, err := EspacioLibre(`Q:\no\existe\nunca`); err == nil {
		t.Fatal("una unidad inexistente es un error")
	}
}

func TestVersionSistema(t *testing.T) {
	if v := VersionSistema(); len(v) < len("Windows 1.0.0") || v[:8] != "Windows " {
		t.Fatalf("versión %q", v)
	}
}
