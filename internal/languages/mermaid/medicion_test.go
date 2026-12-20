package mermaid

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"diagramas/internal/diagrams"
)

// Medición de escala (D-003-1, como el piloto de 003): un flujo de 1.000
// nodos y 3.000 aristas, dibujo, escena y símbolos. Solo corre con
// DIAGRAMAS_MEDIR=1.
func TestMedirEscala(t *testing.T) {
	if os.Getenv("DIAGRAMAS_MEDIR") == "" {
		t.Skip("medición: DIAGRAMAS_MEDIR=1")
	}
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for i := range 1000 {
		fmt.Fprintf(&b, "  n%d[Nodo %d]\n", i, i)
	}
	for r := range 3000 {
		fmt.Fprintf(&b, "  n%d --> n%d\n", (r*7)%1000, (r*13+1+r/1000*17)%1000)
	}
	fuente := b.String()
	m := NuevoMotor(analizadorDePrueba(t))
	for i := range 3 {
		inicio := time.Now()
		res, err := m.Renderizar(t.Context(), diagrams.SolicitudEscena{DocumentoID: "d", Revision: int64(i), Lenguaje: diagrams.LenguajeMermaid, Fuente: fuente + strings.Repeat(" ", i)})
		if err != nil || res.Escena == nil {
			t.Fatalf("escala: %v %+v", err, res.Diagnosticos)
		}
		t.Logf("ejecución %d: %v, %d elementos y %d relaciones", i+1, time.Since(inicio), len(res.Escena.Elementos), len(res.Escena.Relaciones))
	}
}
