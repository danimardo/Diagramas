package export_test

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
	"diagramas/internal/exporting/svg"
)

func escenaBPMN() diagrams.Escena {
	r := func(x, y, w, h float64) diagrams.Rect { return diagrams.Rect{X: x, Y: y, Ancho: w, Alto: h} }
	return diagrams.Escena{
		Limites: r(0, 0, 700, 300),
		Elementos: []diagrams.Elemento{
			{ID: "participante:P", Tipo: "participante", Etiqueta: "Comercio", Geometria: r(0, 0, 700, 260)},
			{ID: "carril:C", Tipo: "carril", Etiqueta: "Ventas", Padre: "participante:P", Color: "cat-0", Geometria: r(30, 0, 670, 260)},
			{ID: "nodo:I", Tipo: "evento-inicio", Padre: "carril:C", Color: "cat-1", Marcador: "mensaje", Etiqueta: "Alta del pedido", Geometria: r(60, 60, 36, 36), Rotulo: &diagrams.Rect{X: 40, Y: 100, Ancho: 80, Alto: 28}},
			{ID: "nodo:T", Tipo: "tarea-usuario", Padre: "carril:C", Color: "cat-0", Icono: "user-round", Etiqueta: "Revisar el pedido del cliente con calma", Geometria: r(160, 40, 100, 80)},
			{ID: "nodo:G", Tipo: "compuerta-exclusiva", Padre: "carril:C", Color: "cat-2", Geometria: r(330, 55, 50, 50)},
			{ID: "nodo:F", Tipo: "evento-fin", Padre: "carril:C", Color: "cat-3", Lanza: true, Geometria: r(500, 62, 36, 36)},
		},
		Relaciones: []diagrams.Relacion{
			{ID: "flujo:1", Tipo: "flujo-secuencia", Origen: "nodo:T", Destino: "nodo:G", PuntaDestino: "flecha", Estilo: "flujo-secuencia"},
			{ID: "flujo:2", Tipo: "flujo-secuencia", Origen: "nodo:G", Destino: "nodo:F", PuntaOrigen: "defecto", PuntaDestino: "flecha", Etiqueta: "no",
				Estilo: "flujo-secuencia", Puntos: []diagrams.Punto{{X: 355, Y: 105}, {X: 355, Y: 200}, {X: 518, Y: 200}, {X: 518, Y: 98}},
				Rotulo: &diagrams.Rect{X: 420, Y: 205, Ancho: 20, Alto: 14}},
		},
	}
}

func segmentosCon(d *svg.Dibujo, puntos ...svg.Punto) bool {
	return slices.ContainsFunc(d.Figuras, func(f svg.Figura) bool {
		n := 0
		for _, s := range f.Trazado {
			if n < len(puntos) && s.Puntos[0] == puntos[n] {
				n++
			}
		}
		return n == len(puntos)
	})
}

// 008 RF-113c a e: bandas, símbolos, rótulos partidos y recorridos.
func TestExportaBPMN(t *testing.T) {
	tema, _ := export.TemaPorNombre("claro")
	d := export.DibujoDeEscenaEstilos(escenaBPMN(), tema, nil)
	tx := textos(d)
	// Banda lateral con el nombre girado: participante y carril no se solapan.
	for _, s := range []string{"Comercio", "Ventas"} {
		if tx[s] == nil || tx[s].Matriz == svg.Identidad {
			t.Fatalf("%q sin banda girada: %+v", s, tx[s])
		}
	}
	// El nombre largo de la tarea se parte en líneas y no se abrevia.
	var lineas []string
	for _, f := range d.Figuras {
		if f.Texto != nil {
			if strings.Contains(f.Texto.Cadena, "…") {
				t.Errorf("abreviado: %q", f.Texto.Cadena)
			}
			lineas = append(lineas, f.Texto.Cadena)
		}
	}
	junto := strings.Join(lineas, " ")
	for _, s := range []string{"Revisar el pedido del cliente con calma", "Alta del pedido"} {
		if !strings.Contains(junto, s) || tx[s] != nil {
			t.Errorf("%q no está partido en líneas: %v", s, lineas)
		}
	}
	// El rótulo del evento va debajo del círculo.
	for s, x := range tx {
		if strings.HasPrefix(s, "Alta") && x.Y < 100 {
			t.Errorf("rótulo dentro del símbolo: %+v", x)
		}
	}
	// El recorrido con puntos del archivo se respeta.
	if !segmentosCon(d, svg.Punto{X: 355, Y: 105}, svg.Punto{X: 518, Y: 98}) {
		t.Error("sin los puntos del archivo")
	}
}

// 005 RF-154b: ida y vuelta entre los mismos nodos, separadas y estables.
func TestExportaRelacionesParalelas(t *testing.T) {
	r := func(x, y, w, h float64) diagrams.Rect { return diagrams.Rect{X: x, Y: y, Ancho: w, Alto: h} }
	for _, caso := range []struct {
		nombre string
		b      diagrams.Rect
	}{{"en horizontal", r(400, 0, 120, 60)}, {"en vertical", r(0, 300, 120, 60)}, {"en diagonal", r(400, 300, 120, 60)}} {
		e := diagrams.Escena{
			Limites: r(0, 0, 600, 400),
			Elementos: []diagrams.Elemento{
				{ID: "n:A", Tipo: "n", Forma: diagrams.FormaRedondeada, Geometria: r(0, 0, 120, 60)},
				{ID: "n:B", Tipo: "n", Forma: diagrams.FormaRedondeada, Geometria: caso.b},
			},
			Relaciones: []diagrams.Relacion{
				{ID: "r:1", Tipo: "r", Origen: "n:A", Destino: "n:B", Etiqueta: "enviar"},
				{ID: "r:2", Tipo: "r", Origen: "n:B", Destino: "n:A", Etiqueta: "rechazar"},
			},
		}
		tema, _ := export.TemaPorNombre("claro")
		tx := textos(export.DibujoDeEscenaEstilos(e, tema, nil))
		a, b := tx["enviar"], tx["rechazar"]
		if a == nil || b == nil {
			t.Fatal("sin etiquetas")
		}
		if dx, dy := a.X-b.X, a.Y-b.Y; dy > -16 && dy < 16 && dx > -60 && dx < 60 {
			t.Errorf("%s: etiquetas encimadas: %v,%v y %v,%v", caso.nombre, a.X, a.Y, b.X, b.Y)
		}
	}
}
