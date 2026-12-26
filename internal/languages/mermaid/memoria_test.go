package mermaid

import "testing"

// 002 T093 (RF-088): los análisis en memoria se cuentan, se vacían y se
// rehacen al pedirlos de nuevo.
func TestAnalisisEnMemoriaSeVacian(t *testing.T) {
	a := analizadorDePrueba(t)
	const fuente = "flowchart LR\n  A --> B\n"
	a.Vaciar()
	for range 2 {
		if _, _, err := a.Dibujar(t.Context(), fuente); err != nil {
			t.Fatal(err)
		}
		if a.EnMemoria() != 1 {
			t.Fatalf("en memoria %d", a.EnMemoria())
		}
		a.Vaciar()
		if a.EnMemoria() != 0 {
			t.Fatalf("tras vaciar quedan %d", a.EnMemoria())
		}
	}
}
