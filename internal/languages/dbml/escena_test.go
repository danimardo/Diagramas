package dbml

import (
	"fmt"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
)

// modeloGrande tiene grupos, tablas de alturas distintas, enumeraciones y
// notas, sin pasar por Node.
func modeloGrande() *Modelo {
	m := &Modelo{}
	for i := range 14 {
		nombre := fmt.Sprintf("t%d", i)
		t := Tabla{ID: IDTabla("public", nombre), Esquema: "public", Nombre: nombre}
		for c := range 1 + i%5 {
			cn := fmt.Sprintf("c%d", c)
			t.Columnas = append(t.Columnas, Columna{ID: IDColumna("public", nombre, cn), Nombre: cn})
		}
		m.Tablas = append(m.Tablas, t)
	}
	for g := range 2 {
		x := Grupo{ID: diagrams.ID(fmt.Sprintf("grupo:public.g%d", g)), Nombre: "g"}
		for i := range 5 {
			x.Tablas = append(x.Tablas, m.Tablas[g*5+i].ID)
		}
		// Repetidas y desconocidas no se dibujan dos veces.
		x.Tablas = append(x.Tablas, m.Tablas[0].ID, "tabla:public.no")
		m.Grupos = append(m.Grupos, x)
	}
	m.Enumeraciones = []Enumeracion{{ID: "enum:public.e", Nombre: "e", Valores: []ValorEnum{{ID: "valor:public.e.a", Nombre: "a"}, {ID: "valor:public.e.b", Nombre: "b"}}}}
	m.Notas = []Nota{{ID: "nota:n", Contenido: " x "}}
	col := func(i int) Extremo { return Extremo{Tabla: m.Tablas[i].ID, Columnas: []string{"c0"}} }
	for _, p := range [][2]int{{0, 1}, {1, 0}, {0, 5}, {12, 3}, {13, 13}} {
		m.Relaciones = append(m.Relaciones, Relacion{ID: diagrams.ID(fmt.Sprintf("relacion:%d-%d", p[0], p[1])), Tipo: Fisica, Origen: col(p[0]), Destino: col(p[1])})
	}
	return m
}

func solapan(a, b diagrams.Rect) bool {
	return a.X < b.X+b.Ancho && b.X < a.X+a.Ancho && a.Y < b.Y+b.Alto && b.Y < a.Y+a.Alto
}

// Ningún bloque se solapa con otro, cada hijo cabe en su padre, todo cabe en
// los límites y las relaciones salen del borde de su elemento.
func TestEscenaGeometria(t *testing.T) {
	m := modeloGrande()
	for _, detalle := range []string{"", diagrams.DetalleResumen} {
		t.Run("detalle "+detalle, func(t *testing.T) {
			e := Escena(m, detalle)
			g := map[diagrams.ID]diagrams.Rect{}
			porPadre := map[diagrams.ID][]diagrams.Elemento{}
			for _, x := range e.Elementos {
				if _, ok := g[x.ID]; ok {
					t.Fatalf("elemento repetido: %s", x.ID)
				}
				g[x.ID] = x.Geometria
				porPadre[x.Padre] = append(porPadre[x.Padre], x)
				if !dentro(x.Geometria, e.Limites) {
					t.Errorf("%s fuera de los límites: %+v en %+v", x.ID, x.Geometria, e.Limites)
				}
			}
			for padre, hijos := range porPadre {
				for i, a := range hijos {
					if padre != "" && !dentro(a.Geometria, g[padre]) {
						t.Errorf("%s no cabe en %s", a.ID, padre)
					}
					for _, b := range hijos[i+1:] {
						if solapan(a.Geometria, b.Geometria) {
							t.Errorf("%s y %s se solapan", a.ID, b.ID)
						}
					}
				}
			}
			tablas, columnas := 0, 0
			for _, x := range e.Elementos {
				// Lo que va dentro de un bloque queda debajo de su cabecera.
				if x.Padre != "" && x.Geometria.Y < g[x.Padre].Y+altoCabecera {
					t.Errorf("%s tapa la cabecera de %s", x.ID, x.Padre)
				}
				switch x.Tipo {
				case "tabla":
					tablas++
				case "columna":
					columnas++
				}
			}
			if tablas != 14 || (detalle == "") != (columnas > 0) {
				t.Fatalf("tablas=%d columnas=%d", tablas, columnas)
			}
			for _, r := range e.Relaciones {
				o, d := g[r.Origen], g[r.Destino]
				a, b := r.Puntos[0], r.Puntos[1]
				if a.Y != o.Y+o.Alto/2 || b.Y != d.Y+d.Alto/2 || (a.X != o.X && a.X != o.X+o.Ancho) || (b.X != d.X && b.X != d.X+d.Ancho) {
					t.Errorf("%s: puntos %+v fuera del borde de %+v y %+v", r.ID, r.Puntos, o, d)
				}
				// Sale por la derecha hacia la derecha y por la izquierda hacia la
				// izquierda.
				if o.X < d.X && (a.X != o.X+o.Ancho || b.X != d.X) || o.X > d.X && (a.X != o.X || b.X != d.X+d.Ancho) {
					t.Errorf("%s: lados equivocados %+v", r.ID, r.Puntos)
				}
			}
		})
	}
}

// La colocación es una cuadrícula por estantes aproximadamente cuadrada, no
// una sola fila ni una sola columna.
func TestEscenaProporcion(t *testing.T) {
	var us []Tabla
	for i := range 100 {
		n := fmt.Sprintf("t%d", i)
		us = append(us, Tabla{ID: IDTabla("public", n), Esquema: "public", Nombre: n, Columnas: []Columna{{ID: IDColumna("public", n, "c"), Nombre: "c"}}})
	}
	l := Escena(&Modelo{Tablas: us}, "").Limites
	if r := l.Ancho / l.Alto; r < 0.8 || r > 2 {
		t.Fatalf("proporción %.2f: %+v", r, l)
	}
	// Con pocas tablas caben cuatro por fila.
	l = Escena(&Modelo{Tablas: us[:4]}, "").Limites
	if l.Ancho != 4*anchoTabla+3*separacion || l.Alto != altoCabecera+altoFila {
		t.Fatalf("cuatro tablas en una fila: %+v", l)
	}
}

// Un grupo coloca sus tablas en una rejilla de ⌈√n⌉ columnas.
func TestRejilla(t *testing.T) {
	pos, ancho, alto := rejilla([]float64{10, 30, 20, 5, 50})
	const p = anchoTabla + separacion
	want := [][2]float64{{0, 0}, {p, 0}, {2 * p, 0}, {0, 30 + separacion}, {p, 30 + separacion}}
	if fmt.Sprint(pos) != fmt.Sprint(want) || ancho != 3*p-separacion || alto != 30+separacion+50 {
		t.Fatalf("rejilla = %v %v %v", pos, ancho, alto)
	}
	// Una rejilla completa no deja una fila vacía al final.
	if _, _, alto := rejilla([]float64{10, 10, 10, 10}); alto != 10+separacion+10 {
		t.Fatalf("rejilla completa: alto %v", alto)
	}
	if pos, ancho, alto := rejilla(nil); pos != nil || ancho != 0 || alto != 0 {
		t.Fatalf("rejilla vacía = %v %v %v", pos, ancho, alto)
	}
}

// Una etiqueta con esquema distinto del predeterminado lo muestra.
func TestEscenaEtiquetaConEsquema(t *testing.T) {
	e := Escena(&Modelo{Tablas: []Tabla{{ID: "tabla:s.a", Esquema: "s", Nombre: "a"}, {ID: "tabla:public.a", Esquema: "public", Nombre: "a"}}}, "")
	if got := e.Elementos[0].Etiqueta + " " + e.Elementos[1].Etiqueta; got != "s.a a" || strings.Contains(e.Elementos[1].Etiqueta, ".") {
		t.Fatalf("etiquetas = %q", got)
	}
}
