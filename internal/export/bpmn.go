package export

// Símbolos, bandas y rótulos de BPMN (008 RF-113c a e; 011 RF-042e): lo mismo
// que dibuja el lienzo (frontend/src/features/lienzo/NodoBpmn.svelte y
// bpmn-simbolos.ts).

import (
	"math"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting/svg"
)

const (
	anchoBanda = 30.0
	radioTarea = 9.0
	tamBPMN    = 12.0
	altoLinea  = 14.0
)

// esBPMN: los contenedores de un proceso no existen en los demás lenguajes.
func esBPMN(e diagrams.Escena) bool {
	return slices.ContainsFunc(e.Elementos, func(x diagrams.Elemento) bool {
		return x.Forma == "" && (x.Tipo == "proceso" || x.Tipo == "participante")
	})
}

// contenedorBPMNDe: se dibuja detrás de las relaciones. Un subproceso plegado
// es una actividad más.
func contenedorBPMNDe(x diagrams.Elemento) bool {
	return x.Tipo == "grupo" || (contenedorBPMN[x.Tipo] && x.Marcador != "plegado")
}

// coloresBPMN son el acento, el relleno, el borde y la tinta de un elemento.
type coloresBPMN struct {
	acento, relleno, borde, tinta, icono svg.Color
	grosor                               float64
	conColor                             bool
}

func coloresDe(el diagrams.Elemento, t Tema, e EstiloNodo) coloresBPMN {
	c := coloresBPMN{acento: t.Linea, relleno: t.Relleno, borde: t.Linea, tinta: t.Texto, grosor: 1.25}
	if el.Color != "" {
		c.acento, c.conColor = t.acento(el.Color, el.ColorOscuro), true
		if propio, ok := t.valor(e.Acento); ok {
			c.acento = propio
		}
		c.relleno, c.borde = t.tintado(c.acento, t.Relleno, 0.13), c.acento
	}
	c.icono = c.borde
	if v, ok := t.valor(e.Relleno); ok {
		c.relleno = v
	}
	if v, ok := t.valor(e.Borde); ok {
		c.borde, c.acento = v, v
	}
	if v, ok := t.tinta(e); ok {
		c.tinta, c.icono = v, v
	}
	if v, ok := t.valor(e.Texto); ok {
		c.tinta = v
	}
	if e.Grosor > 0 {
		c.grosor = e.Grosor
	}
	return c
}

// partir reparte un texto en líneas que caben en el ancho; solo abrevia la
// última cuando no hay más líneas.
func partir(s string, negrita bool, tam, ancho float64, maximo int) []string {
	f, _, err := ElegirFuente("Inter", negrita, false)
	if err != nil || s == "" || maximo < 1 {
		return nil
	}
	var lineas []string
	linea := ""
	for p := range strings.FieldsSeq(s) {
		junto := strings.TrimSpace(linea + " " + p)
		if f.Ancho(junto, tam) <= ancho {
			linea = junto
			continue
		}
		if linea != "" {
			lineas = append(lineas, linea)
		}
		// Una palabra más ancha que la línea se corta.
		r := []rune(p)
		for len(r) > 1 && f.Ancho(string(r), tam) > ancho {
			n := len(r) - 1
			for n > 1 && f.Ancho(string(r[:n]), tam) > ancho {
				n--
			}
			lineas = append(lineas, string(r[:n]))
			r = r[n:]
		}
		linea = string(r)
	}
	if linea != "" {
		lineas = append(lineas, linea)
	}
	if len(lineas) > maximo {
		resto := strings.Join(lineas[maximo-1:], " ")
		ultima, _ := abreviar(resto, "Inter", negrita, tam, ancho)
		lineas = append(lineas[:maximo-1], ultima)
	}
	return lineas
}

// sinCortar ensancha un rótulo suelto hasta su palabra más larga: fuera de
// una forma no hay borde que respetar.
func sinCortar(s string, ancho float64) float64 {
	f, _, err := ElegirFuente("Inter", false, false)
	if err != nil {
		return ancho
	}
	for p := range strings.FieldsSeq(s) {
		ancho = math.Max(ancho, f.Ancho(p, tamBPMN))
	}
	return ancho
}

// bloque escribe las líneas desde arriba, ancladas en x.
func bloque(lineas []string, x, arriba float64, a svg.Anclaje, negrita bool, c svg.Color) []svg.Figura {
	out := make([]svg.Figura, 0, len(lineas))
	for i, l := range lineas {
		out = append(out, texto(l, x, arriba+altoLinea*float64(i)+11, tamBPMN, negrita, a, c))
	}
	return out
}

// rotuloFuera es el nombre escrito en su caja, junto al símbolo.
func rotuloFuera(s string, r, g diagrams.Rect, c svg.Color) []svg.Figura {
	x, a := r.X+r.Ancho/2, svg.Medio
	switch {
	case r.X >= g.X+g.Ancho:
		x, a = r.X, svg.Inicio
	case r.X+r.Ancho <= g.X:
		x, a = r.X+r.Ancho, svg.Fin
	}
	return bloque(partir(s, false, tamBPMN, sinCortar(s, math.Max(r.Ancho, 24)), 6), x, r.Y, a, false, c)
}

// banda es el nombre de un participante, un carril o un proceso: girado en la
// franja izquierda o, si es vertical, en la de arriba.
func banda(el diagrams.Elemento, t Tema, e EstiloNodo) []svg.Figura {
	g := el.Geometria
	c := coloresDe(el, t, e)
	borde := t.Borde
	if v, ok := t.valor(e.Borde); ok {
		borde = v
	}
	fondo := caja(rectangulo(g), nil, &borde)
	if c.conColor && len(t.Categorias) == 8 {
		velo := mezcla(c.acento, t.lienzo(), 0.06)
		fondo.Relleno = &velo
	}
	if v, ok := t.valor(e.Relleno); ok {
		fondo.Relleno = &v
	}
	out := []svg.Figura{fondo}
	if el.Tipo == "proceso" && el.Etiqueta == "" {
		return out
	}
	franja := diagrams.Rect{X: g.X, Y: g.Y, Ancho: math.Min(anchoBanda, g.Ancho), Alto: g.Alto}
	largo := g.Alto
	if el.Vertical {
		franja.Ancho, franja.Alto, largo = g.Ancho, math.Min(anchoBanda, g.Alto), g.Ancho
	}
	tinte := mezcla(t.Borde, t.Relleno, 0.3)
	if c.conColor {
		tinte = t.tintado(c.acento, t.Relleno, 0.18)
	} else if len(t.Categorias) != 8 {
		tinte = t.Relleno
	}
	out = append(out, caja(rectangulo(franja), &tinte, &borde))
	lineas := partir(el.Etiqueta, true, tamBPMN, math.Max(largo-8, 0), 2)
	cx, cy := franja.X+franja.Ancho/2, franja.Y+franja.Alto/2
	for i, l := range lineas {
		desplazada := altoLinea * (float64(i) - float64(len(lineas)-1)/2)
		f := texto(l, cx, cy+desplazada+4, tamBPMN, true, svg.Medio, c.tinta)
		if !el.Vertical {
			f.Texto.X, f.Texto.Y = 0, 0
			f.Texto.Matriz = svg.Matriz{0, -1, 1, 0, cx + desplazada + 4, cy}
		}
		out = append(out, f)
	}
	return out
}

func contenedorDibujado(el diagrams.Elemento, t Tema, e EstiloNodo) []svg.Figura {
	g := el.Geometria
	c := coloresDe(el, t, e)
	switch el.Tipo {
	case "grupo":
		f := caja(redondeado(g, radioTarea, radioTarea), nil, &c.borde)
		f.Discontinuo = []float64{10, 3, 2, 3}
		return []svg.Figura{f}
	case "subproceso":
		f := caja(redondeado(g, radioTarea, radioTarea), nil, &c.borde)
		if c.conColor && len(t.Categorias) == 8 {
			velo := mezcla(c.acento, t.lienzo(), 0.07)
			f.Relleno = &velo
		}
		f.Grosor = c.grosor
		lineas := partir(el.Etiqueta, true, tamBPMN, math.Max(g.Ancho-12, 0), 1)
		return append([]svg.Figura{f}, bloque(lineas, g.X+g.Ancho/2, g.Y+5, svg.Medio, true, c.tinta)...)
	}
	return banda(el, t, e)
}

// marcasCompuerta, en un cuadro de 100 × 100 (bpmn-simbolos.ts).
var marcasCompuerta = map[string][][]float64{
	"compuerta-exclusiva": {{35, 35, 65, 65}, {65, 35, 35, 65}},
	"compuerta-paralela":  {{50, 26, 50, 74}, {26, 50, 74, 50}},
	"compuerta-compleja":  {{50, 26, 50, 74}, {26, 50, 74, 50}, {33, 33, 67, 67}, {67, 33, 33, 67}},
}

var pentagono = []float64{50, 36, 63.3, 45.7, 58.2, 61.3, 41.8, 61.3, 36.7, 45.7}

func en(g diagrams.Rect, x, y float64) svg.Punto {
	return svg.Punto{X: g.X + g.Ancho*x/100, Y: g.Y + g.Alto*y/100}
}

func circuloEn(g diagrams.Rect, margen float64) []svg.Segmento {
	return elipse(diagrams.Rect{X: g.X + margen, Y: g.Y + margen, Ancho: math.Max(g.Ancho-2*margen, 0), Alto: math.Max(g.Alto-2*margen, 0)})
}

func marcadorDeEvento(el diagrams.Elemento, c coloresBPMN) []svg.Figura {
	g := el.Geometria
	nombre := "bpmn-" + el.Marcador
	if _, ok := iconos[nombre]; !ok {
		return nil
	}
	lado := math.Min(g.Ancho, g.Alto) * 0.55
	x, y := g.X+(g.Ancho-lado)/2, g.Y+(g.Alto-lado)/2
	out := icono(nombre, x, y, lado, c.icono)
	for i := range out {
		out[i].Grosor = 1.2
	}
	if !el.Lanza {
		return out
	}
	// Lo que se lanza va relleno; el sobre conserva su solapa.
	for i := range out {
		out[i].Relleno = &c.icono
	}
	if el.Marcador == "mensaje" {
		solapa := caja(ruta(svg.Punto{X: x + lado*2/24, Y: y + lado*5/24}, svg.Punto{X: x + lado/2, Y: y + lado*13/24}, svg.Punto{X: x + lado*22/24, Y: y + lado*5/24}), nil, &c.relleno)
		out = append(out, solapa)
	}
	return out
}

// simboloBPMN dibuja un evento, una compuerta, una actividad o un artefacto.
func simboloBPMN(el diagrams.Elemento, t Tema, e EstiloNodo) []svg.Figura {
	g := el.Geometria
	c := coloresDe(el, t, e)
	forma := func(s []svg.Segmento, grosor float64) svg.Figura {
		f := caja(s, &c.relleno, &c.borde)
		f.Grosor = grosor
		return f
	}
	linea := func(s []svg.Segmento, grosor float64) svg.Figura {
		f := caja(s, nil, &c.borde)
		f.Grosor, f.Extremo = grosor, "round"
		return f
	}
	switch {
	case strings.HasPrefix(el.Tipo, "evento-"):
		var out []svg.Figura
		switch el.Tipo {
		case "evento-inicio":
			out = []svg.Figura{forma(elipse(g), 1.5)}
		case "evento-fin":
			out = []svg.Figura{forma(elipse(g), 3.4)}
		default:
			out = []svg.Figura{forma(elipse(g), 1.2), linea(circuloEn(g, 3), 1.2)}
		}
		return append(out, marcadorDeEvento(el, c)...)
	case strings.HasPrefix(el.Tipo, "compuerta-"):
		out := []svg.Figura{forma(cerrada(en(g, 50, 0), en(g, 100, 50), en(g, 50, 100), en(g, 0, 50)), c.grosor)}
		for _, m := range marcasCompuerta[el.Tipo] {
			out = append(out, linea(ruta(en(g, m[0], m[1]), en(g, m[2], m[3])), 2.6))
		}
		dentro := func(r float64) []svg.Segmento {
			return elipse(diagrams.Rect{X: g.X + g.Ancho*(50-r)/100, Y: g.Y + g.Alto*(50-r)/100, Ancho: g.Ancho * r / 50, Alto: g.Alto * r / 50})
		}
		switch el.Tipo {
		case "compuerta-inclusiva":
			out = append(out, linea(dentro(22), 3))
		case "compuerta-eventos":
			var pts []svg.Punto
			for i := 0; i+1 < len(pentagono); i += 2 {
				pts = append(pts, en(g, pentagono[i], pentagono[i+1]))
			}
			out = append(out, linea(dentro(27), 1), linea(dentro(21), 1), linea(cerrada(pts...), 1.2))
		}
		return out
	case el.Tipo == "objeto-datos":
		p := func(x, y float64) svg.Punto { return svg.Punto{X: g.X + x, Y: g.Y + y} }
		d := math.Min(g.Ancho, g.Alto) * 0.3
		return []svg.Figura{
			forma(cerrada(p(0, 0), p(g.Ancho-d, 0), p(g.Ancho, d), p(g.Ancho, g.Alto), p(0, g.Alto)), c.grosor),
			linea(ruta(p(g.Ancho-d, 0), p(g.Ancho-d, d), p(g.Ancho, d)), c.grosor),
		}
	case el.Tipo == "almacen-datos":
		var out []svg.Figura
		for i, s := range contorno(diagrams.FormaCilindro, g) {
			if i == 0 {
				out = append(out, forma(s, c.grosor))
			} else {
				out = append(out, linea(s, c.grosor))
			}
		}
		return out
	case el.Tipo == "anotacion":
		lineas := partir(el.Etiqueta, false, tamBPMN, math.Max(g.Ancho-12, 0), max(int((g.Alto-4)/altoLinea), 1))
		corchete := linea(ruta(svg.Punto{X: g.X + 10, Y: g.Y}, svg.Punto{X: g.X, Y: g.Y}, svg.Punto{X: g.X, Y: g.Y + g.Alto}, svg.Punto{X: g.X + 10, Y: g.Y + g.Alto}), c.grosor)
		return append([]svg.Figura{corchete}, bloque(lineas, g.X+8, g.Y+(g.Alto-altoLinea*float64(len(lineas)))/2, svg.Inicio, false, c.tinta)...)
	}
	grosor := c.grosor
	if el.Tipo == "actividad-llamada" {
		grosor = 3
	}
	out := []svg.Figura{forma(redondeado(g, radioTarea, radioTarea), grosor)}
	if _, ok := iconos[el.Icono]; ok {
		out = append(out, icono(el.Icono, g.X+7, g.Y+7, 13, c.icono)...)
	}
	pie := 0.0
	if el.Marcador == "plegado" {
		pie = 14
		x, y := g.X+g.Ancho/2, g.Y+g.Alto-15
		out = append(out,
			linea(rectangulo(diagrams.Rect{X: x - 6, Y: y, Ancho: 12, Alto: 12}), 1),
			linea(ruta(svg.Punto{X: x - 4, Y: y + 6}, svg.Punto{X: x + 4, Y: y + 6}), 1),
			linea(ruta(svg.Punto{X: x, Y: y + 2}, svg.Punto{X: x, Y: y + 10}), 1))
	}
	alto := g.Alto - pie
	lineas := partir(el.Etiqueta, false, tamBPMN, math.Max(g.Ancho-12, 0), max(int((alto-6)/altoLinea), 1))
	texto := altoLinea * float64(len(lineas))
	arriba := (alto - texto) / 2
	// El texto baja para no pisar el icono si queda sitio.
	if el.Icono != "" && arriba < 20 {
		arriba = math.Max(arriba, math.Min(20, alto-texto-2))
	}
	return append(out, bloque(lineas, g.X+g.Ancho/2, g.Y+arriba, svg.Medio, false, c.tinta)...)
}

// dibujoBPMN: contenedores, flujos, símbolos y, encima, los rótulos.
func dibujoBPMN(e diagrams.Escena, tema Tema, estilos map[diagrams.ID]EstiloNodo) []svg.Figura {
	var figs, simbolos, rotulos []svg.Figura
	for _, el := range e.Elementos {
		est := estilos[el.ID]
		if contenedorBPMNDe(el) {
			figs = append(figs, contenedorDibujado(el, tema, est)...)
			continue
		}
		simbolos = append(simbolos, simboloBPMN(el, tema, est)...)
		if el.Rotulo != nil {
			tinta := tema.Texto
			if v, ok := tema.valor(est.Texto); ok {
				tinta = v
			}
			rotulos = append(rotulos, rotuloFuera(el.Etiqueta, *el.Rotulo, el.Geometria, tinta)...)
		}
	}
	nodos, cajas := nodosDe(e), cajasDe(e)
	sep := separaciones(e, nodos, cajas)
	for _, r := range e.Relaciones {
		segs, centro, ok := trazadoDe(r, nodos, cajas, sep)
		if !ok {
			continue
		}
		c := tema.Linea
		figs = append(figs, svg.Figura{Trazado: segs, Trazo: &c, Grosor: GrosorRelacion, Extremo: "butt", Union: "round", Discontinuo: trazoDeRelacion(r, false)})
		deInicio, inicio, deFin, fin := extremos(segs)
		figs = append(figs, puntaDeGrafo(r.PuntaOrigen, deInicio, inicio, c, tema.lienzo())...)
		figs = append(figs, puntaDeGrafo(r.PuntaDestino, deFin, fin, c, tema.lienzo())...)
		s := textoDeRelacion(r)
		if s == "" {
			continue
		}
		if x := r.Rotulo; x != nil {
			lineas := partir(s, false, tamBPMN, sinCortar(s, math.Max(x.Ancho, 40)), 4)
			rotulos = append(rotulos, bloque(lineas, x.X+x.Ancho/2, x.Y, svg.Medio, false, tema.Texto)...)
		} else {
			rotulos = append(rotulos, rotulo(s, centro, tema)...)
		}
	}
	return append(append(figs, simbolos...), rotulos...)
}
