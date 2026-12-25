package history

import (
	"testing"

	"diagramas/internal/validation"
)

// 002 T086 (RF-088, CA-088): consumo por proyecto y tipo, liberar con vista
// previa y límites editables, sin tocar borradores ni puntos manuales.

func sembrar(t *testing.T, h *Historial) {
	t.Helper()
	if err := h.AnotarDocumento(t.Context(), "d1", "p1"); err != nil {
		t.Fatal(err)
	}
	if err := h.NombrarProyecto(t.Context(), "p1", "Ventas"); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		doc, texto string
		clase      Clase
	}{
		{"d1", "auto uno", Automatico}, {"d1", "auto dos", Automatico}, {"d1", "manual", Manual},
		{"d1", "borrador", Borrador}, {"d1", "emergencia", Emergencia}, {"suelto", "auto suelto", Automatico},
		{"d1", "compartido", Automatico}, {"d1", "compartido", Manual},
	} {
		if _, err := h.CrearPunto(t.Context(), x.doc, []byte(x.texto), x.clase, ""); err != nil {
			t.Fatal(err)
		}
	}
}

func contarPuntos(t *testing.T, h *Historial, doc string) map[Clase]int {
	t.Helper()
	ps, err := h.Puntos(t.Context(), doc)
	if err != nil {
		t.Fatal(err)
	}
	m := map[Clase]int{}
	for _, p := range ps {
		m[p.Clase]++
	}
	return m
}

func TestDesglosePorProyectoYTipo(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	sembrar(t, h)
	usos, err := h.Desglose(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	total, err := h.Consumo(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var suma int64
	por := map[string]int64{}
	for _, u := range usos {
		suma += u.Bytes
		por[u.ProyectoID+"/"+u.Nombre+"/"+u.Tipo] += u.Bytes
	}
	if suma != total.Bytes {
		t.Errorf("el desglose suma %d y el total es %d", suma, total.Bytes)
	}
	for _, k := range []string{"p1/Ventas/automatico", "p1/Ventas/manual", "p1/Ventas/borrador", "p1/Ventas/emergencia", "//automatico"} {
		if por[k] == 0 {
			t.Errorf("falta %s en %v", k, por)
		}
	}
}

func TestLiberarConVistaPreviaSoloAutomaticos(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	sembrar(t, h)
	antes := contarPuntos(t, h, "d1")
	previa, err := h.VistaLiberar(t.Context(), []string{"p1"})
	if err != nil {
		t.Fatal(err)
	}
	// El contenido que comparte un punto manual no se libera.
	if previa.Puntos != 3 || previa.Bytes <= 0 {
		t.Fatalf("vista previa %+v", previa)
	}
	if got := contarPuntos(t, h, "d1"); got[Automatico] != antes[Automatico] {
		t.Fatal("la vista previa no borra")
	}
	hecho, err := h.Liberar(t.Context(), []string{"p1"})
	if err != nil || hecho != previa {
		t.Fatalf("liberado %+v, previsto %+v %v", hecho, previa, err)
	}
	got := contarPuntos(t, h, "d1")
	if got[Automatico] != 0 || got[Manual] != 2 || got[Borrador] != 1 || got[Emergencia] != 1 {
		t.Errorf("quedan %v", got)
	}
	if contarPuntos(t, h, "suelto")[Automatico] != 1 {
		t.Error("lo no elegido no se toca")
	}
	if _, err = h.Liberar(t.Context(), []string{""}); err != nil {
		t.Fatal(err)
	}
	if contarPuntos(t, h, "suelto")[Automatico] != 0 {
		t.Error("los documentos sin proyecto se eligen con el identificador vacío")
	}
}

func TestLimitesEditablesConVistaPreviaYPersistentes(t *testing.T) {
	h, reloj, b := nuevo(t, LimitesIniciales())
	sembrar(t, h)
	nuevos := h.Limites()
	nuevos.VersionesPorDocumento = 10
	nuevos.Dias = 1
	reloj.Avanzar(48 * 3600 * 1e9)
	previa, err := h.VistaLimites(t.Context(), nuevos)
	if err != nil || previa.Puntos != 4 {
		t.Fatalf("vista previa %+v %v", previa, err)
	}
	if contarPuntos(t, h, "d1")[Automatico] != 3 || h.Limites().Dias != 90 {
		t.Fatal("la vista previa no cambia nada")
	}
	if err = h.FijarLimites(t.Context(), nuevos); err != nil {
		t.Fatal(err)
	}
	otro := Nuevo(b.DB(), reloj, LimitesIniciales())
	if err = otro.CargarLimites(t.Context()); err != nil || otro.Limites() != nuevos {
		t.Fatalf("persistidos %+v %v", otro.Limites(), err)
	}
	for _, malo := range []func(*Limites){
		func(l *Limites) { l.Dias = 0 },
		func(l *Limites) { l.VersionesPorDocumento = 1001 },
		func(l *Limites) { l.BytesTotales = 1 },
	} {
		l := LimitesIniciales()
		malo(&l)
		if err = h.FijarLimites(t.Context(), l); !validation.Es(err, CodigoLimiteNoValido) {
			t.Errorf("%+v: %v", l, err)
		}
	}
}
