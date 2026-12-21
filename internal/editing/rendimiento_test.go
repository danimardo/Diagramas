package editing

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/languages/dbml"
)

// presupuestoCalculo es el objetivo del plan de 010 (RNF-071): calcular los
// cambios de una operación simple. No incluye la revalidación completa de la
// fuente (reanálisis y comparación de la escena), que sigue el presupuesto de
// RNF-071 por separado (T019, R1-27).
const presupuestoCalculo = 100 * time.Millisecond

// T019 · Los 100 ms cubren solo el cálculo de cambios: `dbml.Editar` sobre
// 200 tablas con el modelo ya analizado.
func TestCalculoDeCambiosEnCienMilisegundos(t *testing.T) {
	_ = reales(t)
	var b strings.Builder
	for i := range 200 {
		fmt.Fprintf(&b, "Table t%03d {\n  id int [pk]\n  nombre varchar // nota %d\n}\n\n", i, i)
	}
	fuente := b.String()
	m, _, err := compartido.dbml.Analizar(t.Context(), fuente)
	if err != nil || m == nil {
		t.Fatalf("la fuente de medición debe analizarse: %v", err)
	}
	operaciones := map[string]dbml.Edicion{
		"renombrar-tabla": {Operacion: dbml.OpRenombrarTabla, Tabla: m.Tablas[150].ID, Nombre: "pedidos"},
		"cambiar-tipo":    {Operacion: dbml.OpCambiarTipo, Tabla: m.Tablas[150].ID, Columna: "nombre", TipoDato: "text"},
		"crear-columna":   {Operacion: dbml.OpCrearColumna, Tabla: m.Tablas[199].ID, Nombre: "extra", TipoDato: "int"},
	}
	for nombre, ed := range operaciones {
		const repeticiones = 50
		duraciones := make([]time.Duration, 0, repeticiones)
		for range repeticiones {
			inicio := time.Now()
			r, err := dbml.Editar(fuente, m, ed)
			duraciones = append(duraciones, time.Since(inicio))
			if err != nil || len(r.Cambios) == 0 {
				t.Fatalf("%s: err=%v cambios=%d", nombre, err, len(r.Cambios))
			}
		}
		slices.Sort(duraciones)
		p95 := duraciones[repeticiones*95/100]
		t.Logf("%s: mediana %v, p95 %v, máximo %v (presupuesto %v, sin revalidación)", nombre, duraciones[repeticiones/2], p95, duraciones[repeticiones-1], presupuestoCalculo)
		if p95 > presupuestoCalculo {
			t.Errorf("%s: p95 %v supera %v", nombre, p95, presupuestoCalculo)
		}
	}
}
