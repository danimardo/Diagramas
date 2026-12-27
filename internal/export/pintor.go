package export

import (
	"math"
	"slices"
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
	// Sobre se dibuja después de las figuras y sin el recorte: encabezados
	// y pies de página.
	Sobre   []svg.Figura
	Enlaces []Enlace
	// Imagenes (PNG o JPEG) se dibujan sobre las figuras. Solo las admiten
	// el PDF y el HTML: el logotipo de una plantilla (RF-036).
	Imagenes []Imagen
}

// Imagen incrustada: PNG o JPEG con su rectángulo en unidades de la lámina.
type Imagen struct {
	Rect  diagrams.Rect
	Datos []byte
}

// Enlace interno de un PDF: el rectángulo (en unidades de la lámina) lleva
// a la lámina Pagina (índice desde 0).
type Enlace struct {
	Rect   diagrams.Rect
	Pagina int
}

// DocumentoPDF: un PDF. PtPorUnidad convierte las unidades de lámina en
// puntos (1 para páginas en pt, 0,75 para píxeles CSS).
type DocumentoPDF struct {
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
	t, _ := TemaPorNombre("claro")
	return DibujoDeEscenaTema(e, t)
}

// DibujoDeEscenaTema es DibujoDeEscena con los colores del tema.
func DibujoDeEscenaTema(e diagrams.Escena, tema Tema) *svg.Dibujo {
	return DibujoDeEscenaEstilos(e, tema, nil)
}

// DibujoDeEscenaEstilos dibuja además los estilos propios de cada nodo (011
// RF-042c).
func DibujoDeEscenaEstilos(e diagrams.Escena, tema Tema, estilos map[diagrams.ID]EstiloNodo) *svg.Dibujo {
	tinta, borde, relleno, cabecera, teja := tema.Texto, tema.Borde, tema.Relleno, tema.Cabecera, tema.Relacion
	e = conLimites(e)
	l := e.Limites
	d := &svg.Dibujo{Ancho: math.Max(l.Ancho, 1), Alto: math.Max(l.Alto, 1)}
	desde := svg.Matriz{1, 0, 0, 1, -l.X, -l.Y}
	secuencia := esSecuencia(e)
	elementos, delante := e.Elementos, len(e.Elementos)
	if !secuencia {
		// Como en pantalla: las zonas detrás, las relaciones en medio y los
		// nodos delante (011 RF-042d).
		elementos = slices.Clone(e.Elementos)
		slices.SortStableFunc(elementos, func(a, b diagrams.Elemento) int { return capaDeGrafo(a) - capaDeGrafo(b) })
		delante = slices.IndexFunc(elementos, func(x diagrams.Elemento) bool { return capaDeGrafo(x) > 0 })
		if delante < 0 {
			delante = len(elementos)
		}
	}
	if secuencia {
		elementos = slices.Clone(e.Elementos)
		slices.SortStableFunc(elementos, func(a, b diagrams.Elemento) int { return capaDe(a.Tipo) - capaDe(b.Tipo) })
		delante = slices.IndexFunc(elementos, func(x diagrams.Elemento) bool { return capaDe(x.Tipo) > capaMensajes })
		if delante < 0 {
			delante = len(elementos)
		}
	}
	// 008 RF-113c a e: un proceso BPMN tiene sus propios símbolos.
	if !secuencia && esBPMN(e) {
		d.Figuras = Colocar(dibujoBPMN(e, tema, estilos), desde)
		return d
	}
	var figs []svg.Figura
	// 011 RF-042b: las tablas y los grupos que traen color (DBML) son tarjetas
	// y zonas; los demás lenguajes conservan su dibujo.
	campos, valores := map[diagrams.ID][]diagrams.Elemento{}, map[diagrams.ID][]diagrams.Elemento{}
	conColor := map[diagrams.ID]bool{}
	for _, el := range e.Elementos {
		switch {
		case el.Campo != nil:
			campos[el.Padre] = append(campos[el.Padre], el)
		case el.Tipo == "valor-enumeracion":
			valores[el.Padre] = append(valores[el.Padre], el)
		case el.Tipo == "enumeracion" && el.Color != "":
			conColor[el.ID] = true
		}
	}
	pintar := func(els []diagrams.Elemento) {
		for _, el := range els {
			switch {
			case el.Campo != nil:
				continue
			case el.Forma == diagrams.FormaTarjeta:
				figs = append(figs, tarjeta(el, campos[el.ID], tema, estilos[el.ID])...)
				continue
			case el.Forma == diagrams.FormaRegion:
				figs = append(figs, region(el.Geometria, tema))
				continue
			case el.Color != "" && (el.Forma == diagrams.FormaZona || (!secuencia && el.Forma == "" && contenedorBPMN[el.Tipo])):
				figs = append(figs, zona(el, tema, efectivo(el, tema, estilos[el.ID]))...)
				continue
			case !secuencia && (el.Forma != "" || (el.Color != "" && el.Tipo != "tabla" && el.Tipo != "enumeracion" && el.Tipo != "grupo")):
				figs = append(figs, nodoConForma(el, tema, efectivo(el, tema, estilos[el.ID]))...)
				continue
			case secuencia && el.Color != "":
				figs = append(figs, elementoDeSecuencia(el, tema, estilos[el.ID])...)
				continue
			case el.Tipo == "tabla" && el.Color != "":
				figs = append(figs, tarjeta(el, campos[el.ID], tema, estilos[el.ID])...)
				continue
			case el.Tipo == "enumeracion" && el.Color != "":
				figs = append(figs, enumeracion(el, valores[el.ID], tema, estilos[el.ID])...)
				continue
			case el.Tipo == "valor-enumeracion" && conColor[el.Padre]:
				continue
			case el.Tipo == "grupo" && el.Color != "":
				figs = append(figs, zona(el, tema, estilos[el.ID])...)
				continue
			}
			g := el.Geometria
			trazo, tintaNodo, grosor := borde, tinta, 1.0
			propio := estilos[el.ID]
			if c, ok := tema.valor(propio.Borde); ok {
				trazo = c
			}
			if c, ok := tema.valor(propio.Texto); ok {
				tintaNodo = c
			}
			if propio.Grosor > 0 {
				grosor = propio.Grosor
			}
			soloTexto := secuencia && el.Tipo == "etiqueta-mensaje"
			switch {
			case soloTexto:
			case g.Ancho > 0 && g.Alto > 0:
				fondo := relleno
				if el.Tipo == "tabla" || strings.HasPrefix(el.Tipo, "participante") {
					fondo = cabecera
				}
				if c, ok := tema.valor(propio.Relleno); ok {
					fondo = c
				}
				f := svg.Figura{Trazado: rectangulo(g), Relleno: &fondo, Trazo: &trazo, Grosor: grosor, Extremo: "butt", Union: "miter"}
				if secuencia && esContenedor(el.Tipo) {
					f.Relleno = nil
				}
				figs = append(figs, f)
			case g.Ancho > 0 || g.Alto > 0:
				f := svg.Figura{Trazado: []svg.Segmento{
					{Orden: svg.Mover, Puntos: [3]svg.Punto{{X: g.X, Y: g.Y}}},
					{Orden: svg.Linea, Puntos: [3]svg.Punto{{X: g.X + g.Ancho, Y: g.Y + g.Alto}}},
				}, Trazo: &trazo, Grosor: 1, Extremo: "butt", Union: "miter"}
				if secuencia {
					f.Discontinuo = []float64{6, 4}
				}
				figs = append(figs, f)
			}
			if palabra, condicion, ok := partesDeFragmento(el.Tipo, el.Etiqueta); ok && secuencia {
				figs = append(figs, pestana(palabra, condicion, g, relleno, trazo, trazo, tintaNodo, tema, grosor, false)...)
				continue
			}
			if secuencia && el.Tipo == "rama" && propio.Texto == "" {
				tintaNodo = tema.suave()
			}
			etiqueta := el.Etiqueta
			if secuencia {
				etiqueta = rotuloDe(el.Tipo, etiqueta)
			}
			if etiqueta == "" {
				continue
			}
			fam, peso, ink := "Inter", false, tintaNodo
			if el.Tipo == "columna" {
				fam = "JetBrains Mono"
			}
			if el.Tipo == "tabla" {
				peso = true
			}
			x := g.X + 8
			if soloTexto {
				x = g.X
			}
			figs = append(figs, svg.Figura{Texto: &svg.Texto{Cadena: etiqueta, X: x, Y: g.Y + math.Min(g.Alto, 24)/2 + 4,
				Matriz: svg.Identidad, Tamano: TextoEscenaPorOmision, Familia: fam, Negrita: peso, Anclaje: svg.Inicio, Relleno: &ink}})
		}
	}
	pintar(elementos[:delante])
	var rotulos []svg.Figura
	nodos, cajas := nodosDe(e), cajasDe(e)
	aspecto := !secuencia && conAspecto(e)
	sinPuntos := e.Relaciones
	if aspecto {
		sinPuntos = slices.Clone(e.Relaciones)
		for i := range sinPuntos {
			sinPuntos[i].Puntos = nil
		}
	}
	sep := separaciones(diagrams.Escena{Elementos: e.Elementos, Relaciones: sinPuntos}, nodos, cajas)
	coloreada := slices.ContainsFunc(e.Elementos, func(x diagrams.Elemento) bool { return x.Color != "" })
	for _, r := range e.Relaciones {
		if aspecto {
			r.Puntos = nil
		}
		segs, centro, ok := trazadoDe(r, nodos, cajas, sep)
		if !ok {
			continue
		}
		c, grosor := teja, 1.25
		if secuencia && coloreada {
			// Con participantes de color, los mensajes van como en pantalla.
			c = tema.Linea
		}
		if !secuencia {
			c, grosor = tema.Linea, GrosorRelacion
			if v, ok := tema.valor(r.Color); ok {
				c = v
			}
			if r.Grueso {
				grosor = 3
			}
		}
		f := svg.Figura{Trazado: segs, Trazo: &c, Grosor: grosor, Extremo: "butt", Union: "round", Discontinuo: trazoDeRelacion(r, secuencia)}
		figs = append(figs, f)
		if secuencia {
			figs = append(figs, puntasDe(r.Estilo, r.Puntos, c)...)
		} else {
			deInicio, inicio, deFin, fin := extremos(segs)
			figs = append(figs, puntaDeGrafo(r.PuntaOrigen, deInicio, inicio, c, tema.lienzo())...)
			figs = append(figs, puntaDeGrafo(r.PuntaDestino, deFin, fin, c, tema.lienzo())...)
			if s := textoDeRelacion(r); s != "" {
				rotulos = append(rotulos, rotulo(s, centro, tema)...)
			}
		}
	}
	// Las etiquetas van sobre las líneas y bajo las tablas, como en pantalla.
	figs = append(figs, rotulos...)
	pintar(elementos[delante:])
	d.Figuras = Colocar(figs, desde)
	return d
}
