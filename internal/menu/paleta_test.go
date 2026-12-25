package menu_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"diagramas/internal/menu"
)

// 002 T048: la paleta de órdenes ofrece las entradas del menú con su atajo.
func TestPaletaConLasMismasOrdenesQueElMenu(t *testing.T) {
	b, err := os.ReadFile("../../frontend/src/features/ventana/paleta.ts")
	if err != nil {
		t.Fatal(err)
	}
	resto := string(b)
	n := 0
	for _, m := range menu.Estructura() {
		for _, e := range m.Entradas {
			if e.Accion == "" {
				continue
			}
			linea := fmt.Sprintf(`{ accion: %q, clave: %q, atajo: %q }`, e.Accion, e.Etiqueta, e.Atajo)
			i := strings.Index(resto, linea)
			if i < 0 {
				t.Fatalf("falta o está desordenada: %s", linea)
			}
			resto = resto[i+len(linea):]
			n++
		}
	}
	if total := strings.Count(string(b), "{ accion: "); total != n {
		t.Errorf("la paleta tiene %d órdenes y el menú %d", total, n)
	}
}
