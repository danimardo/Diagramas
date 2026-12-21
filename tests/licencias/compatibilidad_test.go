// Package licencias comprueba que todo lo que se distribuye con Diagramas
// tiene una licencia compatible con Apache-2.0 y su aviso (T016, T036,
// ASM-008, CON-015). Forma parte de verify: bloquea el paquete.
package licencias

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/licenses"
)

const raiz = "../.."

func TestLicenciasCompatiblesYConAviso(t *testing.T) {
	inv, err := licenses.Generar(raiz)
	if err != nil {
		t.Fatalf("no se pudo generar el inventario (¿npm ci en frontend/ y motores/js/?): %v", err)
	}
	if len(inv.Componentes) == 0 {
		t.Fatal("inventario vacío")
	}
	for _, p := range licenses.Comprobar(inv) {
		t.Error(p)
	}
	// T036: las fuentes OFL incluidas en el paquete figuran en el inventario.
	for _, fuente := range []string{"@fontsource/inter", "@fontsource/jetbrains-mono"} {
		encontrada := false
		for _, c := range inv.Componentes {
			if c.Nombre == fuente && c.Licencia == "OFL-1.1" {
				encontrada = true
			}
		}
		if !encontrada {
			t.Errorf("falta la fuente %s con OFL-1.1", fuente)
		}
	}
	// T036: si vuelve el auxiliar Rust de 011, su Cargo.lock debe entrar en el inventario.
	if _, err := os.Stat(filepath.Join(raiz, "Cargo.lock")); err == nil {
		t.Error("hay Cargo.lock: añadir las dependencias Rust al generador de licencias")
	}
}

// El inventario incrustado debe coincidir con el grafo actual: si cambian
// go.mod o los archivos de bloqueo, hay que regenerarlo.
func TestInventarioIncrustadoAlDia(t *testing.T) {
	inv, err := licenses.Generar(raiz)
	if err != nil {
		t.Fatal(err)
	}
	fresco, err := licenses.Codificar(inv)
	if err != nil {
		t.Fatal(err)
	}
	actual, err := licenses.Leer()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.TrimSpace(fresco), bytes.TrimSpace(actual)) {
		t.Fatal("el inventario incrustado no está al día: ejecute `wails3 task licencias`")
	}
	if !strings.Contains(string(actual), `"formato": 1`) {
		t.Fatal("formato de inventario inesperado")
	}
}
