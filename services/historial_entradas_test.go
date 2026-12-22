package services

import (
	"testing"

	"diagramas/internal/history"
	"diagramas/internal/validation"
)

// 010 T006 · Entradas mezcla código y renombrado con su origen; un paso se
// previsualiza sin tocar la fuente y se restaura sin perder lo abandonado.
func TestEntradasPrevisualizarYRestaurar(t *testing.T) {
	e, s, docs := proyectoConjunto(t)
	renombrarConjunto(t, s)
	ref := RefDocumentoDTO{DocumentoID: docs[0]}
	es, err := e.c.Historial.Entradas(ref)
	if err != nil || len(es) != 3 {
		t.Fatalf("entradas: %+v %v", es, err)
	}
	if !es[0].Actual || es[0].Origen != "refactor" || es[0].Descripcion != "renombrar" || es[0].Instante == "" || es[1].Origen != "codigo" || es[1].Actual {
		t.Fatalf("orden y posición: %+v", es)
	}
	antes := textosDe(e, docs)
	p, err := e.c.Historial.Previsualizar(PuntoRefDTO{PuntoID: es[1].PuntoID})
	if err != nil || p.Texto != "Table clientes { id int }\n" || p.Punto.DocumentoID != docs[0] {
		t.Fatalf("previsualizar: %+v %v", p, err)
	}
	if got := textosDe(e, docs); got != antes {
		t.Fatalf("previsualizar no cambia la fuente: %q", got)
	}
	if _, err = e.c.Historial.Restaurar(PuntoRefDTO{PuntoID: es[1].PuntoID}); err != nil {
		t.Fatal(err)
	}
	if texto, _ := e.n.docs.Texto(docs[0]); texto != p.Texto {
		t.Fatalf("restaurado: %q", texto)
	}
	if es, err = e.c.Historial.Entradas(ref); err != nil || len(es) != 4 || es[0].Descripcion != "restaurar" || !es[0].Actual {
		t.Fatalf("restaurar es un paso más: %+v %v", es, err)
	}
	for _, malo := range []string{"paso:", "paso:x:" + docs[0], "paso:999:" + docs[0]} {
		if _, err = e.c.Historial.Restaurar(PuntoRefDTO{PuntoID: malo}); !validation.Es(err, history.CodigoSinHistorial) {
			t.Fatalf("%q ya no está disponible: %v", malo, err)
		}
	}
}
