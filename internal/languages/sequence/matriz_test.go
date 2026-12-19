package sequence

import "testing"

// D-007-3 y RF-116: matriz de edición de secuencias (R-006).
func TestMatrizEdicion(t *testing.T) {
	t.Parallel()
	m := MatrizEdicion()
	if len(m) != 8 {
		t.Fatalf("operaciones = %d", len(m))
	}
	vistos := map[OperacionEdicion]bool{}
	for _, c := range m {
		if vistos[c.Operacion] {
			t.Fatalf("operación repetida %s", c.Operacion)
		}
		vistos[c.Operacion] = true
		if c.Admitida == (c.Modo == ModoNoAdmitida) {
			t.Fatalf("modo incoherente %+v", c)
		}
		if !c.Admitida && c.Motivo == "" {
			t.Fatalf("no admitida sin motivo %+v", c)
		}
	}
	casos := map[OperacionEdicion]ModoEdicion{
		OpMover:                ModoComplemento,
		OpEstilos:              ModoComplemento,
		OpReordenar:            ModoEdicionMinima,
		OpCambiarEtiqueta:      ModoEdicionMinima,
		OpCambiarTipoMensaje:   ModoEdicionMinima,
		OpCrear:                ModoInsercion,
		OpBorrar:               ModoDiferencias,
		OpMoverEntreFragmentos: ModoNoAdmitida,
	}
	for op, modo := range casos {
		c, ok := Capacidad(op)
		if !ok || c.Modo != modo {
			t.Errorf("%s: %+v", op, c)
		}
	}
	if c, _ := Capacidad(OpMoverEntreFragmentos); c.Motivo != CodigoEdicionCambiaEstructura {
		t.Errorf("motivo %q", c.Motivo)
	}
	if _, ok := Capacidad("inventada"); ok {
		t.Error("operación desconocida admitida")
	}
}
