package export

import (
	"math"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting/svg"
)

// El pintor (T004 y T005, D-011-1) dibuja en PDF, PNG, JPEG y SVG un
// Dibujo de figuras planas (trazados, relleno, trazo y texto). Es propio,
// sobre golang.org/x/image (BSD-3): decisión del promotor del 21-12-2026,
// que sustituye a tdewolff/canvas por sus licencias transitivas.

// MargenImagen: unidades de escena alrededor de la escena en SVG, PNG y
// JPEG.
const MargenImagen = 8.0

// Lamina es una página o imagen lista para pintar. Las figuras están en
// unidades de la lámina, con el eje Y hacia abajo; Recorte, si no es nil,
// limita el dibujo.
type Lamina struct {
	Ancho, Alto float64
	Fondo       *svg.Color
	Recorte     *diagrams.Rect
	Figuras     []svg.Figura
	Enlaces     []Enlace
}

// Enlace interno de un PDF: el rectángulo (en unidades de la lámina) lleva
// a la lámina Pagina (índice desde 0).
type Enlace struct {
	Rect   diagrams.Rect
	Pagina int
}

// Documento: un PDF. PtPorUnidad convierte las unidades de lámina en
// puntos (1 para páginas en pt, 0,75 para píxeles CSS).
type Documento struct {
	Titulo      string
	Autor       string
	Idioma      string
	PtPorUnidad float64
	Laminas     []Lamina
}

// Colocar transforma las figuras del dibujo con m (de dibujo a lámina).
func Colocar(figs []svg.Figura, m svg.Matriz) []svg.Figura {
	esc := math.Sqrt(math.Abs(m[0]*m[3] - m[1]*m[2]))
	out := make([]svg.Figura, len(figs))
	for k, f := range figs {
		g := f
		if f.Trazado != nil {
			g.Trazado = make([]svg.Segmento, len(f.Trazado))
			for j, s := range f.Trazado {
				g.Trazado[j].Orden = s.Orden
				for i := range s.Puntos {
					g.Trazado[j].Puntos[i] = m.Aplicar(s.Puntos[i])
				}
			}
			g.Grosor = f.Grosor * esc
			if f.Discontinuo != nil {
				g.Discontinuo = make([]float64, len(f.Discontinuo))
				for j, v := range f.Discontinuo {
					g.Discontinuo[j] = v * esc
				}
			}
		}
		if f.Texto != nil {
			t := *f.Texto
			t.Matriz = m.Por(t.Matriz)
			g.Texto = &t
		}
		out[k] = g
	}
	return out
}

// LaminaDeDibujo coloca el dibujo en una lámina con margen a cada lado.
func LaminaDeDibujo(d *svg.Dibujo, margen float64) Lamina {
	return Lamina{
		Ancho: d.Ancho + 2*margen, Alto: d.Alto + 2*margen,
		Figuras: Colocar(d.Figuras, svg.Matriz{1, 0, 0, 1, margen, margen}),
	}
}

// Estilos de la escena (los mismos para todos los lenguajes hasta que 005
// aporte los del lienzo).
var (
	tinta    = svg.Color{R: 0x1f / 255.0, G: 0x29 / 255.0, B: 0x37 / 255.0, A: 1}
	borde    = svg.Color{R: 0x64 / 255.0, G: 0x74 / 255.0, B: 0x8b / 255.0, A: 1}
	relleno  = svg.Color{R: 0xf8 / 255.0, G: 0xfa / 255.0, B: 0xfc / 255.0, A: 1}
	cabecera = svg.Color{R: 0xe2 / 255.0, G: 0xe8 / 255.0, B: 0xf0 / 255.0, A: 1}
	teja     = svg.Color{R: 0xc2 / 255.0, G: 0x5b / 255.0, B: 0x3f / 255.0, A: 1}
)

func rectangulo(g diagrams.Rect) []svg.Segmento {
	p := func(x, y float64) svg.Punto { return svg.Punto{X: x, Y: y} }
	return []svg.Segmento{
		{Orden: svg.Mover, Puntos: [3]svg.Punto{p(g.X, g.Y)}},
		{Orden: svg.Linea, Puntos: [3]svg.Punto{p(g.X+g.Ancho, g.Y)}},
		{Orden: svg.Linea, Puntos: [3]svg.Punto{p(g.X+g.Ancho, g.Y+g.Alto)}},
		{Orden: svg.Linea, Puntos: [3]svg.Punto{p(g.X, g.Y+g.Alto)}},
		{Orden: svg.Cerrar},
	}
}

// DibujoDeEscena convierte la escena de 003 en figuras: un rectángulo por
// elemento con área, una línea por elemento lineal, su etiqueta y un trazado
// por relación. El dibujo empieza en (0, 0): se restan los límites.
func DibujoDeEscena(e diagrams.Escena) *svg.Dibujo {
	l := e.Limites
	d := &svg.Dibujo{Ancho: math.Max(l.Ancho, 1), Alto: math.Max(l.Alto, 1)}
	desde := svg.Matriz{1, 0, 0, 1, -l.X, -l.Y}
	var figs []svg.Figura
	for _, el := range e.Elementos {
		g := el.Geometria
		trazo := borde
		switch {
		case g.Ancho > 0 && g.Alto > 0:
			fondo := relleno
			if el.Tipo == "tabla" || strings.HasPrefix(el.Tipo, "participante") {
				fondo = cabecera
			}
			figs = append(figs, svg.Figura{Trazado: rectangulo(g), Relleno: &fondo, Trazo: &trazo, Grosor: 1, Extremo: "butt", Union: "miter"})
		case g.Ancho > 0 || g.Alto > 0:
			figs = append(figs, svg.Figura{Trazado: []svg.Segmento{
				{Orden: svg.Mover, Puntos: [3]svg.Punto{{X: g.X, Y: g.Y}}},
				{Orden: svg.Linea, Puntos: [3]svg.Punto{{X: g.X + g.Ancho, Y: g.Y + g.Alto}}},
			}, Trazo: &trazo, Grosor: 1, Extremo: "butt", Union: "miter"})
		}
		if el.Etiqueta == "" {
			continue
		}
		fam, peso, ink := "Inter", false, tinta
		if el.Tipo == "columna" {
			fam = "JetBrains Mono"
		}
		if el.Tipo == "tabla" {
			peso = true
		}
		figs = append(figs, svg.Figura{Texto: &svg.Texto{Cadena: el.Etiqueta, X: g.X + 8, Y: g.Y + math.Min(g.Alto, 24)/2 + 4,
			Matriz: svg.Identidad, Tamano: TextoEscenaPorOmision, Familia: fam, Negrita: peso, Anclaje: svg.Inicio, Relleno: &ink}})
	}
	for _, r := range e.Relaciones {
		if len(r.Puntos) < 2 {
			continue
		}
		var segs []svg.Segmento
		for k, p := range r.Puntos {
			o := svg.Linea
			if k == 0 {
				o = svg.Mover
			}
			segs = append(segs, svg.Segmento{Orden: o, Puntos: [3]svg.Punto{{X: p.X, Y: p.Y}}})
		}
		c := teja
		figs = append(figs, svg.Figura{Trazado: segs, Trazo: &c, Grosor: 1.25, Extremo: "butt", Union: "round"})
	}
	d.Figuras = Colocar(figs, desde)
	return d
}
