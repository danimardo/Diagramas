package export

// Tarjetas de tabla y zonas de grupo (011 RF-042b): el aspecto que las tablas
// DBML tienen en pantalla (006 RF-054b), dibujado con las figuras del pintor.

import (
	"math"
	"slices"
	"strings"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting/svg"
)

// iconos copia los trazos Lucide (ISC) de frontend/src/design-system/icons/
// catalog.ts; una prueba comprueba que no difieren.
var iconos = map[string]string{
	"hash":              `<line x1="4" x2="20" y1="9" y2="9"/><line x1="4" x2="20" y1="15" y2="15"/><line x1="10" x2="8" y1="3" y2="21"/><line x1="16" x2="14" y1="3" y2="21"/>`,
	"type":              `<path d="M12 4v16"/><path d="M4 7V5a1 1 0 0 1 1-1h14a1 1 0 0 1 1 1v2"/><path d="M9 20h6"/>`,
	"clock":             `<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>`,
	"toggle-left":       `<circle cx="9" cy="12" r="3"/><rect width="20" height="14" x="2" y="5" rx="7"/>`,
	"list":              `<path d="M3 5h.01"/><path d="M3 12h.01"/><path d="M3 19h.01"/><path d="M8 5h13"/><path d="M8 12h13"/><path d="M8 19h13"/>`,
	"braces":            `<path d="M8 3H7a2 2 0 0 0-2 2v5a2 2 0 0 1-2 2 2 2 0 0 1 2 2v5c0 1.1.9 2 2 2h1"/><path d="M16 21h1a2 2 0 0 0 2-2v-5c0-1.1.9-2 2-2a2 2 0 0 1-2-2V5a2 2 0 0 0-2-2h-1"/>`,
	"binary":            `<rect x="14" y="14" width="4" height="6" rx="2"/><rect x="6" y="4" width="4" height="6" rx="2"/><path d="M6 20h4"/><path d="M14 10h4"/><path d="M6 14h2v6"/><path d="M14 4h2v6"/>`,
	"id-card":           `<path d="M13 19a4 4 0 00-8 0"/><path d="M16 10h2"/><path d="M16 14h2"/><circle cx="9" cy="12" r="3"/><rect x="2" y="5" width="20" height="14" rx="2"/>`,
	"circle-dashed":     `<path d="M10.1 2.182a10 10 0 0 1 3.8 0"/><path d="M13.9 21.818a10 10 0 0 1-3.8 0"/><path d="M17.609 3.721a10 10 0 0 1 2.69 2.7"/><path d="M2.182 13.9a10 10 0 0 1 0-3.8"/><path d="M20.279 17.609a10 10 0 0 1-2.7 2.69"/><path d="M21.818 10.1a10 10 0 0 1 0 3.8"/><path d="M3.721 6.391a10 10 0 0 1 2.7-2.69"/><path d="M6.391 20.279a10 10 0 0 1-2.69-2.7"/>`,
	"key-round":         `<path d="M2.586 17.414A2 2 0 0 0 2 18.828V21a1 1 0 0 0 1 1h3a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h1a1 1 0 0 0 1-1v-1a1 1 0 0 1 1-1h.172a2 2 0 0 0 1.414-.586l.814-.814a6.5 6.5 0 1 0-4-4z"/><circle cx="16.5" cy="7.5" r=".5" fill="currentColor"/>`,
	"link":              `<path d="M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71"/><path d="M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71"/>`,
	"fingerprint":       `<path d="M12 10a2 2 0 0 0-2 2c0 1.02-.1 2.51-.26 4"/><path d="M14 13.12c0 2.38 0 6.38-1 8.88"/><path d="M17.29 21.02c.12-.6.43-2.3.5-3.02"/><path d="M2 12a10 10 0 0 1 18-6"/><path d="M2 16h.01"/><path d="M21.8 16c.2-2 .131-5.354 0-6"/><path d="M5 19.5C5.5 18 6 15 6 12a6 6 0 0 1 .34-2"/><path d="M8.65 22c.21-.66.45-1.32.57-2"/><path d="M9 6.8a6 6 0 0 1 9 5.2v2"/>`,
	"zap":               `<path d="M15.914 4a1.5 1.5 0 00-2.474-1.561l-9 9A1.5 1.5 0 005.5 14h4.002a.5.5 0 01.471.666L8.086 20a1.5 1.5 0 002.475 1.56l9-9A1.5 1.5 0 0018.5 10h-3.997a.5.5 0 01-.472-.667z"/>`,
	"play":              `<path d="M5 5a2 2 0 0 1 3.008-1.728l11.997 6.998a2 2 0 0 1 .003 3.458l-12 7A2 2 0 0 1 5 19z"/>`,
	"square":            `<rect width="18" height="18" x="3" y="3" rx="2"/>`,
	"user-round":        `<circle cx="12" cy="8" r="5"/><path d="M20 21a8 8 0 0 0-16 0"/>`,
	"database":          `<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5V19A9 3 0 0 0 21 19V5"/><path d="M3 12A9 3 0 0 0 21 12"/>`,
	"inbox":             `<polyline points="22 12 16 12 14 15 10 15 8 12 2 12"/><path d="M5.45 5.11 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.45-6.89A2 2 0 0 0 16.76 4H7.24a2 2 0 0 0-1.79 1.11z"/>`,
	"box":               `<path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/>`,
	"shield":            `<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/>`,
	"refresh-cw":        `<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M8 16H3v5"/>`,
	"layers":            `<path d="M12.83 2.18a2 2 0 0 0-1.66 0L2.6 6.08a1 1 0 0 0 0 1.83l8.58 3.91a2 2 0 0 0 1.66 0l8.58-3.9a1 1 0 0 0 0-1.83z"/><path d="M2 12a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 12"/><path d="M2 17a1 1 0 0 0 .58.91l8.6 3.91a2 2 0 0 0 1.65 0l8.58-3.9A1 1 0 0 0 22 17"/>`,
	"mail-lleno":        `<path d="M2 9l10 6.5L22 9v10H2z" fill="currentColor"/><path d="M3 5h18l-9 6z" fill="currentColor"/>`,
	"table":             `<rect x="3" y="4" width="18" height="16" rx="1"/><path d="M3 9h18"/><path d="M3 15h18"/><path d="M9 9v11"/>`,
	"scroll-text":       `<path d="M5 3h12a2 2 0 0 1 2 2v16H7a2 2 0 0 1-2-2z"/><path d="M9 8h6"/><path d="M9 12h6"/><path d="M9 16h4"/>`,
	"bpmn-mensaje":      `<rect x="2" y="5" width="20" height="14"/><path d="M2 5l10 8 10-8"/>`,
	"bpmn-temporizador": `<circle cx="12" cy="12" r="10"/><path d="M12 5v7h5"/>`,
	"bpmn-error":        `<path d="M4 20l5-15 6 8 5-9-5 15-6-8z"/>`,
	"bpmn-senal":        `<path d="M12 3l10 17H2z"/>`,
	"bpmn-escalada":     `<path d="M12 3l8 18-8-7-8 7z"/>`,
	"bpmn-condicion":    `<rect x="4" y="3" width="16" height="18"/><path d="M7 8h10"/><path d="M7 12h10"/><path d="M7 16h10"/>`,
	"bpmn-enlace":       `<path d="M3 9h10V4l8 8-8 8v-5H3z"/>`,
	"bpmn-compensacion": `<path d="M12 6l-9 6 9 6z"/><path d="M21 6l-9 6 9 6z"/>`,
	"bpmn-terminar":     `<circle cx="12" cy="12" r="10" fill="currentColor"/>`,
	"bpmn-cancelacion":  `<path d="M5 3l7 7 7-7 2 2-7 7 7 7-2 2-7-7-7 7-2-2 7-7-7-7z"/>`,
	"mail":              `<path d="m22 7-8.991 5.727a2 2 0 0 1-2.009 0L2 7"/><rect x="2" y="4" width="20" height="16" rx="2"/>`,
	"settings":          `<path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915"/><circle cx="12" cy="12" r="3"/>`,
	"hand":              `<path d="M18 11V6a2 2 0 0 0-2-2a2 2 0 0 0-2 2"/><path d="M14 10V4a2 2 0 0 0-2-2a2 2 0 0 0-2 2v2"/><path d="M10 10.5V6a2 2 0 0 0-2-2a2 2 0 0 0-2 2v8"/><path d="M18 8a2 2 0 1 1 4 0v6a8 8 0 0 1-8 8h-2c-2.8 0-4.5-.86-5.99-2.34l-3.6-3.6a2 2 0 0 1 2.83-2.82L7 15"/>`,
}

var iconosLeidos sync.Map // nombre → []svg.Figura en un cuadro de 24

func figurasIcono(nombre string) ([]svg.Figura, error) {
	v, _ := iconosLeidos.Load(nombre)
	if f, ok := v.([]svg.Figura); ok {
		return f, nil
	}
	d, err := svg.Leer(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#000000" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">`+
		strings.ReplaceAll(iconos[nombre], "currentColor", "#000000")+`</svg>`, svg.TopesPorOmision)
	if err != nil {
		return nil, err
	}
	iconosLeidos.Store(nombre, d.Figuras)
	return d.Figuras, nil
}

// icono coloca el icono con la esquina en (x, y) y el lado dado, en un color.
func icono(nombre string, x, y, lado float64, c svg.Color) []svg.Figura {
	base, err := figurasIcono(nombre)
	if err != nil {
		return nil // los trazos son fijos y los cubre una prueba
	}
	out := Colocar(base, svg.Matriz{lado / 24, 0, 0, lado / 24, x, y})
	for k := range out {
		if out[k].Trazo != nil {
			out[k].Trazo = &c
		}
		if out[k].Relleno != nil {
			out[k].Relleno = &c
		}
	}
	return out
}

var iconoFamilia = map[string]struct {
	nombre    string
	categoria int // -1: el tono suave
}{
	"numero": {"hash", 0}, "texto": {"type", 1}, "fecha": {"clock", 4}, "logico": {"toggle-left", 2},
	"enumeracion": {"list", 6}, "json": {"braces", 5}, "binario": {"binary", 7}, "identificador": {"id-card", 3},
	"otro": {"circle-dashed", -1}, "metodo": {"play", 6},
}

func mezcla(c, fondo svg.Color, peso float64) svg.Color {
	m := func(a, b float64) float64 { return a*peso + b*(1-peso) }
	return svg.Color{R: m(c.R, fondo.R), G: m(c.G, fondo.G), B: m(c.B, fondo.B), A: 1}
}

// acento traduce el color que decide Go (006 RF-054e) al del tema.
func (t Tema) acento(color, oscuro string) svg.Color {
	if len(t.Categorias) == 8 {
		if n, ok := strings.CutPrefix(color, "cat-"); ok && len(n) == 1 && n[0] >= '0' && n[0] <= '7' {
			return t.Categorias[n[0]-'0']
		}
		if t.Nombre == "oscuro" && oscuro != "" {
			color = oscuro
		}
		if c, ok := ColorHex(color); ok {
			return c
		}
		return t.suave() // «neutro»: el texto secundario de la pantalla
	}
	return t.Borde // el tema monocromático
}

func (t Tema) categoria(i int) svg.Color {
	if i < 0 || i >= len(t.Categorias) {
		return t.Borde
	}
	return t.Categorias[i]
}

// redondeado es un rectángulo con las esquinas de arriba y de abajo de los
// radios dados.
func redondeado(g diagrams.Rect, arriba, abajo float64) []svg.Segmento {
	const k = 0.5523 // aproximación cúbica de un cuarto de círculo
	p := func(x, y float64) svg.Punto { return svg.Punto{X: x, Y: y} }
	x0, y0, x1, y1 := g.X, g.Y, g.X+g.Ancho, g.Y+g.Alto
	mover := func(x, y float64) svg.Segmento { return svg.Segmento{Orden: svg.Mover, Puntos: [3]svg.Punto{p(x, y)}} }
	linea := func(x, y float64) svg.Segmento { return svg.Segmento{Orden: svg.Linea, Puntos: [3]svg.Punto{p(x, y)}} }
	curva := func(a, b, c svg.Punto) svg.Segmento {
		return svg.Segmento{Orden: svg.Cubica, Puntos: [3]svg.Punto{a, b, c}}
	}
	a, b := arriba, abajo
	return []svg.Segmento{
		mover(x0+a, y0),
		linea(x1-a, y0),
		curva(p(x1-a+a*k, y0), p(x1, y0+a-a*k), p(x1, y0+a)),
		linea(x1, y1-b),
		curva(p(x1, y1-b+b*k), p(x1-b+b*k, y1), p(x1-b, y1)),
		linea(x0+b, y1),
		curva(p(x0+b-b*k, y1), p(x0, y1-b+b*k), p(x0, y1-b)),
		linea(x0, y0+a),
		curva(p(x0, y0+a-a*k), p(x0+a-a*k, y0), p(x0+a, y0)),
		{Orden: svg.Cerrar},
	}
}

// abreviar recorta con puntos suspensivos lo que no cabe en el ancho.
func abreviar(s, familia string, negrita bool, tam, ancho float64) (string, float64) {
	f, _, err := ElegirFuente(familia, negrita, false)
	if err != nil {
		return s, 0
	}
	if w := f.Ancho(s, tam); w <= ancho {
		return s, w
	}
	r := []rune(s)
	n, _ := cortar(f, r, tam, ancho)
	s = string(r[:n]) + "…"
	return s, f.Ancho(s, tam)
}

// cortar busca cuántos caracteres caben con los puntos suspensivos.
func cortar(f *Fuente, r []rune, tam, ancho float64) (int, bool) {
	lo, hi := 0, len(r)
	for lo < hi {
		m := (lo + hi + 1) / 2
		if f.Ancho(string(r[:m])+"…", tam) <= ancho {
			lo = m
		} else {
			hi = m - 1
		}
	}
	return lo, lo < len(r)
}

const (
	radioTarjeta = 6.0
	altoCab      = 32.0
	tamNombre    = 13.0
	tamTipo      = 12.0
	ladoIcono    = 12.0
)

func texto(s string, x, y, tam float64, negrita bool, a svg.Anclaje, c svg.Color) svg.Figura {
	return svg.Figura{Texto: &svg.Texto{Cadena: s, X: x, Y: y, Matriz: svg.Identidad, Tamano: tam, Familia: "Inter", Negrita: negrita, Anclaje: a, Relleno: &c}}
}

func caja(t []svg.Segmento, relleno, trazo *svg.Color) svg.Figura {
	f := svg.Figura{Trazado: t, Relleno: relleno, Trazo: trazo, Extremo: "butt", Union: "miter"}
	if trazo != nil {
		f.Grosor = 1
	}
	return f
}

// zona es el fondo de un TableGroup: tinte suave, borde y nombre de su color.
func zona(el diagrams.Elemento, t Tema, e EstiloNodo) []svg.Figura {
	fondo := svg.Color{R: 1, G: 1, B: 1, A: 1}
	if t.Fondo != nil {
		fondo = *t.Fondo
	}
	c := t.acento(el.Color, el.ColorOscuro)
	if propio, ok := t.valor(e.Acento); ok {
		c = propio
	}
	relleno, borde := mezcla(c, fondo, 0.07), mezcla(c, fondo, 0.45)
	g := el.Geometria
	if v, ok := t.valor(e.Relleno); ok {
		relleno = v
	}
	nombre, _ := abreviar(el.Etiqueta, "Inter", true, tamNombre, g.Ancho-36)
	out := []svg.Figura{caja(redondeado(g, radioTarjeta, radioTarjeta), &relleno, &borde)}
	out = append(out, icono("layers", g.X+10, g.Y+10, ladoIcono, c)...)
	return append(out, texto(nombre, g.X+28, g.Y+20, tamNombre, true, svg.Inicio, c))
}

// tarjeta es una tabla: cabecera tintada con borde superior de color y nombre
// centrado, y una fila por campo con icono de familia, nombre, marcas y tipo.
func tarjeta(el diagrams.Elemento, campos []diagrams.Elemento, t Tema, e EstiloNodo) []svg.Figura {
	return marco(el, t, e, "", func(estilo Tema, separador svg.Color) (out []svg.Figura) {
		for _, k := range campos {
			if cabe(k.Geometria, el.Geometria) {
				out = append(out, fila(k, estilo, separador)...)
			}
		}
		return out
	})
}

// enumeracion es una tarjeta con icono de lista y un valor por fila (006
// RF-054g).
func enumeracion(el diagrams.Elemento, valores []diagrams.Elemento, t Tema, e EstiloNodo) []svg.Figura {
	return marco(el, t, e, "list", func(estilo Tema, separador svg.Color) (out []svg.Figura) {
		for _, v := range valores {
			g := v.Geometria
			if !cabe(g, el.Geometria) {
				continue
			}
			nombre, _ := abreviar(v.Etiqueta, "Inter", false, tamNombre, g.Ancho-16)
			out = append(out, caja(rectangulo(diagrams.Rect{X: g.X, Y: g.Y, Ancho: g.Ancho, Alto: 1}), &separador, nil),
				texto(nombre, g.X+9, g.Y+g.Alto/2+4, tamNombre, false, svg.Inicio, estilo.Texto))
		}
		return out
	})
}

// cabe: la pantalla recorta lo que no entra en la tarjeta.
func cabe(fila, tarjeta diagrams.Rect) bool { return fila.Y+fila.Alto <= tarjeta.Y+tarjeta.Alto+0.5 }

// marco es la tarjeta sin sus filas: fondo, cabecera, banda de color, nombre
// (con su icono) y borde.
func marco(el diagrams.Elemento, t Tema, e EstiloNodo, simbolo string, filas func(Tema, svg.Color) []svg.Figura) []svg.Figura {
	g := el.Geometria
	e = efectivo(el, t, e)
	altoCabecera := altoCab
	if el.Estereotipo != "" {
		altoCabecera += 12
	}
	acento := t.acento(el.Color, el.ColorOscuro)
	if c, ok := t.valor(e.Acento); ok {
		acento = c
	}
	if c, ok := t.valor(e.Relleno); ok {
		t.Relleno = c
	}
	if c, ok := t.valor(e.Borde); ok {
		t.Borde = c
	}
	if c, ok := t.tinta(e); ok {
		t.Texto, t.Tinta = c, &c
	}
	if c, ok := t.valor(e.Texto); ok {
		t.Texto = c
		if el.Declarado != nil && e.Texto == el.Declarado.Texto {
			t.Tinta = &c
		}
	}
	relleno, borde, tinta := t.Relleno, t.Borde, t.Texto
	cabecera := mezcla(acento, relleno, 0.15)
	if c, ok := t.valor(e.Cabecera); ok {
		cabecera = c
	}
	separador := mezcla(borde, relleno, 0.55) // --border-subtle
	cab := diagrams.Rect{X: g.X, Y: g.Y, Ancho: g.Ancho, Alto: math.Min(altoCabecera, g.Alto)}
	abajo := 0.0
	if g.Alto <= altoCabecera {
		abajo = radioTarjeta
	}
	out := []svg.Figura{
		caja(redondeado(g, radioTarjeta, radioTarjeta), &relleno, nil),
		caja(redondeado(cab, radioTarjeta, abajo), &cabecera, nil),
		caja(redondeado(diagrams.Rect{X: g.X, Y: g.Y, Ancho: g.Ancho, Alto: 3}, 1.5, 0), &acento, nil),
	}
	hueco := 0.0 // lo que ocupa el icono de la cabecera
	if simbolo != "" {
		hueco = ladoIcono + 8
	}
	nombre, ancho := abreviar(el.Etiqueta, "Inter", true, tamNombre, g.Ancho-16-hueco)
	if simbolo != "" {
		out = append(out, icono(simbolo, g.X+(g.Ancho-ancho-hueco)/2, g.Y+16-ladoIcono/2, ladoIcono, acento)...)
	}
	base := g.Y + 21
	if el.Estereotipo != "" {
		s, _ := abreviar(el.Estereotipo, "Inter", false, tamTipo, g.Ancho-16)
		rotulo := texto(s, g.X+g.Ancho/2, g.Y+17, tamTipo, false, svg.Medio, t.suave())
		rotulo.Texto.Cursiva = true
		out = append(out, rotulo)
		base += 12
	}
	out = append(out, texto(nombre, g.X+g.Ancho/2+hueco/2, base, tamNombre, true, svg.Medio, tinta))
	out = append(out, filas(t, separador)...)
	return append(out, caja(redondeado(g, radioTarjeta, radioTarjeta), nil, &borde))
}

func fila(el diagrams.Elemento, t Tema, separador svg.Color) []svg.Figura {
	g, c := el.Geometria, *el.Campo
	y := g.Y + g.Alto/2
	f, ok := iconoFamilia[c.Familia]
	if !ok {
		f = iconoFamilia["otro"]
	}
	tono := t.categoria(f.categoria)
	if f.categoria < 0 {
		tono = t.suave()
	}
	if t.Tinta != nil {
		tono = *t.Tinta
	}
	fondoIcono := mezcla(tono, t.Relleno, 0.13)
	out := []svg.Figura{
		caja(rectangulo(diagrams.Rect{X: g.X, Y: g.Y, Ancho: g.Ancho, Alto: 1}), &separador, nil),
		caja(redondeado(diagrams.Rect{X: g.X + 9, Y: y - 7, Ancho: 14, Alto: 14}, 3, 3), &fondoIcono, nil),
	}
	out = append(out, icono(f.nombre, g.X+10, y-ladoIcono/2, ladoIcono, tono)...)

	fin := g.X + g.Ancho - 9
	if c.Tipo != "" {
		tipo := c.Tipo
		nulo := ""
		if c.Nulable {
			nulo = "?"
		}
		s, _ := abreviar(tipo, "Inter", false, tamTipo, g.Ancho*0.45)
		s += nulo
		fte, _, err := ElegirFuente("Inter", false, false)
		if err == nil {
			out = append(out, texto(s, fin, y+4, tamTipo, false, svg.Fin, t.suave()))
			fin -= fte.Ancho(s, tamTipo) + 8
		}
	}
	marcas := []struct {
		si     bool
		nombre string
		color  svg.Color
	}{{c.PK, "key-round", t.Clave}, {c.FK, "link", t.categoria(0)}, {c.Unico, "fingerprint", t.categoria(4)}, {c.Indice, "zap", t.categoria(6)}}
	for _, m := range slices.Backward(marcas) {
		if m.si {
			if t.Tinta != nil {
				m.color = *t.Tinta
			}
			out = append(out, icono(m.nombre, fin-ladoIcono, y-ladoIcono/2, ladoIcono, m.color)...)
			fin -= ladoIcono + 4
		}
	}
	x := g.X + 31
	if c.Visibilidad != "" {
		s := c.Visibilidad
		if s == "-" {
			s = "−"
		}
		out = append(out, texto(s, x, y+4, tamNombre, false, svg.Inicio, t.suave()))
		x += 12
	}
	nombre, ancho := abreviar(el.Etiqueta, "Inter", c.PK, tamNombre, math.Max(fin-x-4, 0))
	rotulo := texto(nombre, x, y+4, tamNombre, c.PK, svg.Inicio, t.Texto)
	rotulo.Texto.Cursiva = c.Abstracto
	out = append(out, rotulo)
	if c.Estatico {
		linea := t.Texto
		out = append(out, caja(rectangulo(diagrams.Rect{X: x, Y: y + 6, Ancho: ancho, Alto: 1}), &linea, nil))
	}
	// El comentario, si queda sitio.
	if libre := fin - x - ancho - 12; c.Extra != "" && libre > 24 {
		extra, _ := abreviar(c.Extra, "Inter", false, tamTipo, libre)
		comentario := texto(extra, x+ancho+8, y+4, tamTipo, false, svg.Inicio, t.suave())
		comentario.Texto.Cursiva = true
		out = append(out, comentario)
	}
	return out
}

// suave es el tono del tipo de un campo.
func (t Tema) suave() svg.Color {
	if t.Tinta != nil {
		return *t.Tinta
	}
	return mezcla(t.Texto, t.Relleno, 0.75)
}
