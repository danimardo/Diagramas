package export_test

import (
	"slices"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
)

func TestSecuenciaCapasRotulosYPuntas(t *testing.T) {
	r := func(x, y, an, al float64) diagrams.Rect { return diagrams.Rect{X: x, Y: y, Ancho: an, Alto: al} }
	e := diagrams.Escena{Limites: r(0, 0, 300, 200), Elementos: []diagrams.Elemento{
		{ID: "participante:a", Tipo: "participante", Geometria: r(10, 10, 80, 30), Etiqueta: "A"},
		{ID: "etiqueta-mensaje:1", Tipo: "etiqueta-mensaje", Geometria: r(100, 80, 40, 16), Etiqueta: "hola"},
		{ID: "fragmento:1", Tipo: "fragmento-alt", Geometria: r(5, 60, 280, 100), Etiqueta: "x > 0"},
		{ID: "linea-de-vida:a", Tipo: "linea-de-vida", Geometria: r(50, 40, 0, 150)},
		{ID: "caja:1", Tipo: "caja", Geometria: r(2, 2, 290, 190), Etiqueta: "Grupo"},
	}, Relaciones: []diagrams.Relacion{{ID: "mensaje:1", Tipo: "mensaje-respuesta", Estilo: "discontinuo-llena",
		Puntos: []diagrams.Punto{{X: 50, Y: 100}, {X: 250, Y: 100}}}}}

	d := export.DibujoDeEscena(e)
	var textos []string
	mensaje, participante := -1, -1
	for i, f := range d.Figuras {
		if f.Texto != nil {
			textos = append(textos, f.Texto.Cadena)
			continue
		}
		p := f.Trazado[0].Puntos[0]
		switch {
		case p.X == 50 && p.Y == 100:
			mensaje = i
			if len(f.Discontinuo) == 0 {
				t.Error("una respuesta discontinua se dibuja continua")
			}
		case p.X == 10 && p.Y == 10:
			participante = i
		case (p.X == 2 || p.X == 5) && f.Relleno != nil && f.Trazado[2].Puntos[0].Y-p.Y > 20: // la pestaña (RF-112b) sí va rellena
			t.Errorf("el contenedor en x=%g tiene relleno y tapa lo que contiene", p.X)
		}
	}
	if want := []string{"Grupo", "alt", "[x > 0]", "A", "hola"}; !slices.Equal(textos, want) {
		t.Errorf("textos %q, quiere %q", textos, want)
	}
	if mensaje < 0 || participante < mensaje {
		t.Fatalf("orden: mensaje %d, participante %d", mensaje, participante)
	}
	if p := d.Figuras[mensaje+1]; p.Relleno == nil || p.Trazado[1].Puntos[0].X != 250 {
		t.Errorf("falta la punta en el destino: %+v", p)
	}
}
