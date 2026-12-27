package export_test

import (
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
	"diagramas/internal/styles"
)

// 011 RF-042e: lo que decide Go (forma, color, icono, tarjeta, puntas y
// colores de la fuente) sale igual que en pantalla.
func TestExportaElAspectoDeMermaid(t *testing.T) {
	r := func(x, y, w, h float64) diagrams.Rect { return diagrams.Rect{X: x, Y: y, Ancho: w, Alto: h} }
	e := diagrams.Escena{
		Limites: r(0, 0, 900, 400),
		Elementos: []diagrams.Elemento{
			{ID: "s:V", Tipo: "s", Etiqueta: "Zona", Forma: diagrams.FormaZona, Color: "cat-0", Geometria: r(0, 0, 400, 300)},
			{ID: "n:A", Tipo: "n", Etiqueta: "Inicio", Forma: diagrams.FormaEstadio, Color: "cat-1", Icono: "play", Geometria: r(20, 40, 120, 40)},
			{ID: "n:B", Tipo: "n", Etiqueta: "Propio", Forma: diagrams.FormaRombo, Color: "cat-2", Geometria: r(20, 120, 120, 80),
				Declarado: &diagrams.Colores{Relleno: "#800000", Texto: "#FFFFFF"}},
			{ID: "n:C", Tipo: "n", Etiqueta: "Documento", Estereotipo: "«interface»", Forma: diagrams.FormaTarjeta, Color: "cat-5", Geometria: r(500, 20, 220, 68)},
			{ID: "m:C#1", Tipo: "m", Padre: "n:C", Etiqueta: "abrir()", Forma: diagrams.FormaFila, Geometria: r(500, 64, 220, 24),
				Campo: &diagrams.Campo{Familia: "metodo", Tipo: "bool", Visibilidad: "+"}},
		},
		Relaciones: []diagrams.Relacion{{ID: "relacion:1", Tipo: "relacion", Origen: "n:A", Destino: "n:B", Etiqueta: "Sí",
			Trazo: "punteado", PuntaDestino: "flecha", Color: "#FF0000"}},
	}
	tema, err := export.TemaPorNombre("claro")
	if err != nil {
		t.Fatal(err)
	}
	d := export.DibujoDeEscenaEstilos(e, tema, nil)
	tx := textos(d)
	for _, s := range []string{"Zona", "Inicio", "Propio", "Documento", "«interface»", "abrir()", "bool", "+", "Sí"} {
		if tx[s] == nil {
			t.Fatalf("falta %q", s)
		}
	}
	if *tx["Propio"].Relleno != color(t, "#FFFFFF") || !hayRelleno(d, color(t, "#800000")) {
		t.Error("colores de la fuente")
	}
	verde := tema.Categorias[1]
	if !hayTrazo(d, verde) {
		t.Error("borde del inicio")
	}
	if !hayRelleno(d, color(t, "#FF0000")) {
		t.Error("punta con el color escrito")
	}

	// 005 RF-154a: el color de la persona manda y la tinta se lee sobre él.
	v := export.Visual{Elementos: map[string]export.ElementoVisual{
		"n:C": {Manual: map[string]string{"relleno": "#E000E0"}},
		"n:B": {Manual: map[string]string{"relleno": "#E000E0"}},
	}, Estilos: styles.Contexto{}}
	e2, est := export.AplicarVisual(e, &v)
	oscuro, _ := export.TemaPorNombre("oscuro")
	for _, tm := range []export.Tema{tema, oscuro} {
		d = export.DibujoDeEscenaEstilos(e2, tm, est)
		tx = textos(d)
		for _, s := range []string{"Propio", "Documento", "«interface»", "abrir()", "bool", "+"} {
			if *tx[s].Relleno != color(t, "#000000") {
				t.Errorf("%s: %q no se lee: %+v", tm.Nombre, s, *tx[s].Relleno)
			}
		}
	}
}

// 007 RF-112a: el participante sale con su color y el icono de su clase.
func TestExportaColoresDeSecuencia(t *testing.T) {
	r := func(x, y, w, h float64) diagrams.Rect { return diagrams.Rect{X: x, Y: y, Ancho: w, Alto: h} }
	e := diagrams.Escena{Limites: r(0, 0, 300, 200), Elementos: []diagrams.Elemento{
		{ID: "participante:A", Tipo: "participante-actor", Etiqueta: "A", Color: "cat-4", Icono: "user-round", Geometria: r(10, 10, 130, 36)},
		{ID: "linea-de-vida:A", Tipo: "linea-de-vida", Padre: "participante:A", Color: "cat-4", Geometria: r(75, 46, 0, 120)},
		{ID: "nota:1", Tipo: "nota-encima", Etiqueta: "ojo", Color: "cat-2", Geometria: r(150, 60, 100, 30)},
	}}
	tema, _ := export.TemaPorNombre("claro")
	d := export.DibujoDeEscenaEstilos(e, tema, nil)
	if !hayTrazo(d, tema.Categorias[4]) || !hayTrazo(d, tema.Categorias[2]) {
		t.Error("sin colores de participante o nota")
	}
}
