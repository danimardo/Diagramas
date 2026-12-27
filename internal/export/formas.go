package export

// Aspecto de flujo, clases, entidad-relación, estados, BPMN y secuencias (011
// RF-042e): las formas, los colores, los iconos y las puntas que el lienzo
// dibuja a partir de la misma escena.

import (
	"math"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting/svg"
)

// esTarjeta: las filas de su interior se dibujan y se mueven con ella.
func esTarjeta(e diagrams.Elemento) bool {
	return e.Tipo == "tabla" || e.Tipo == "enumeracion" || e.Tipo == "vista" || e.Forma == diagrams.FormaTarjeta
}

// conAspecto: un grafo cuyas formas decide Go; sus relaciones se trazan como
// en pantalla.
func conAspecto(e diagrams.Escena) bool {
	for _, x := range e.Elementos {
		if x.Forma != "" {
			return true
		}
	}
	return false
}

var contenedorBPMN = map[string]bool{"participante": true, "proceso": true, "carril": true, "subproceso": true}

// efectivo añade a lo de la persona los colores escritos en la fuente: manda la
// persona.
func efectivo(el diagrams.Elemento, t Tema, e EstiloNodo) EstiloNodo {
	d := el.Declarado
	if d == nil || t.Nombre == "monocromatico" {
		return e
	}
	if e.Relleno == "" {
		e.Relleno, e.Cabecera = d.Relleno, d.Relleno
		if e.Texto == "" && e.TintaClara == "" {
			e.Texto = d.Texto
		}
	}
	if e.Borde == "" {
		e.Borde = d.Borde
	}
	return e
}

// tinta es el color que se lee sobre un fondo propio (005 RF-154a).
func (t Tema) tinta(e EstiloNodo) (svg.Color, bool) {
	if t.Nombre == "oscuro" {
		return t.valor(e.TintaOscura)
	}
	return t.valor(e.TintaClara)
}

func (t Tema) lienzo() svg.Color {
	if t.Fondo != nil {
		return *t.Fondo
	}
	return svg.Color{R: 1, G: 1, B: 1, A: 1}
}

// tintado mezcla el color con el fondo; el monocromático no se tiñe.
func (t Tema) tintado(c, fondo svg.Color, peso float64) svg.Color {
	if len(t.Categorias) != 8 {
		return fondo
	}
	return mezcla(c, fondo, peso)
}

func ruta(puntos ...svg.Punto) []svg.Segmento {
	out := make([]svg.Segmento, 0, len(puntos)+1)
	for i, p := range puntos {
		o := svg.Linea
		if i == 0 {
			o = svg.Mover
		}
		out = append(out, svg.Segmento{Orden: o, Puntos: [3]svg.Punto{p}})
	}
	return out
}

func cerrada(puntos ...svg.Punto) []svg.Segmento {
	return append(ruta(puntos...), svg.Segmento{Orden: svg.Cerrar})
}

// poligonos en un cuadro de 100 × 100, como los de la pantalla (contornos.ts).
var poligonos = map[string][]float64{
	diagrams.FormaRombo:          {50, 0, 100, 50, 50, 100, 0, 50},
	diagrams.FormaHexagono:       {12, 0, 88, 0, 100, 50, 88, 100, 12, 100, 0, 50},
	diagrams.FormaParalelogramo:  {15, 0, 100, 0, 85, 100, 0, 100},
	diagrams.FormaParalelogramoI: {0, 0, 85, 0, 100, 100, 15, 100},
	diagrams.FormaTrapecio:       {15, 0, 85, 0, 100, 100, 0, 100},
	diagrams.FormaTrapecioI:      {0, 0, 100, 0, 85, 100, 15, 100},
	diagrams.FormaBandera:        {0, 0, 100, 0, 100, 100, 0, 100, 14, 50},
}

// elipse inscrita en el rectángulo.
func elipse(g diagrams.Rect) []svg.Segmento {
	const k = 0.5523
	rx, ry := g.Ancho/2, g.Alto/2
	cx, cy := g.X+rx, g.Y+ry
	p := func(x, y float64) svg.Punto { return svg.Punto{X: cx + x*rx, Y: cy + y*ry} }
	curva := func(a, b, c svg.Punto) svg.Segmento {
		return svg.Segmento{Orden: svg.Cubica, Puntos: [3]svg.Punto{a, b, c}}
	}
	return []svg.Segmento{
		{Orden: svg.Mover, Puntos: [3]svg.Punto{p(1, 0)}},
		curva(p(1, k), p(k, 1), p(0, 1)),
		curva(p(-k, 1), p(-1, k), p(-1, 0)),
		curva(p(-1, -k), p(-k, -1), p(0, -1)),
		curva(p(k, -1), p(1, -k), p(1, 0)),
		{Orden: svg.Cerrar},
	}
}

// contorno devuelve los trazados de una forma; el primero es el que se rellena.
func contorno(forma string, g diagrams.Rect) [][]svg.Segmento {
	if ps, ok := poligonos[forma]; ok {
		var pts []svg.Punto
		for i := 0; i+1 < len(ps); i += 2 {
			pts = append(pts, svg.Punto{X: g.X + g.Ancho*ps[i]/100, Y: g.Y + g.Alto*ps[i+1]/100})
		}
		return [][]svg.Segmento{cerrada(pts...)}
	}
	r := func(radio float64) []svg.Segmento {
		radio = math.Min(radio, math.Min(g.Ancho, g.Alto)/2)
		return redondeado(g, radio, radio)
	}
	switch forma {
	case diagrams.FormaRedondeada:
		return [][]svg.Segmento{r(12)}
	case diagrams.FormaEstadio:
		return [][]svg.Segmento{r(g.Alto / 2)}
	case diagrams.FormaCirculo:
		return [][]svg.Segmento{elipse(g)}
	case diagrams.FormaDobleCirculo:
		dentro := diagrams.Rect{X: g.X + 4, Y: g.Y + 4, Ancho: math.Max(g.Ancho-8, 0), Alto: math.Max(g.Alto-8, 0)}
		return [][]svg.Segmento{elipse(g), elipse(dentro)}
	case diagrams.FormaSubrutina:
		linea := func(x float64) []svg.Segmento { return ruta(svg.Punto{X: x, Y: g.Y}, svg.Punto{X: x, Y: g.Y + g.Alto}) }
		return [][]svg.Segmento{rectangulo(g), linea(g.X + g.Ancho*0.07), linea(g.X + g.Ancho*0.93)}
	case diagrams.FormaCilindro:
		ry := math.Min(g.Alto*0.11, 14)
		x0, x1, y0, y1 := g.X, g.X+g.Ancho, g.Y+ry, g.Y+g.Alto-ry
		p := func(x, y float64) svg.Punto { return svg.Punto{X: x, Y: y} }
		curva := func(a, b, c svg.Punto) svg.Segmento {
			return svg.Segmento{Orden: svg.Cubica, Puntos: [3]svg.Punto{a, b, c}}
		}
		alto := ry * 4 / 3
		cuerpo := []svg.Segmento{
			{Orden: svg.Mover, Puntos: [3]svg.Punto{p(x0, y0)}},
			curva(p(x0, y0-alto), p(x1, y0-alto), p(x1, y0)),
			{Orden: svg.Linea, Puntos: [3]svg.Punto{p(x1, y1)}},
			curva(p(x1, y1+alto), p(x0, y1+alto), p(x0, y1)),
			{Orden: svg.Cerrar},
		}
		tapa := []svg.Segmento{{Orden: svg.Mover, Puntos: [3]svg.Punto{p(x0, y0)}}, curva(p(x0, y0+alto), p(x1, y0+alto), p(x1, y0))}
		return [][]svg.Segmento{cuerpo, tapa}
	}
	return [][]svg.Segmento{r(4)}
}

// centrado es un rótulo en el centro del rectángulo, con su icono delante.
func centrado(etiqueta, simbolo string, g diagrams.Rect, tam float64, c, colorIcono svg.Color) []svg.Figura {
	hueco := 0.0
	if _, ok := iconos[simbolo]; ok {
		hueco = ladoIcono + 6
	}
	s, ancho := abreviar(etiqueta, "Inter", false, tam, math.Max(g.Ancho-8-hueco, 0))
	var out []svg.Figura
	if hueco > 0 {
		out = icono(simbolo, g.X+(g.Ancho-ancho-hueco)/2, g.Y+(g.Alto-ladoIcono)/2, ladoIcono, colorIcono)
	}
	if s == "" {
		return out
	}
	return append(out, texto(s, g.X+g.Ancho/2+hueco/2, g.Y+g.Alto/2+4, tam, false, svg.Medio, c))
}

// nodoConForma dibuja un nodo de flujo o de estado.
func nodoConForma(el diagrams.Elemento, t Tema, e EstiloNodo) []svg.Figura {
	g := el.Geometria
	forma := el.Forma
	if forma == "" {
		forma = diagrams.FormaRectangulo
	}
	switch forma {
	case diagrams.FormaInicio:
		c := t.Texto
		return []svg.Figura{caja(elipse(g), &c, nil)}
	case diagrams.FormaFin:
		c, fondo := t.Texto, t.lienzo()
		dentro := diagrams.Rect{X: g.X + g.Ancho*0.25, Y: g.Y + g.Alto*0.25, Ancho: g.Ancho / 2, Alto: g.Alto / 2}
		anillo := caja(elipse(g), &fondo, &c)
		anillo.Grosor = 1.5
		return []svg.Figura{anillo, caja(elipse(dentro), &c, nil)}
	case diagrams.FormaBarra:
		c := t.Texto
		return []svg.Figura{caja(redondeado(g, 2, 2), &c, nil)}
	}
	relleno, borde, tintaNodo, grosor := t.Relleno, t.Borde, t.Texto, 1.0
	colorIcono := t.Texto
	if el.Color != "" {
		c := t.acento(el.Color, el.ColorOscuro)
		if propio, ok := t.valor(e.Acento); ok {
			c = propio
		}
		relleno, borde, grosor, colorIcono = t.tintado(c, t.Relleno, 0.13), c, 1.5, c
	}
	if c, ok := t.valor(e.Relleno); ok {
		relleno = c
	}
	if c, ok := t.valor(e.Borde); ok {
		borde = c
	}
	if c, ok := t.tinta(e); ok {
		tintaNodo, colorIcono = c, c
	}
	if c, ok := t.valor(e.Texto); ok {
		tintaNodo = c
	}
	if e.Grosor > 0 {
		grosor = e.Grosor
	}
	var out []svg.Figura
	for i, trazado := range contorno(forma, g) {
		f := caja(trazado, nil, &borde)
		if i == 0 {
			f.Relleno = &relleno
		}
		f.Grosor = grosor
		out = append(out, f)
	}
	return append(out, centrado(el.Etiqueta, el.Icono, g, tamNombre, tintaNodo, colorIcono)...)
}

// region es una de las divisiones de un estado concurrente.
func region(g diagrams.Rect, t Tema) svg.Figura {
	c := t.Borde
	f := caja(rectangulo(g), nil, &c)
	f.Discontinuo = []float64{8, 4}
	return f
}

// puntoSecuencia dibuja un elemento de secuencia con color (007 RF-112a).
func elementoDeSecuencia(el diagrams.Elemento, t Tema, e EstiloNodo) []svg.Figura {
	g := el.Geometria
	c := t.acento(el.Color, el.ColorOscuro)
	if propio, ok := t.valor(e.Acento); ok {
		c = propio
	}
	borde, tintaNodo, grosor := c, t.Texto, 1.0
	if v, ok := t.valor(e.Borde); ok {
		borde = v
	}
	colorIcono := borde
	if v, ok := t.tinta(e); ok {
		tintaNodo, colorIcono = v, v
	}
	if v, ok := t.valor(e.Texto); ok {
		tintaNodo, colorIcono = v, v
	}
	if e.Grosor > 0 {
		grosor = e.Grosor
	}
	if el.Tipo == "linea-de-vida" {
		suave := mezcla(borde, t.lienzo(), 0.6)
		return []svg.Figura{{Trazado: ruta(svg.Punto{X: g.X, Y: g.Y}, svg.Punto{X: g.X + g.Ancho, Y: g.Y + g.Alto}),
			Trazo: &suave, Grosor: grosor, Discontinuo: []float64{6, 4}, Extremo: "butt", Union: "miter"}}
	}
	participante := strings.HasPrefix(el.Tipo, "participante-")
	fuerza := 0.16
	switch {
	case participante:
		fuerza, grosor = 0.13, math.Max(grosor, 1.5)
	case el.Tipo == "activacion":
		fuerza = 0.3
	case esContenedor(el.Tipo):
		fuerza = 0.07
	}
	relleno := t.tintado(c, t.Relleno, fuerza)
	if v, ok := t.valor(e.Relleno); ok {
		relleno = v
	}
	f := caja(redondeado(g, 4, 4), &relleno, &borde)
	f.Grosor = grosor
	if esContenedor(el.Tipo) {
		// El bloque tiñe lo que encierra sin tapar las líneas de vida.
		// Se pinta antes que las líneas de vida, así que no las tapa.
		velo := t.tintado(c, t.lienzo(), 0.07)
		f.Relleno = &velo
		if len(t.Categorias) != 8 {
			f.Relleno = nil
		}
	}
	out := []svg.Figura{f}
	if palabra, condicion, ok := partesDeFragmento(el.Tipo, el.Etiqueta); ok {
		propio := e.Texto != "" || e.TintaClara != ""
		return append(out, pestana(palabra, condicion, g, relleno, c, borde, tintaNodo, t, grosor, propio)...)
	}
	rotulo := rotuloDe(el.Tipo, el.Etiqueta)
	switch {
	case rotulo == "":
		return out
	case esContenedor(el.Tipo):
		return append(out, texto(rotulo, g.X+8, g.Y+17, tamNombre, false, svg.Inicio, tintaNodo))
	}
	return append(out, centrado(rotulo, el.Icono, g, tamNombre, tintaNodo, colorIcono)...)
}

// pestana es la palabra de un bloque en su esquina y la condición, aparte
// (007 RF-112b).
func pestana(palabra, condicion string, g diagrams.Rect, base, acento, borde, tinta svg.Color, t Tema, grosor float64, propio bool) []svg.Figura {
	ancho := 8 * float64(len(palabra))
	if f, _, err := ElegirFuente("Inter", true, false); err == nil {
		ancho = f.Ancho(palabra, tamNombre)
	}
	ancho += 20
	p := func(x, y float64) svg.Punto { return svg.Punto{X: g.X + x, Y: g.Y + y} }
	fondo := t.tintado(acento, t.Relleno, 0.2)
	if len(t.Categorias) != 8 {
		fondo = base
	}
	marco := caja(cerrada(p(0, 0), p(ancho, 0), p(ancho, 13), p(ancho-7, 20), p(0, 20)), &fondo, &borde)
	marco.Grosor = grosor
	out := []svg.Figura{marco, texto(palabra, g.X+8, g.Y+15, tamNombre, true, svg.Inicio, tinta)}
	if condicion != "" {
		suave := t.suave()
		if propio {
			suave = tinta
		}
		out = append(out, texto(condicion, g.X+ancho+8, g.Y+15, tamNombre, false, svg.Inicio, suave))
	}
	return out
}

// punta dibuja la punta de una relación de grafo en `hasta`, mirando desde
// `desde` (como los marcadores de Puntas.svelte).
func puntaDeGrafo(tipo string, desde, hasta svg.Punto, color, fondo svg.Color) []svg.Figura {
	d := math.Hypot(hasta.X-desde.X, hasta.Y-desde.Y)
	if d == 0 || tipo == "" {
		return nil
	}
	ux, uy := (hasta.X-desde.X)/d, (hasta.Y-desde.Y)/d
	// p(a, l): a unidades hacia atrás desde la punta y l hacia un lado.
	p := func(a, l float64) svg.Punto { return svg.Punto{X: hasta.X - ux*a - uy*l, Y: hasta.Y - uy*a + ux*l} }
	figura := func(t []svg.Segmento, relleno *svg.Color) svg.Figura {
		return svg.Figura{Trazado: t, Relleno: relleno, Trazo: &color, Grosor: 1.1, Extremo: "butt", Union: "miter"}
	}
	switch tipo {
	case "flecha":
		return []svg.Figura{figura(cerrada(p(10, 4.5), p(0, 0), p(10, -4.5)), &color)}
	case "triangulo":
		return []svg.Figura{figura(cerrada(p(11, 5.5), p(0, 0), p(11, -5.5)), &fondo)}
	case "rombo":
		return []svg.Figura{figura(cerrada(p(0, 0), p(5.5, 4.5), p(11, 0), p(5.5, -4.5)), &color)}
	case "rombo-hueco":
		return []svg.Figura{figura(cerrada(p(0, 0), p(5.5, 4.5), p(11, 0), p(5.5, -4.5)), &fondo)}
	case "circulo":
		c := p(4.5, 0)
		return []svg.Figura{figura(elipse(diagrams.Rect{X: c.X - 4, Y: c.Y - 4, Ancho: 8, Alto: 8}), &fondo)}
	case "flecha-abierta":
		return []svg.Figura{figura(ruta(p(9, 4.5), p(0, 0), p(9, -4.5)), nil)}
	case "defecto":
		return []svg.Figura{figura(ruta(p(4, 5), p(9, -5)), nil)}
	case "cruz":
		return []svg.Figura{figura(ruta(p(8, 4), p(1, -4)), nil), figura(ruta(p(8, -4), p(1, 4)), nil)}
	}
	return nil
}

// extremos da cada punta del recorrido y el punto desde el que llega a ella.
func extremos(segs []svg.Segmento) (deInicio, inicio, deFin, fin svg.Punto) {
	var puntos []svg.Punto
	for _, s := range segs {
		switch s.Orden {
		case svg.Mover, svg.Linea:
			puntos = append(puntos, s.Puntos[0])
		case svg.Cubica:
			puntos = append(puntos, s.Puntos[:]...)
		}
	}
	if len(puntos) < 2 {
		return
	}
	// Los puntos repetidos no dicen la dirección.
	lejos := func(de, paso int) svg.Punto {
		for i := de; i >= 0 && i < len(puntos); i += paso {
			if math.Hypot(puntos[i].X-puntos[de-paso].X, puntos[i].Y-puntos[de-paso].Y) > 0.01 {
				return puntos[i]
			}
		}
		return puntos[de]
	}
	n := len(puntos)
	return lejos(1, 1), puntos[0], lejos(n-2, -1), puntos[n-1]
}

// textoDeRelacion es el rótulo de la pantalla: etiqueta y cardinalidad.
func textoDeRelacion(r diagrams.Relacion) string {
	return strings.TrimSpace(r.Etiqueta + "  " + r.Cardinalidad)
}
