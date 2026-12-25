package services

import (
	"slices"
	"testing"

	"diagramas/internal/menu"
	"diagramas/internal/validation"
)

type emisorCarga struct {
	nombres []string
	cargas  []any
}

func (e *emisorCarga) Emitir(nombre string, datos any) {
	e.nombres = append(e.nombres, nombre)
	e.cargas = append(e.cargas, datos)
}

func etiquetasCompletas() map[string]string {
	m := map[string]string{}
	for _, k := range menu.Claves() {
		m[k] = "t:" + k
	}
	return m
}

func TestFijarMenuAplicaLasEtiquetasValidadas(t *testing.T) {
	d, _ := entorno(t)
	var recibidas []menu.Etiquetas
	d.AplicarMenu = func(e menu.Etiquetas, _ menu.Habilitadas) { recibidas = append(recibidas, e) }
	s := NuevoAplicacion(d)

	if err := s.FijarMenu(etiquetasCompletas()); err != nil {
		t.Fatal(err)
	}
	// Recuperación: un cambio de idioma vuelve a pasar por el mismo camino.
	otras := etiquetasCompletas()
	otras["menu.archivo"] = "File"
	if err := s.FijarMenu(otras); err != nil {
		t.Fatal(err)
	}
	if len(recibidas) != 2 || recibidas[0]["menu.archivo"] != "t:menu.archivo" || recibidas[1]["menu.archivo"] != "File" {
		t.Fatalf("recibidas %v", recibidas)
	}
}

func TestFijarMenuRechazaSinAplicar(t *testing.T) {
	d, _ := entorno(t)
	llamadas := 0
	d.AplicarMenu = func(menu.Etiquetas, menu.Habilitadas) { llamadas++ }
	s := NuevoAplicacion(d)
	mal := etiquetasCompletas()
	delete(mal, "menu.ayuda")
	if err := s.FijarMenu(mal); !validation.Es(err, menu.CodigoEtiquetasInvalidas) {
		t.Fatalf("error %v", err)
	}
	if llamadas != 0 {
		t.Fatal("un juego inválido no debe reconstruir el menú")
	}
}

func TestFijarMenuSinMenuNativoNoFalla(t *testing.T) {
	d, _ := entorno(t) // la server build no tiene menú nativo: AplicarMenu nil
	if err := NuevoAplicacion(d).FijarMenu(etiquetasCompletas()); err != nil {
		t.Fatal(err)
	}
}

func TestPulsarMenuEmiteLaAccionExceptoSalir(t *testing.T) {
	d, _ := entorno(t)
	em := &emisorCarga{}
	d.Emisor = em
	cerradas := 0
	d.CerrarVentana = func() { cerradas++ }

	for _, a := range []menu.Accion{menu.AccionNuevo, menu.AccionNuevoProyecto, menu.AccionAnadirAProyecto, menu.AccionAbrir, menu.AccionGuardar, menu.AccionPreferencias, menu.AccionAcercaDe, menu.AccionRenombrar, menu.AccionHistorial, menu.AccionComparar, menu.AccionDiagnostico, menu.AccionGuardarComo, menu.AccionGuardarProyecto, menu.AccionGuardarVentana, menu.AccionGuardarTodo} {
		PulsarMenu(d, a)
	}
	if cerradas != 0 {
		t.Fatal("solo «salir» cierra la ventana")
	}
	if !slices.Equal(em.nombres, slices.Repeat([]string{EventoMenuAccion}, 15)) {
		t.Fatalf("eventos %v", em.nombres)
	}
	if got := em.cargas[5].(MenuAccionEventoDTO).Accion; got != "preferencias" {
		t.Fatalf("carga %v", em.cargas[5])
	}

	// «Salir» pasa por el cierre de la ventana (RF-007), no sale por su cuenta.
	PulsarMenu(d, menu.AccionSalir)
	if cerradas != 1 || len(em.nombres) != 15 {
		t.Fatalf("cerradas %d, eventos %v", cerradas, em.nombres)
	}
}

// 001 T054: el estado habilitado se conserva y reconstruye la barra con las
// últimas etiquetas, en cualquier orden de llegada.
func TestFijarMenuHabilitadoReconstruyeConLasUltimasEtiquetas(t *testing.T) {
	d, _ := entorno(t)
	type llamada struct {
		etiquetas menu.Etiquetas
		hab       menu.Habilitadas
	}
	var llamadas []llamada
	d.AplicarMenu = func(e menu.Etiquetas, h menu.Habilitadas) { llamadas = append(llamadas, llamada{e, h}) }
	s := NuevoAplicacion(d)

	// Sin etiquetas aún no hay barra que reconstruir, pero el estado se conserva.
	if err := s.FijarMenuHabilitado([]string{"renombrar"}); err != nil {
		t.Fatal(err)
	}
	if len(llamadas) != 0 {
		t.Fatalf("sin etiquetas no se reconstruye: %d", len(llamadas))
	}
	if err := s.FijarMenu(etiquetasCompletas()); err != nil {
		t.Fatal(err)
	}
	if len(llamadas) != 1 || !llamadas[0].hab[menu.AccionRenombrar] {
		t.Fatalf("la barra debe nacer con el estado ya fijado: %+v", llamadas)
	}
	if err := s.FijarMenuHabilitado([]string{"historial", "comparar"}); err != nil {
		t.Fatal(err)
	}
	ult := llamadas[len(llamadas)-1]
	if len(llamadas) != 2 || ult.hab[menu.AccionRenombrar] || !ult.hab[menu.AccionHistorial] || !ult.hab[menu.AccionComparar] || ult.etiquetas["menu.archivo"] != "t:menu.archivo" {
		t.Fatalf("llamadas %+v", llamadas)
	}
	// El mismo estado no reconstruye otra vez la barra.
	if err := s.FijarMenuHabilitado([]string{"comparar", "historial"}); err != nil || len(llamadas) != 2 {
		t.Fatalf("estado repetido: %v, %d llamadas", err, len(llamadas))
	}
}

func TestFijarMenuHabilitadoRechazaSinCambiarElEstado(t *testing.T) {
	d, _ := entorno(t)
	llamadas := 0
	d.AplicarMenu = func(menu.Etiquetas, menu.Habilitadas) { llamadas++ }
	s := NuevoAplicacion(d)
	if err := s.FijarMenu(etiquetasCompletas()); err != nil {
		t.Fatal(err)
	}
	for _, mal := range [][]string{{"guardar"}, {"inventada"}, {"historial", "historial"}} {
		if err := s.FijarMenuHabilitado(mal); !validation.Es(err, menu.CodigoAccionInvalida) {
			t.Fatalf("%v: %v", mal, err)
		}
	}
	if llamadas != 1 {
		t.Fatalf("un estado inválido no debe reconstruir la barra: %d", llamadas)
	}
}

func TestFijarMenuHabilitadoSinMenuNativoNoFalla(t *testing.T) {
	d, _ := entorno(t)
	if err := NuevoAplicacion(d).FijarMenuHabilitado([]string{"renombrar"}); err != nil {
		t.Fatal(err)
	}
}
