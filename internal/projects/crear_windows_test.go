package projects

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// 002 RF-020b y RF-020c: una unión de Windows no saca el inventario ni la
// escritura fuera de la carpeta. Crear una unión no exige privilegios.
func TestInventarioYDestinoNoSiguenUniones(t *testing.T) {
	raiz, fuera := t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(fuera, "ajeno.dbml"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	union := filepath.Join(raiz, "union")
	if out, err := exec.CommandContext(t.Context(), "cmd", "/c", "mklink", "/J", union, fuera).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v %s", err, out)
	}
	inv, err := Inventariar(raiz, func(string) string { return "dbml" }, TopesIniciales())
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Documentos) != 0 || len(inv.Omitidos) != 1 || inv.Omitidos[0] != (Omitido{Ruta: "union", Motivo: "enlace"}) {
		t.Fatalf("inventario = %+v", inv)
	}
	for _, rel := range []string{"union/nuevo.dbml", "union/ajeno.dbml", "union"} {
		if _, _, err = Destino(raiz, rel, TopesIniciales()); err == nil {
			t.Fatalf("aceptó %s", rel)
		}
	}
}
