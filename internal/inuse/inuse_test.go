//go:build windows

package inuse

import (
	"os"
	"path/filepath"
	"testing"

	winplat "diagramas/internal/platform/windows"
)

// R-002 y D-016-1: un archivo bloqueado indica un proceso vivo; uno sin
// bloqueo es un resto de un cierre anómalo y se borra.
func TestDetectarVivosYRestos(t *testing.T) {
	dir := t.TempDir()
	marca, err := Registrar(dir, 4242, TipoCLI, winplat.BloquearExclusivo)
	if err != nil {
		t.Fatal(err)
	}
	propia, err := Registrar(dir, 7, TipoEscritorio, winplat.BloquearExclusivo)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = propia.Close() }()
	resto := filepath.Join(dir, Carpeta, "escritorio-999")
	if err := os.WriteFile(resto, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	ajeno := filepath.Join(dir, Carpeta, "leeme.txt")
	if err := os.WriteFile(ajeno, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	vivos, restos, err := Detectar(dir, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(vivos) != 1 || vivos[0].PID != 4242 || vivos[0].Tipo != TipoCLI {
		t.Fatalf("vivos %+v", vivos)
	}
	if restos != 1 {
		t.Fatalf("restos %d", restos)
	}
	if _, err := os.Stat(resto); !os.IsNotExist(err) {
		t.Fatal("el resto debía borrarse")
	}
	if _, err := os.Stat(ajeno); err != nil {
		t.Fatal("un archivo ajeno al patrón no se toca")
	}

	// Al terminar el proceso (cerrar la marca) deja de contar.
	if err := marca.Close(); err != nil {
		t.Fatal(err)
	}
	vivos, _, err = Detectar(dir, 7)
	if err != nil || len(vivos) != 0 {
		t.Fatalf("tras cerrar: %+v, %v", vivos, err)
	}
}

func TestDetectarSinCarpeta(t *testing.T) {
	vivos, restos, err := Detectar(t.TempDir(), 0)
	if err != nil || len(vivos) != 0 || restos != 0 {
		t.Fatalf("%v %d %v", vivos, restos, err)
	}
}

func TestRegistrarRechazaTipoDesconocido(t *testing.T) {
	if _, err := Registrar(t.TempDir(), 1, Tipo("x/../y"), winplat.BloquearExclusivo); err == nil {
		t.Fatal("tipo desconocido")
	}
}
