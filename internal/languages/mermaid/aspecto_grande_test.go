package mermaid

import (
	"strconv"
	"testing"
	"time"

	"diagramas/internal/diagrams"
)

// 017: el aspecto de un modelo grande es lineal; 2.000 clases con 5 miembros
// cada una se completan sin que se note.
func TestAspectoModeloGrande(t *testing.T) {
	js := escenaJS{Limites: []float64{0, 0, 1000, 1000}}
	const clases, miembros = 2000, 5
	for i := range clases {
		n := "C" + strconv.Itoa(i)
		js.Elementos = append(js.Elementos, elementoJS{ID: n, AST: "n:" + n, Clase: "node", Caja: []float64{0, float64(i), 200, 200},
			Partes: []parteJS{{Clase: "title", Texto: n}}})
		for k := range miembros {
			id := n + "#" + strconv.Itoa(k)
			js.Elementos = append(js.Elementos, elementoJS{ID: id, AST: "m:" + id, Padre: n, Clase: "member", Caja: []float64{0, 0, 1, 1},
				Partes: []parteJS{{Clase: "member", Texto: "+int x"}}})
		}
	}
	e := diagrams.Escena{}
	for _, el := range js.Elementos {
		tipo := tipoAST(el.AST, "elemento")
		x := diagrams.Elemento{ID: diagrams.NuevoID(tipo, el.ID), Tipo: tipo, Geometria: diagrams.Rect{Ancho: 200, Alto: 200}}
		if el.Padre != "" {
			x.Padre = diagrams.NuevoID("n", el.Padre)
		}
		e.Elementos = append(e.Elementos, x)
	}
	antes := time.Now()
	aspecto("class", &e, js)
	if d := time.Since(antes); d > 2*time.Second {
		t.Errorf("tarda %v", d)
	} else {
		t.Logf("%d elementos en %v", len(e.Elementos), d)
	}
}
