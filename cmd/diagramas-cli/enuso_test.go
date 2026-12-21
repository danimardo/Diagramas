package main

import (
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/inuse"
)

// 016 T008 (D-17 de 012): la CLI registra su marca en la carpeta de datos del
// usuario mientras corre, para que el actualizador no cambie el ejecutable en
// medio de una conversión; al terminar la marca desaparece.
func TestLaCLIRegistraSuMarcaDeEnUso(t *testing.T) {
	raiz := t.TempDir()
	t.Setenv("APPDATA", filepath.Join(raiz, "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(raiz, "Local"))
	datos := filepath.Join(raiz, "Roaming", "Diagramas")
	if err := os.MkdirAll(datos, 0o750); err != nil {
		t.Fatal(err)
	}
	_, cerrar := entorno()
	vivos, _, err := inuse.Detectar(datos, -1)
	if err != nil || len(vivos) != 1 || vivos[0].Tipo != inuse.TipoCLI || vivos[0].PID != os.Getpid() {
		cerrar()
		t.Fatalf("la CLI en marcha debe verse como proceso en uso: %+v %v", vivos, err)
	}
	// El propio proceso se excluye de su propia detección.
	if vivos, _, _ = inuse.Detectar(datos, os.Getpid()); len(vivos) != 0 {
		t.Fatalf("el propio PID debe excluirse: %+v", vivos)
	}
	cerrar()
	if vivos, restos, _ := inuse.Detectar(datos, -1); len(vivos) != 0 || restos != 0 {
		t.Fatalf("al terminar no debe quedar marca: %+v, restos %d", vivos, restos)
	}
}
