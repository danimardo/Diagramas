package dbml

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"diagramas/internal/diagrams"
)

// Medición de la escala de D-003-1 (1.000 tablas, 10.000 columnas y 3.000
// relaciones, como el piloto de 003): análisis en Node, conversión y escena.
// Solo corre con DIAGRAMAS_MEDIR=1.
func TestMedirEscala(t *testing.T) {
	if os.Getenv("DIAGRAMAS_MEDIR") == "" {
		t.Skip("medición: DIAGRAMAS_MEDIR=1")
	}
	var b strings.Builder
	for i := range 1000 {
		fmt.Fprintf(&b, "Table t%d {\n  id integer [pk]\n", i)
		for c := 1; c < 10; c++ {
			fmt.Fprintf(&b, "  c%d varchar\n", c)
		}
		b.WriteString("}\n")
	}
	for r := range 3000 {
		fmt.Fprintf(&b, "Ref: t%d.c%d > t%d.id\n", (r*7)%1000, r%9+1, (r*13+1+r/1000*17)%1000)
	}
	fuente := b.String()
	m := NuevoMotor(analizadorDePrueba(t))
	for i := range 3 {
		inicio := time.Now()
		res, err := m.Renderizar(t.Context(), diagrams.SolicitudEscena{DocumentoID: "d", Revision: int64(i), Lenguaje: diagrams.LenguajeDBML, Fuente: fuente + strings.Repeat(" ", i)})
		if err != nil || res.Escena == nil {
			t.Fatalf("escala: %v %+v", err, res.Diagnosticos)
		}
		t.Logf("ejecución %d: %v, %d elementos y %d relaciones", i+1, time.Since(inicio), len(res.Escena.Elementos), len(res.Escena.Relaciones))
	}
}
