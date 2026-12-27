package export_test

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
	"diagramas/internal/exporting/svg"
	"diagramas/internal/styles"
)

// 011 RF-042b: las tablas DBML salen como tarjetas, con el aspecto de pantalla.

func escenaTarjetas() diagrams.Escena {
	r := func(x, y, w, h float64) diagrams.Rect { return diagrams.Rect{X: x, Y: y, Ancho: w, Alto: h} }
	col := func(id diagrams.ID, nombre string, i int, c diagrams.Campo) diagrams.Elemento {
		return diagrams.Elemento{ID: id, Tipo: "columna", Padre: "tabla:pedidos", Etiqueta: nombre, Campo: &c, Geometria: r(20, 72+24*float64(i), 240, 24)}
	}
	return diagrams.Escena{
		Limites: r(0, 0, 600, 200),
		Elementos: []diagrams.Elemento{
			{ID: "grupo:ventas", Tipo: "grupo", Etiqueta: "ventas", Color: "cat-2", Geometria: r(0, 0, 280, 180)},
			{ID: "tabla:pedidos", Tipo: "tabla", Padre: "grupo:ventas", Etiqueta: "pedidos", Color: "cat-2", Geometria: r(20, 40, 240, 104)},
			col("c:id", "id", 0, diagrams.Campo{Familia: "identificador", Tipo: "uuid", PK: true}),
			col("c:n", "una_columna_con_un_nombre_larguisimo_que_no_cabe", 1, diagrams.Campo{Familia: "texto", Tipo: "character varying(4000) con mucho detalle", Nulable: true, FK: true, Unico: true, Indice: true}),
			col("c:f", "creado", 2, diagrams.Campo{Familia: "fecha", Tipo: "timestamp", Nulable: true}),
			{ID: "tabla:fuente", Tipo: "tabla", Etiqueta: "fuente", Color: "#112233", ColorOscuro: "#AABBCC", Geometria: r(320, 40, 240, 32)},
		},
	}
}

func textos(d *svg.Dibujo) map[string]*svg.Texto {
	out := map[string]*svg.Texto{}
	for _, f := range d.Figuras {
		if f.Texto != nil {
			out[f.Texto.Cadena] = f.Texto
		}
	}
	return out
}

func hayRelleno(d *svg.Dibujo, c svg.Color) bool {
	return slices.ContainsFunc(d.Figuras, func(f svg.Figura) bool { return f.Relleno != nil && *f.Relleno == c })
}

func hayTrazo(d *svg.Dibujo, c svg.Color) bool {
	return slices.ContainsFunc(d.Figuras, func(f svg.Figura) bool { return f.Trazo != nil && *f.Trazo == c })
}

func color(t *testing.T, hex string) svg.Color {
	t.Helper()
	c, ok := export.ColorHex(hex)
	if !ok {
		t.Fatal(hex)
	}
	return c
}

func TestTarjetaDeTabla(t *testing.T) {
	tema, _ := export.TemaPorNombre("claro")
	d := export.DibujoDeEscenaTema(escenaTarjetas(), tema)
	tx := textos(d)
	if x := tx["pedidos"]; x == nil || !x.Negrita || x.Anclaje != svg.Medio || x.X != 140 {
		t.Fatalf("nombre de tabla centrado en seminegrita: %+v", x)
	}
	if x := tx["id"]; x == nil || !x.Negrita {
		t.Errorf("la clave primaria en seminegrita: %+v", x)
	}
	if x := tx["timestamp?"]; x == nil || x.Anclaje != svg.Fin {
		t.Errorf("tipo a la derecha con «?»: %+v", x)
	}
	if tx["uuid"] == nil {
		t.Error("falta el tipo sin nulos")
	}
	// Nada se sale de la tarjeta: lo largo se abrevia.
	abreviados := 0
	for s, x := range tx {
		f, _, err := export.ElegirFuente(x.Familia, x.Negrita, false)
		if err != nil {
			t.Fatal(err)
		}
		w := f.Ancho(s, x.Tamano)
		ini, fin := x.X, x.X+w
		switch x.Anclaje {
		case svg.Fin:
			ini, fin = x.X-w, x.X
		case svg.Medio:
			ini, fin = x.X-w/2, x.X+w/2
		}
		if ini < 0 || fin > 600 || (x.X < 260 && fin > 260) {
			t.Errorf("%q se sale: %v a %v", s, ini, fin)
		}
		if strings.Contains(s, "…") {
			abreviados++
		}
	}
	if abreviados != 2 {
		t.Errorf("esperaba nombre y tipo abreviados, hay %d", abreviados)
	}
}

func TestColoresDeTarjetaPorTema(t *testing.T) {
	tk, err := styles.CargarTokens()
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range []string{"claro", "oscuro"} {
		tema, _ := export.TemaPorNombre(nombre)
		d := export.DibujoDeEscenaTema(escenaTarjetas(), tema)
		cat := func(i int) svg.Color { return color(t, tk.Temas[nombre].Categorias[i]) }
		if !hayRelleno(d, cat(2)) {
			t.Errorf("%s: falta el borde superior del color del grupo", nombre)
		}
		// Iconos: identificador cat-3, texto cat-1, fecha cat-4.
		for _, i := range []int{3, 1, 4} {
			if !hayTrazo(d, cat(i)) {
				t.Errorf("%s: falta un icono cat-%d", nombre, i)
			}
		}
		if textos(d)["ventas"] == nil || *textos(d)["ventas"].Relleno != cat(2) {
			t.Errorf("%s: el nombre del grupo lleva su color", nombre)
		}
		fuente := color(t, map[string]string{"claro": "#112233", "oscuro": "#AABBCC"}[nombre])
		if !hayRelleno(d, fuente) {
			t.Errorf("%s: falta el color de la fuente", nombre)
		}
	}
}

func TestTarjetaMonocroma(t *testing.T) {
	tema, _ := export.TemaPorNombre("monocromatico")
	d := export.DibujoDeEscenaTema(escenaTarjetas(), tema)
	gris := func(c *svg.Color) bool { return c == nil || (c.R == c.G && c.G == c.B) }
	for _, f := range d.Figuras {
		if !gris(f.Relleno) || !gris(f.Trazo) || (f.Texto != nil && !gris(f.Texto.Relleno)) {
			t.Fatalf("color en el tema monocromático: %+v", f)
		}
	}
}
