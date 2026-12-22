package history

import (
	"strconv"
	"testing"
)

// 010 T006 · Mover 20 tablas comparte grupo y se deshace en un paso; código y
// lienzo salen en la misma lista cronológica con su origen y descripción.
func TestEntradasHistorialCompartido(t *testing.T) {
	h, reloj, _ := nuevo(t, LimitesIniciales())
	ctx := t.Context()
	debe := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	debe(h.IniciarDeshacer(ctx, "d", AmbitoDocumento, []byte("t0")))
	debe(h.IniciarDeshacer(ctx, "d", AmbitoComplemento, []byte("c0")))
	reloj.Avanzar(1)
	debe(h.RegistrarEstado(ctx, EntradaDeshacer{DocumentoID: "d", Grupo: "g1", Origen: "codigo", Ambito: AmbitoDocumento, Datos: []byte("t1")}))
	for i := range 20 {
		debe(h.RegistrarEstado(ctx, EntradaDeshacer{DocumentoID: "d", Grupo: "mover", Origen: "lienzo", Descripcion: "mover-elemento",
			Ambito: AmbitoComplemento, Datos: []byte("c" + strconv.Itoa(i+1))}))
	}
	es, err := h.Entradas(ctx, "d")
	debe(err)
	if len(es) != 4 {
		t.Fatalf("20 movimientos son una entrada: %+v", es)
	}
	// De la más reciente a la más antigua.
	if es[0].Origen != "lienzo" || es[0].Descripcion != "mover-elemento" || !es[0].Actual || es[0].Ambito != AmbitoComplemento || !es[0].Disponible {
		t.Fatalf("lienzo: %+v", es[0])
	}
	if es[1].Origen != "codigo" || es[1].Grupo != "g1" || !es[1].Actual || es[1].Creado.IsZero() {
		t.Fatalf("código: %+v", es[1])
	}
	e, err := h.Deshacer(ctx, "d", AmbitoComplemento)
	debe(err)
	if string(e.Datos) != "c0" {
		t.Fatalf("un paso deshace los 20: %q", e.Datos)
	}
	es, err = h.Entradas(ctx, "d")
	debe(err)
	if es[0].Actual || !es[0].Deshecha || es[1].Deshecha {
		t.Fatalf("la posición actual se marca: %+v", es)
	}
	if es, err = h.Entradas(ctx, "otro"); err != nil || len(es) != 0 {
		t.Fatalf("documento sin historial: %v %v", es, err)
	}
}

// 010 T006 · RF-012: deshacer 5 de 10 y editar vacía el rehacer y conserva
// el estado 10 como punto «previo-a-operacion».
func TestRamaAbandonadaRecuperable(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	ctx := t.Context()
	if err := h.IniciarDeshacer(ctx, "d", AmbitoDocumento, []byte("v0")); err != nil {
		t.Fatal(err)
	}
	registrar := func(g, v string) {
		t.Helper()
		if err := h.RegistrarEstado(ctx, EntradaDeshacer{DocumentoID: "d", Grupo: g, Origen: "codigo", Ambito: AmbitoDocumento, Datos: []byte(v)}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 10 {
		registrar("g"+strconv.Itoa(i+1), "v"+strconv.Itoa(i+1))
	}
	if ps, _ := h.Puntos(ctx, "d"); len(ps) != 0 {
		t.Fatalf("sin rama abandonada no hay puntos: %v", ps)
	}
	for range 5 {
		if _, err := h.Deshacer(ctx, "d", AmbitoDocumento); err != nil {
			t.Fatal(err)
		}
	}
	registrar("nuevo", "v5bis")
	if _, err := h.Rehacer(ctx, "d", AmbitoDocumento); err == nil {
		t.Fatal("el rehacer queda vacío")
	}
	ps, err := h.Puntos(ctx, "d")
	if err != nil || len(ps) != 1 || ps[0].Etiqueta != EtiquetaPrevia {
		t.Fatalf("punto previo: %+v %v", ps, err)
	}
	if datos, errLeer := h.LeerContenido(ctx, ps[0].ContenidoSHA); errLeer != nil || string(datos) != "v10" {
		t.Fatalf("el estado 10 es recuperable: %q %v", datos, errLeer)
	}
	// Leer un paso concreto para previsualizarlo.
	es, err := h.Entradas(ctx, "d")
	if err != nil || len(es) != 7 {
		t.Fatalf("entradas: %d %v", len(es), err)
	}
	e, err := h.LeerPaso(ctx, "d", es[1].Secuencia)
	if err != nil || string(e.Datos) != "v5" {
		t.Fatalf("paso: %q %v", e.Datos, err)
	}
	if _, err = h.LeerPaso(ctx, "d", 9999); err == nil {
		t.Fatal("un paso retirado por retención ya no está disponible")
	}
}
