package services

import (
	"testing"
	"time"

	"diagramas/internal/scheduling"
)

// CA-CONEX-07: suspendida no es elegible ni para el turno ni para el
// reintento; reanudar (suspender hasta ya) la recupera sin volver a autorizar.
func TestConexionesSuspenderYReanudar(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	cats := p.s.Categorias()
	g, err := p.s.Guardar(decodificarDTO[ConexionDTO](t, `{"nombre":"P","ambito":"global","motor":"postgres",
		"parametros":{"servidor":"db.local","usuario":"u"},"categoriaId":"`+cats[3].ID+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	id := g.Conexion.ID
	if _, err = p.s.Autorizar("A", id, []string{"diario"}, ""); err != nil {
		t.Fatal(err)
	}
	if err = p.s.Credenciales(id, sembradoServicio, false); err != nil {
		t.Fatal(err)
	}
	elegible := ElegibleConexiones(p.d)
	turno := scheduling.Solicitud{ConexionID: id, ProyectoID: "A", Origen: scheduling.OrigenProgramada}
	a, err := p.s.Suspender("A", id, p.reloj.Ahora().Add(time.Hour).Format(time.RFC3339))
	if err != nil || a.Vigente || a.Motivo != "suspendida" {
		t.Fatalf("suspender: %+v %v", a, err)
	}
	for _, o := range []scheduling.Origen{scheduling.OrigenProgramada, scheduling.OrigenReintento} {
		turno.Origen = o
		if elegible(turno) == nil {
			t.Fatalf("elegible suspendida: %v", o)
		}
	}
	a, err = p.s.Suspender("A", id, p.reloj.Ahora().Format(time.RFC3339))
	if err != nil || !a.Vigente {
		t.Fatalf("reanudar: %+v %v", a, err)
	}
	if err = elegible(turno); err != nil {
		t.Fatalf("tras reanudar: %v", err)
	}
}
