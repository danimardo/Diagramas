package export

// Recorrido de las relaciones (011 RF-042d). La pantalla une los nodos con la
// arista «smoothstep» de @xyflow/system 1.0.2 (MIT): aquí se repite su cálculo
// (`getPoints` y `getBend`) y testdata/recorridos.json, generado con la propia
// biblioteca, lo comprueba. Los lados los elige `ladosDeRelacion`
// (frontend/src/features/lienzo/geometria.ts).

import (
	"math"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting/svg"
)

// Lado de un nodo por el que sale o llega una relación.
type Lado string

// Lados de un nodo.
const (
	Izquierda Lado = "izquierda"
	Derecha   Lado = "derecha"
	Arriba    Lado = "arriba"
	Abajo     Lado = "abajo"
)

const (
	// salienteRelacion: los puntos de unión de la pantalla sobresalen 3
	// unidades del borde del nodo (mitad de su asa de 6).
	salienteRelacion = 3.0
	separacionCodo   = 20.0
	radioCodo        = 5.0
)

func ladosDeRelacion(o, d diagrams.Rect) (Lado, Lado) {
	h := math.Max(d.X-(o.X+o.Ancho), o.X-(d.X+d.Ancho))
	v := math.Max(d.Y-(o.Y+o.Alto), o.Y-(d.Y+d.Alto))
	switch {
	case h < 0 && v < 0:
		return Derecha, Izquierda
	case h >= v && d.X >= o.X:
		return Derecha, Izquierda
	case h >= v:
		return Izquierda, Derecha
	case d.Y >= o.Y:
		return Abajo, Arriba
	}
	return Arriba, Abajo
}

func puntoDeLado(g diagrams.Rect, l Lado) diagrams.Punto {
	switch l {
	case Izquierda:
		return diagrams.Punto{X: g.X - salienteRelacion, Y: g.Y + g.Alto/2}
	case Derecha:
		return diagrams.Punto{X: g.X + g.Ancho + salienteRelacion, Y: g.Y + g.Alto/2}
	case Arriba:
		return diagrams.Punto{X: g.X + g.Ancho/2, Y: g.Y - salienteRelacion}
	}
	return diagrams.Punto{X: g.X + g.Ancho/2, Y: g.Y + g.Alto + salienteRelacion}
}

// sentido es el vector unitario hacia fuera del lado.
func sentido(l Lado) diagrams.Punto {
	switch l {
	case Izquierda:
		return diagrams.Punto{X: -1}
	case Derecha:
		return diagrams.Punto{X: 1}
	case Arriba:
		return diagrams.Punto{Y: -1}
	}
	return diagrams.Punto{Y: 1}
}

// puntosCodo son los vértices del recorrido ortogonal y el centro de la
// etiqueta.
func puntosCodo(origen diagrams.Punto, lo Lado, destino diagrams.Punto, ld Lado, desvio, maximo float64) ([]diagrams.Punto, diagrams.Punto) {
	so, sd := sentido(lo), sentido(ld)
	og := diagrams.Punto{X: origen.X + so.X*separacionCodo, Y: origen.Y + so.Y*separacionCodo}
	dg := diagrams.Punto{X: destino.X + sd.X*separacionCodo, Y: destino.Y + sd.Y*separacionCodo}

	// eje: 0 es X y 1 es Y.
	eje := 1
	if lo == Izquierda || lo == Derecha {
		eje = 0
	}
	de := func(p diagrams.Punto, k int) float64 {
		if k == 0 {
			return p.X
		}
		return p.Y
	}
	dir := -1.0
	if de(og, eje) < de(dg, eje) {
		dir = 1
	}
	var medios []diagrams.Punto
	var centro diagrams.Punto
	var ajusteO, ajusteD diagrams.Punto

	if de(so, eje)*de(sd, eje) == -1 {
		centro = diagrams.Punto{X: og.X + (dg.X-og.X)*0.5, Y: og.Y + (dg.Y-og.Y)*0.5}
		// 005 RF-154b: el tramo central de las paralelas tampoco coincide.
		if v := (destino.X - origen.X) * (destino.Y - origen.Y); v != 0 && desvio != 0 {
			libre := math.Abs(destino.X-origen.X) / 2
			if eje == 1 {
				libre = math.Abs(destino.Y-origen.Y) / 2
			}
			libre = math.Max(libre-separacionCodo-1, 0)
			d := desvio * math.Min(1, libre/maximo)
			if v < 0 {
				d = -d
			}
			if eje == 0 {
				centro.X -= d
			} else {
				centro.Y -= d
			}
		}
		vertical := []diagrams.Punto{{X: centro.X, Y: og.Y}, {X: centro.X, Y: dg.Y}}
		horizontal := []diagrams.Punto{{X: og.X, Y: centro.Y}, {X: dg.X, Y: centro.Y}}
		primero, segundo := vertical, horizontal
		if eje == 1 {
			primero, segundo = horizontal, vertical
		}
		medios = segundo
		if de(so, eje) == dir {
			medios = primero
		}
	} else {
		origenDestino := []diagrams.Punto{{X: og.X, Y: dg.Y}}
		destinoOrigen := []diagrams.Punto{{X: dg.X, Y: og.Y}}
		switch {
		case eje == 0 && so.X == dir:
			medios = destinoOrigen
		case eje == 0:
			medios = origenDestino
		case so.Y == dir:
			medios = origenDestino
		default:
			medios = destinoOrigen
		}
		poner := func(p *diagrams.Punto, v float64) {
			if eje == 0 {
				p.X = v
			} else {
				p.Y = v
			}
		}
		if lo == ld {
			if dif := math.Abs(de(origen, eje) - de(destino, eje)); dif <= separacionCodo {
				hueco := math.Min(separacionCodo-1, separacionCodo-dif)
				signo := func(a, b float64) float64 {
					if a > b {
						return -1
					}
					return 1
				}
				if de(so, eje) == dir {
					poner(&ajusteO, signo(de(og, eje), de(origen, eje))*hueco)
				} else {
					poner(&ajusteD, signo(de(dg, eje), de(destino, eje))*hueco)
				}
			}
		} else {
			otro := 1 - eje
			mismo := de(so, eje) == de(sd, otro)
			mayor, menor := de(og, otro) > de(dg, otro), de(og, otro) < de(dg, otro)
			voltear := (de(so, eje) == 1 && ((!mismo && mayor) || (mismo && menor))) ||
				(de(so, eje) != 1 && ((!mismo && menor) || (mismo && mayor)))
			if voltear {
				if eje == 0 {
					medios = origenDestino
				} else {
					medios = destinoOrigen
				}
			}
		}
		po := diagrams.Punto{X: og.X + ajusteO.X, Y: og.Y + ajusteO.Y}
		pd := diagrams.Punto{X: dg.X + ajusteD.X, Y: dg.Y + ajusteD.Y}
		m := medios[0]
		if math.Max(math.Abs(po.X-m.X), math.Abs(pd.X-m.X)) >= math.Max(math.Abs(po.Y-m.Y), math.Abs(pd.Y-m.Y)) {
			centro = diagrams.Punto{X: (po.X + pd.X) / 2, Y: m.Y}
		} else {
			centro = diagrams.Punto{X: m.X, Y: (po.Y + pd.Y) / 2}
		}
	}

	todos := []diagrams.Punto{origen, {X: og.X + ajusteO.X, Y: og.Y + ajusteO.Y}}
	todos = append(todos, medios...)
	todos = append(todos, diagrams.Punto{X: dg.X + ajusteD.X, Y: dg.Y + ajusteD.Y}, destino)
	var out []diagrams.Punto
	for _, p := range todos {
		if n := len(out); n >= 2 && entre(out[n-2], out[n-1], p) {
			out = out[:n-1]
		}
		out = append(out, p)
	}
	return out, centro
}

func entre(a, b, c diagrams.Punto) bool {
	return a.X == b.X && b.X == c.X && (b.Y-a.Y)*(c.Y-b.Y) >= 0 ||
		a.Y == b.Y && b.Y == c.Y && (b.X-a.X)*(c.X-b.X) >= 0
}

// Recorrido es el trazado ortogonal con esquinas suaves entre dos puntos de
// unión y el centro de su etiqueta.
func Recorrido(origen diagrams.Punto, lo Lado, destino diagrams.Punto, ld Lado) ([]svg.Segmento, diagrams.Punto) {
	return recorridoDesviado(origen, lo, destino, ld, 0, 0)
}

// recorridoDesviado es Recorrido con el tramo central apartado `desvio`.
func recorridoDesviado(origen diagrams.Punto, lo Lado, destino diagrams.Punto, ld Lado, desvio, maximo float64) ([]svg.Segmento, diagrams.Punto) {
	ps, centro := puntosCodo(origen, lo, destino, ld, desvio, maximo)
	pt := func(x, y float64) svg.Punto { return svg.Punto{X: x, Y: y} }
	mover := func(o svg.Orden, p svg.Punto) svg.Segmento { return svg.Segmento{Orden: o, Puntos: [3]svg.Punto{p}} }
	segs := []svg.Segmento{mover(svg.Mover, pt(ps[0].X, ps[0].Y))}
	x, y := ps[0].X, ps[0].Y
	linea := func(nx, ny float64) {
		x, y = nx, ny
		segs = append(segs, mover(svg.Linea, pt(x, y)))
	}
	// curva: cuadrática con control en la esquina, escrita como cúbica.
	curva := func(q, fin svg.Punto) {
		c1 := pt(x+2.0/3*(q.X-x), y+2.0/3*(q.Y-y))
		c2 := pt(fin.X+2.0/3*(q.X-fin.X), fin.Y+2.0/3*(q.Y-fin.Y))
		segs = append(segs, svg.Segmento{Orden: svg.Cubica, Puntos: [3]svg.Punto{c1, c2, fin}})
		x, y = fin.X, fin.Y
	}
	dist := func(a, b diagrams.Punto) float64 { return math.Hypot(b.X-a.X, b.Y-a.Y) }
	haciaDe := func(menor bool) float64 {
		if menor {
			return 1
		}
		return -1
	}
	for i := 1; i < len(ps)-1; i++ {
		a, b, c := ps[i-1], ps[i], ps[i+1]
		r := math.Min(math.Min(dist(a, b)/2, dist(b, c)/2), radioCodo)
		switch {
		case a.X == b.X && b.X == c.X || a.Y == b.Y && b.Y == c.Y:
			linea(b.X, b.Y)
		case a.Y == b.Y:
			dx, dy := -haciaDe(a.X < c.X), haciaDe(a.Y < c.Y)
			linea(b.X+r*dx, b.Y)
			curva(pt(b.X, b.Y), pt(b.X, b.Y+r*dy))
		default:
			dx, dy := haciaDe(a.X < c.X), -haciaDe(a.Y < c.Y)
			linea(b.X, b.Y+r*dy)
			curva(pt(b.X, b.Y), pt(b.X+r*dx, b.Y))
		}
	}
	u := ps[len(ps)-1]
	linea(u.X, u.Y)
	return segs, centro
}

// GrosorRelacion es el grosor de las relaciones, el mismo que en pantalla.
const GrosorRelacion = 1.25

const (
	// separacionMaxima entre dos relaciones de los mismos nodos, y entre sus
	// etiquetas (frontend/src/features/lienzo/recorridos.ts).
	separacionMaxima  = 24.0
	separacionRotulos = 18.0
)

// separacion aparta una relación de las demás que unen los mismos nodos.
type separacion struct {
	desvio, rotulo float64
	// maximo es el mayor desvío de su grupo.
	maximo                 float64
	entraOrigen, entraDest float64
}

// entrada es lo que hay que meter un extremo apartado para que toque el
// contorno de un rombo o de un círculo.
func entrada(el diagrams.Elemento, horizontal bool, desvio float64) float64 {
	g := el.Geometria
	lado, fondo := g.Alto, g.Ancho
	if !horizontal {
		lado, fondo = g.Ancho, g.Alto
	}
	if lado <= 0 {
		return 0
	}
	p := math.Min(math.Abs(2*desvio/lado), 1)
	switch {
	case el.Forma == diagrams.FormaRombo || strings.HasPrefix(el.Tipo, "compuerta-"):
		return p * fondo / 2
	case el.Forma == diagrams.FormaCirculo || el.Forma == diagrams.FormaDobleCirculo || strings.HasPrefix(el.Tipo, "evento-"):
		return (1 - math.Sqrt(1-p*p)) * fondo / 2
	}
	return 0
}

// separaciones reparte en paralelo las relaciones que comparten sus dos nodos,
// en el orden de la escena (005 RF-154b). Las que traen sus puntos no se tocan.
func separaciones(e diagrams.Escena, nodos map[diagrams.ID]diagrams.ID, cajas map[diagrams.ID]diagrams.Rect) map[diagrams.ID]separacion {
	grupos := map[[2]diagrams.ID][]diagrams.Relacion{}
	for _, r := range e.Relaciones {
		if len(r.Puntos) >= 2 && !strings.HasPrefix(r.Estilo, "relacion-") {
			continue
		}
		a, b := nodos[r.Origen], nodos[r.Destino]
		if a > b {
			a, b = b, a
		}
		grupos[[2]diagrams.ID{a, b}] = append(grupos[[2]diagrams.ID{a, b}], r)
	}
	porID := map[diagrams.ID]diagrams.Elemento{}
	for _, el := range e.Elementos {
		porID[el.ID] = el
	}
	out := map[diagrams.ID]separacion{}
	for _, g := range grupos {
		if len(g) < 2 {
			continue
		}
		for i, r := range g {
			o, d := porID[nodos[r.Origen]], porID[nodos[r.Destino]]
			a, b := cajas[o.ID], cajas[d.ID]
			o.Geometria, d.Geometria = a, b
			lo, _ := ladosDeRelacion(a, b)
			horizontal := lo == Izquierda || lo == Derecha
			lado := math.Min(a.Alto, b.Alto)
			if !horizontal {
				lado = math.Min(a.Ancho, b.Ancho)
			}
			hueco := math.Min(separacionMaxima, math.Max(lado-12, 0)/float64(len(g)-1))
			k := float64(i) - float64(len(g)-1)/2
			s := separacion{desvio: k * hueco, rotulo: k * separacionRotulos, maximo: hueco * float64(len(g)-1) / 2}
			if horizontal {
				s.rotulo = k * math.Max(separacionRotulos-hueco, 0)
			}
			s.entraOrigen, s.entraDest = entrada(o, horizontal, s.desvio), entrada(d, horizontal, s.desvio)
			out[r.ID] = s
		}
	}
	return out
}

// apartado es el punto de unión de un lado, apartado y metido en el contorno.
func apartado(g diagrams.Rect, l Lado, desvio, entra float64) diagrams.Punto {
	p, v := puntoDeLado(g, l), sentido(l)
	if l == Izquierda || l == Derecha {
		p.Y += desvio
	} else {
		p.X += desvio
	}
	p.X -= v.X * entra
	p.Y -= v.Y * entra
	return p
}

// capaDeGrafo pone las zonas detrás de las relaciones y el resto delante.
func capaDeGrafo(e diagrams.Elemento) int {
	if e.Tipo == "grupo" || contenedorBPMN[e.Tipo] || e.Forma == diagrams.FormaZona || e.Forma == diagrams.FormaRegion {
		return 0
	}
	return 1
}

// nodosDe asocia cada elemento con el nodo que lo dibuja: una fila, con su
// tarjeta.
func nodosDe(e diagrams.Escena) map[diagrams.ID]diagrams.ID {
	porID := make(map[diagrams.ID]diagrams.Elemento, len(e.Elementos))
	for _, el := range e.Elementos {
		porID[el.ID] = el
	}
	out := make(map[diagrams.ID]diagrams.ID, len(e.Elementos))
	for _, el := range e.Elementos {
		out[el.ID] = el.ID
		if p, ok := porID[el.Padre]; ok && esTarjeta(p) {
			out[el.ID] = p.ID
		}
	}
	return out
}

func cajasDe(e diagrams.Escena) map[diagrams.ID]diagrams.Rect {
	out := make(map[diagrams.ID]diagrams.Rect, len(e.Elementos))
	for _, el := range e.Elementos {
		out[el.ID] = el.Geometria
	}
	return out
}

// trazadoDe es el recorrido de una relación: el de la pantalla para DBML y
// para lo que se ha movido; el del motor en los demás casos.
func trazadoDe(r diagrams.Relacion, nodos map[diagrams.ID]diagrams.ID, cajas map[diagrams.ID]diagrams.Rect, sep map[diagrams.ID]separacion) ([]svg.Segmento, diagrams.Punto, bool) {
	if len(r.Puntos) == 0 || strings.HasPrefix(r.Estilo, "relacion-") {
		a, ok := cajas[nodos[r.Origen]]
		b, okb := cajas[nodos[r.Destino]]
		if ok && okb {
			lo, ld := ladosDeRelacion(a, b)
			s := sep[r.ID]
			segs, c := recorridoDesviado(apartado(a, lo, s.desvio, s.entraOrigen), lo, apartado(b, ld, s.desvio, s.entraDest), ld, s.desvio, s.maximo)
			c.Y += s.rotulo
			return segs, c, true
		}
	}
	if len(r.Puntos) < 2 {
		return nil, diagrams.Punto{}, false
	}
	var segs []svg.Segmento
	for k, p := range r.Puntos {
		o := svg.Linea
		if k == 0 {
			o = svg.Mover
		}
		segs = append(segs, svg.Segmento{Orden: o, Puntos: [3]svg.Punto{{X: p.X, Y: p.Y}}})
	}
	m := r.Puntos[len(r.Puntos)/2]
	n := r.Puntos[(len(r.Puntos)-1)/2]
	return segs, diagrams.Punto{X: (m.X + n.X) / 2, Y: (m.Y + n.Y) / 2}, true
}

// trazoDeRelacion es el guion de cada tipo (006 RF-055): continuo, discontinuo,
// punteado o raya y punto.
func trazoDeRelacion(r diagrams.Relacion, secuencia bool) []float64 {
	if secuencia {
		if strings.HasPrefix(r.Estilo, "discontinuo") {
			return []float64{6, 4}
		}
		return nil
	}
	switch r.Trazo {
	case "discontinuo":
		return []float64{10, 6}
	case "punteado":
		return []float64{2, 5}
	}
	switch r.Tipo {
	case "logica":
		return []float64{10, 6}
	case "sugerida":
		return []float64{2, 5}
	case "vista-bd":
		return []float64{12, 4, 2, 4}
	}
	return nil
}

const (
	tamRotulo  = 10.0
	altoRotulo = 16.0
)

func anchoRotulo(s string) float64 {
	f, _, err := ElegirFuente("Inter", false, false)
	if err != nil {
		return 8 * float64(len(s))
	}
	return f.Ancho(s, tamRotulo) + 4
}

// rotulo es la cardinalidad sobre un fondo opaco, para que se lea sobre las
// líneas.
func rotulo(s string, centro diagrams.Punto, t Tema) []svg.Figura {
	fondo := svg.Color{R: 1, G: 1, B: 1, A: 1}
	if t.Fondo != nil {
		fondo = *t.Fondo
	}
	w := anchoRotulo(s)
	r := diagrams.Rect{X: centro.X - w/2, Y: centro.Y - altoRotulo/2, Ancho: w, Alto: altoRotulo}
	return []svg.Figura{
		caja(rectangulo(r), &fondo, nil),
		texto(s, centro.X, centro.Y+3.5, tamRotulo, false, svg.Medio, t.Texto),
	}
}

// LimitesDibujados abarca los nodos, las relaciones y sus etiquetas.
func LimitesDibujados(e diagrams.Escena) diagrams.Rect {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	sumar := func(x, y float64) {
		x0, y0, x1, y1 = math.Min(x0, x), math.Min(y0, y), math.Max(x1, x), math.Max(y1, y)
	}
	nodos, cajas := nodosDe(e), cajasDe(e)
	sep := separaciones(e, nodos, cajas)
	for _, el := range e.Elementos {
		if x := el.Rotulo; x != nil {
			sumar(x.X, x.Y)
			sumar(x.X+x.Ancho, x.Y+x.Alto)
		}
		if nodos[el.ID] == el.ID {
			g := el.Geometria
			sumar(g.X, g.Y)
			sumar(g.X+g.Ancho, g.Y+g.Alto)
		}
	}
	for _, r := range e.Relaciones {
		if x := r.Rotulo; x != nil {
			sumar(x.X, x.Y)
			sumar(x.X+x.Ancho, x.Y+x.Alto)
		}
		segs, c, ok := trazadoDe(r, nodos, cajas, sep)
		if !ok {
			continue
		}
		for _, s := range segs {
			switch s.Orden {
			case svg.Mover, svg.Linea:
				sumar(s.Puntos[0].X, s.Puntos[0].Y)
			case svg.Cubica:
				sumar(s.Puntos[2].X, s.Puntos[2].Y)
			}
		}
		if s := textoDeRelacion(r); s != "" {
			w := anchoRotulo(s)
			sumar(c.X-w/2, c.Y-altoRotulo/2)
			sumar(c.X+w/2, c.Y+altoRotulo/2)
		}
	}
	if x0 > x1 {
		return e.Limites
	}
	return diagrams.Rect{X: x0, Y: y0, Ancho: x1 - x0, Alto: y1 - y0}
}

// conLimites amplía los límites de un diagrama DBML para que su recorrido no
// quede cortado.
func conLimites(e diagrams.Escena) diagrams.Escena {
	if !conAspecto(e) && !esBPMN(e) && !slices.ContainsFunc(e.Relaciones, func(r diagrams.Relacion) bool { return strings.HasPrefix(r.Estilo, "relacion-") }) {
		return e
	}
	a, b := e.Limites, LimitesDibujados(e)
	x0, y0 := math.Min(a.X, b.X), math.Min(a.Y, b.Y)
	e.Limites = diagrams.Rect{X: x0, Y: y0, Ancho: math.Max(a.X+a.Ancho, b.X+b.Ancho) - x0, Alto: math.Max(a.Y+a.Alto, b.Y+b.Alto) - y0}
	return e
}
