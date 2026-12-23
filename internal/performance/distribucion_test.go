package performance

import (
	"testing"
	"time"
)

// 017 T016 · RNF-072a: superar el tope de distribución activa el modo, que no
// se apaga mientras siga superado aunque la navegación vaya fluida.
func TestTopeDeDistribucionActivaYRetieneElModo(t *testing.T) {
	m := Nuevo(LimitesPorDefecto())
	t0 := time.Date(2026, 12, 23, 9, 0, 0, 0, time.UTC)
	if modo, cambio := m.Distribucion(false, t0); modo.Activo || cambio {
		t.Fatalf("dentro del tope: %+v", modo)
	}
	modo, cambio := m.Distribucion(true, t0)
	if !modo.Activo || modo.Motivo != MotivoTamano || !cambio {
		t.Fatalf("por encima del tope: %+v", modo)
	}
	if _, cambio = m.Distribucion(true, t0); cambio {
		t.Fatal("seguir por encima no vuelve a avisar")
	}
	fluidas := func(desde int) []Muestra {
		var r []Muestra
		for i := range 15 {
			r = append(r, Muestra{Instante: t0.Add(time.Duration(desde+i) * time.Second), FPS: 60})
		}
		return r
	}
	if modo, _, err := m.Muestras(fluidas(1)); err != nil || !modo.Activo {
		t.Fatalf("la fluidez no apaga el modo sobre el tope: %+v %v", modo, err)
	}
	// Recuperación: al volver bajo el tope, la fluidez lo apaga.
	m.Distribucion(false, t0.Add(20*time.Second))
	if modo, _, err := m.Muestras(fluidas(30)); err != nil || modo.Activo {
		t.Fatalf("bajo el tope y fluido: %+v %v", modo, err)
	}
}
