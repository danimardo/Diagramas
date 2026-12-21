package connections

import (
	"os"
	"strings"
	"testing"
	"time"

	"diagramas/internal/connectors"
	"diagramas/internal/scheduling"
)

// 013 T018 (LOG-004, R-008): una entrada por lectura, sin secretos ni
// datos, con 90 días de retención.

func lectura(conexion string, inicio time.Time, resultado string) scheduling.LecturaCatalogo {
	return scheduling.LecturaCatalogo{ID: "l-" + inicio.Format("20060102150405"), ConexionID: conexion, Proyectos: []string{"A", "B"},
		Origen: scheduling.OrigenProgramada, Inicio: inicio, Fin: inicio.Add(1500 * time.Millisecond), Resultado: resultado}
}

func TestRegistroDeActividad(t *testing.T) {
	e := nuevo(t)
	c := conexionPG(t, e)
	cr := NuevasCredenciales(nil)
	if _, err := cr.Usar(c, secretoSembrado, false); err != nil {
		t.Fatal(err)
	}
	fallo := lectura(c.ID, inicio.Add(-time.Hour), scheduling.ResultadoFallo)
	fallo.ClaseFallo = connectors.ClaseCredencialesRechazadas
	fallo.PartesNoLeidas = []string{"ventas"}
	for _, l := range []scheduling.LecturaCatalogo{
		lectura(c.ID, inicio.Add(-91*24*time.Hour), scheduling.ResultadoExito), // fuera de retención
		lectura(c.ID, inicio.Add(-89*24*time.Hour), scheduling.ResultadoExito),
		fallo,
		lectura("otra", inicio.Add(-2*time.Hour), scheduling.ResultadoExito),
	} {
		if err := e.b.RegistrarLectura(l); err != nil {
			t.Fatal(err)
		}
	}
	got, err := e.b.Actividad(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("entradas: %d (%+v)", len(got), got)
	}
	// Más reciente primero, con los campos de R-008.
	g := got[0]
	if g.ID != fallo.ID || g.Resultado != scheduling.ResultadoFallo || g.ClaseFallo != connectors.ClaseCredencialesRechazadas ||
		g.Origen != scheduling.OrigenProgramada || !g.Inicio.Equal(fallo.Inicio) || g.Fin.Sub(g.Inicio) != 1500*time.Millisecond ||
		strings.Join(g.Proyectos, ",") != "A,B" || strings.Join(g.PartesNoLeidas, ",") != "ventas" {
		t.Fatalf("entrada: %+v", g)
	}
	// Retención: la purga se aplica también al avanzar el reloj.
	e.reloj.Avanzar(2 * 24 * time.Hour)
	if err := e.b.PurgarActividad(); err != nil {
		t.Fatal(err)
	}
	if got, _ = e.b.Actividad(c.ID); len(got) != 1 {
		t.Fatalf("tras 2 días: %d", len(got))
	}
	// Entradas no válidas.
	for _, mala := range []scheduling.LecturaCatalogo{
		{ConexionID: "", Inicio: inicio, Fin: inicio},
		{ID: "x", ConexionID: c.ID, Inicio: inicio, Fin: inicio.Add(-time.Second), Resultado: scheduling.ResultadoExito},
		{ID: "x", ConexionID: c.ID, Inicio: inicio, Fin: inicio, Resultado: "otro"},
		{ID: "x", ConexionID: c.ID, Inicio: inicio, Fin: inicio, Resultado: scheduling.ResultadoExito, Proyectos: make([]string, 1000)},
	} {
		if err := e.b.RegistrarLectura(mala); codigo(err) != CodigoNoValida {
			t.Errorf("aceptó %+v: %v", mala, err)
		}
	}
	// Sin secretos en la base local.
	cr.Cerrar()
	if err := e.b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	contenido, _ := os.ReadFile(e.ruta)
	if strings.Contains(string(contenido), secretoSembrado) {
		t.Fatal("la base contiene el secreto")
	}
}
