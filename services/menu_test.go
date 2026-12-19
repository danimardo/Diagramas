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
	d.AplicarMenu = func(e menu.Etiquetas) { recibidas = append(recibidas, e) }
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
	d.AplicarMenu = func(menu.Etiquetas) { llamadas++ }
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

	for _, a := range []menu.Accion{menu.AccionNuevo, menu.AccionAbrir, menu.AccionGuardar, menu.AccionPreferencias, menu.AccionAcercaDe} {
		PulsarMenu(d, a)
	}
	if cerradas != 0 {
		t.Fatal("solo «salir» cierra la ventana")
	}
	if !slices.Equal(em.nombres, slices.Repeat([]string{EventoMenuAccion}, 5)) {
		t.Fatalf("eventos %v", em.nombres)
	}
	if got := em.cargas[3].(MenuAccionEventoDTO).Accion; got != "preferencias" {
		t.Fatalf("carga %v", em.cargas[3])
	}

	// «Salir» pasa por el cierre de la ventana (RF-007), no sale por su cuenta.
	PulsarMenu(d, menu.AccionSalir)
	if cerradas != 1 || len(em.nombres) != 5 {
		t.Fatalf("cerradas %d, eventos %v", cerradas, em.nombres)
	}
}
