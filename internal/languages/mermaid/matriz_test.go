package mermaid

import (
	"testing"

	"diagramas/internal/languages/sequence"
)

func fila(m []CapacidadEdicion, op OperacionEdicion) (CapacidadEdicion, bool) {
	for _, c := range m {
		if c.Operacion == op {
			return c, true
		}
	}
	return CapacidadEdicion{}, false
}

// T011 · D-009-2 (opción A) y RF-116 (26-12-2026): en las familias con
// escena, estilos, etiquetas y mover (al complemento) admitidos;
// redimensionar deshabilitado con el motivo «Mermaid calcula la distribución».
func TestMatrizFamiliaConEscena(t *testing.T) {
	m, ok := MatrizEdicion("flowchart")
	if !ok {
		t.Fatal("flowchart sin matriz")
	}
	casos := []struct {
		op       OperacionEdicion
		admitida bool
		modo     ModoEdicion
		motivo   string
	}{
		{OpEstilos, true, ModoComplemento, ""},
		{OpCambiarEtiqueta, true, ModoEdicionMinima, ""},
		{OpMover, true, ModoComplemento, ""},
		{OpRedimensionar, false, ModoNoAdmitida, CodigoEdicionDistribucion},
	}
	if len(m) != len(casos) {
		t.Fatalf("filas %+v", m)
	}
	for _, c := range casos {
		f, ok := fila(m, c.op)
		if !ok || f.Admitida != c.admitida || f.Modo != c.modo || f.Motivo != c.motivo {
			t.Errorf("%s: %+v", c.op, f)
		}
	}
}

// T011 · Fallo: una familia de solo visualización no puede ligar una
// etiqueta con la fuente; una excluida o desconocida no tiene matriz.
func TestMatrizSoloVisualizacionYExcluidas(t *testing.T) {
	m, ok := MatrizEdicion("xychart")
	if !ok {
		t.Fatal("xychart sin matriz")
	}
	for _, f := range m {
		if f.Operacion == OpMover {
			if !f.Admitida || f.Modo != ModoComplemento {
				t.Errorf("mover: %+v", f)
			}
			continue
		}
		if f.Admitida || f.Modo != ModoNoAdmitida {
			t.Errorf("%s admitida en una familia de solo visualización", f.Operacion)
		}
	}
	if f, _ := fila(m, OpCambiarEtiqueta); f.Motivo != CodigoEdicionSoloVisualizacion {
		t.Errorf("motivo %q", f.Motivo)
	}
	if f, _ := fila(m, OpRedimensionar); f.Motivo != CodigoEdicionDistribucion {
		t.Errorf("motivo de redimensionar %q", f.Motivo)
	}
	for _, id := range []string{"zenuml", "desconocida", ""} {
		if m, ok := MatrizEdicion(id); ok || m != nil {
			t.Errorf("%q con matriz %+v", id, m)
		}
	}
}

// T011 · sequence conserva la matriz de 007 (D-007-3), que sí permite mover.
func TestMatrizSequenceDelegada(t *testing.T) {
	m, ok := MatrizEdicion("sequence")
	if !ok {
		t.Fatal("sequence sin matriz")
	}
	de007 := sequence.MatrizEdicion()
	if len(m) != len(de007) {
		t.Fatalf("filas %d, 007 tiene %d", len(m), len(de007))
	}
	for i, f := range de007 {
		if string(m[i].Operacion) != string(f.Operacion) || m[i].Admitida != f.Admitida || string(m[i].Modo) != string(f.Modo) || m[i].Motivo != f.Motivo {
			t.Errorf("fila %d: %+v frente a %+v", i, m[i], f)
		}
	}
	if f, _ := fila(m, OperacionEdicion(sequence.OpMover)); !f.Admitida {
		t.Error("sequence no permite mover")
	}
}

// T011 · Cada familia admitida o delegada del inventario tiene matriz.
func TestMatrizParaTodoElInventario(t *testing.T) {
	for _, f := range Inventario() {
		m, ok := MatrizEdicion(f.ID)
		if ok != (f.Estado != Excluida) || (ok && len(m) == 0) {
			t.Errorf("%s: %v %+v", f.ID, ok, m)
		}
	}
}
