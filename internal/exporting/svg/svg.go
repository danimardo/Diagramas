// Package svg lee un subconjunto de SVG y lo convierte en figuras planas
// (trazados absolutos y textos con su matriz) para pintarlas en PDF y PNG
// (011 T029, R2-29). Pensado para el SVG determinista de Mermaid (009):
// trazados, formas básicas, texto, transformaciones, propiedades
// personalizadas de CSS con var(), color-mix() y color(from …). Usa la
// revisión XML de 008 (sin DTD ni entidades, con topes). No resuelve
// recursos externos ni ejecuta nada: lo que no admite lo omite con aviso.
package svg

import (
	"errors"
	"maps"
	"math"
	"strconv"
	"strings"

	"diagramas/internal/validation"
	"diagramas/internal/xmlsafe"
)

const espacioSVG = "http://www.w3.org/2000/svg"

// Códigos estables.
const (
	// CodigoNoValido: el documento no es un SVG legible. Parámetro motivo.
	CodigoNoValido = "SVG-NO-VALIDO"
)

// Avisos: construcciones omitidas o aproximadas, sin contenido del usuario.
const (
	AvisoElemento   = "elemento-no-admitido"
	AvisoFiltro     = "filtro"
	AvisoGradiente  = "gradiente"
	AvisoColor      = "color-no-resuelto"
	AvisoUnidad     = "unidad-no-admitida"
	AvisoTrazado    = "trazado-no-valido"
	AvisoTransform  = "transformacion-no-valida"
	AvisoExterno    = "recurso-externo"
	AvisoEstiloCSS  = "hoja-de-estilo"
	AvisoVarProfund = "var-profundidad"
)

// Topes de lectura: los de la revisión XML y un máximo de figuras.
type Topes struct {
	XML       xmlsafe.Topes
	Figuras   int
	Segmentos int
}

// TopesPorOmision: VAL-003 para el XML; 25 000 figuras y 2 millones de
// segmentos.
var TopesPorOmision = Topes{XML: xmlsafe.TopesPorOmision, Figuras: 25000, Segmentos: 2_000_000}

// Color RGBA sin premultiplicar, canales de 0 a 1.
type Color struct{ R, G, B, A float64 }

// Punto en el espacio del dibujo (origen arriba a la izquierda, unidades
// de usuario del viewBox).
type Punto struct{ X, Y float64 }

// Orden de un segmento.
type Orden byte

// Órdenes: mover, línea, cúbica y cierre.
const (
	Mover  Orden = 'M'
	Linea  Orden = 'L'
	Cubica Orden = 'C'
	Cerrar Orden = 'Z'
)

// Segmento de un trazado absoluto. Una cúbica usa los tres puntos; mover y
// línea, el primero; cerrar, ninguno.
type Segmento struct {
	Orden  Orden
	Puntos [3]Punto
}

// Matriz afín [a b c d e f]: x' = a·x + c·y + e; y' = b·x + d·y + f.
type Matriz [6]float64

// Identidad.
var Identidad = Matriz{1, 0, 0, 1, 0, 0}

// Por compone m·n (n se aplica primero).
func (m Matriz) Por(n Matriz) Matriz {
	return Matriz{
		m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1],
		m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3],
		m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5],
	}
}

// Aplicar transforma un punto.
func (m Matriz) Aplicar(p Punto) Punto {
	return Punto{m[0]*p.X + m[2]*p.Y + m[4], m[1]*p.X + m[3]*p.Y + m[5]}
}

func (m Matriz) escala() float64 { return math.Sqrt(math.Abs(m[0]*m[3] - m[1]*m[2])) }

// Anclaje horizontal del texto.
type Anclaje string

// Anclajes.
const (
	Inicio Anclaje = "start"
	Medio  Anclaje = "middle"
	Fin    Anclaje = "end"
)

// Texto de una figura. X e Y están en el sistema local; Matriz lleva al
// del dibujo (los textos girados conservan su giro).
type Texto struct {
	Cadena    string
	X, Y      float64
	Matriz    Matriz
	Tamano    float64
	Familia   string
	Negrita   bool
	Cursiva   bool
	Anclaje   Anclaje
	LineaBase string
	Relleno   *Color
}

// Figura: un trazado con relleno y trazo, o un texto.
type Figura struct {
	Trazado     []Segmento
	Relleno     *Color
	Trazo       *Color
	Grosor      float64
	Discontinuo []float64
	Extremo     string
	Union       string
	Texto       *Texto
}

// Dibujo leído.
type Dibujo struct {
	Ancho, Alto float64
	Figuras     []Figura
	// Avisos sin repetir, en orden de aparición.
	Avisos []string
}

func noValido(motivo string) error {
	return validation.Nuevo(CodigoNoValido, map[string]string{"motivo": motivo})
}

// estado heredado por los elementos.
type estado struct {
	props    map[string]string // propiedades personalizadas (--x)
	fill     string
	stroke   string
	grosor   string
	fillOp   float64
	strokeOp float64
	opacidad float64 // producto de las opacidades de los antecesores
	fuente   string
	tamano   string
	peso     string
	estilo   string
	anclaje  string
	base     string
	color    string
	guiones  string
	extremo  string
	union    string
	matriz   Matriz
}

type lector struct {
	doc       *xmlsafe.Documento
	hijos     [][]int
	topes     Topes
	dibujo    *Dibujo
	vistos    map[string]bool
	segmentos int
	err       error
}

func (l *lector) aviso(a string) {
	if !l.vistos[a] {
		l.vistos[a] = true
		l.dibujo.Avisos = append(l.dibujo.Avisos, a)
	}
}

// Leer convierte el SVG en figuras.
func Leer(fuente string, t Topes) (*Dibujo, error) {
	doc, err := xmlsafe.Revisar(fuente, t.XML)
	if err != nil {
		var motivo = "xml"
		if e, ok := errors.AsType[*xmlsafe.Error](err); ok {
			motivo = string(e.Motivo)
		}
		return nil, noValido(motivo)
	}
	if len(doc.Nodos) == 0 || doc.Nodos[0].Local != "svg" || doc.Nodos[0].Espacio != espacioSVG {
		return nil, noValido("raiz")
	}
	l := &lector{doc: doc, topes: t, dibujo: &Dibujo{}, vistos: map[string]bool{}, hijos: make([][]int, len(doc.Nodos))}
	for i, n := range doc.Nodos {
		if n.Padre >= 0 {
			l.hijos[n.Padre] = append(l.hijos[n.Padre], i)
		}
	}
	raiz := &doc.Nodos[0]
	ini := estado{props: map[string]string{}, fill: "black", stroke: "none", grosor: "1", fillOp: 1, strokeOp: 1, opacidad: 1,
		fuente: "sans-serif", tamano: "16px", peso: "normal", estilo: "normal", anclaje: "start", color: "black", extremo: "butt", union: "miter", matriz: Identidad}
	vb := numeros(raiz.Atributo("", "viewBox"))
	switch {
	case len(vb) == 4 && vb[2] > 0 && vb[3] > 0:
		l.dibujo.Ancho, l.dibujo.Alto = vb[2], vb[3]
		ini.matriz = Matriz{1, 0, 0, 1, -vb[0], -vb[1]}
	default:
		an, ok1 := longitudSimple(raiz.Atributo("", "width"))
		al, ok2 := longitudSimple(raiz.Atributo("", "height"))
		if !ok1 || !ok2 || an <= 0 || al <= 0 {
			return nil, noValido("dimensiones")
		}
		l.dibujo.Ancho, l.dibujo.Alto = an, al
	}
	l.elemento(0, ini)
	if l.err != nil {
		return nil, l.err
	}
	return l.dibujo, nil
}

func (l *lector) atributo(i int, nombre string) string { return l.doc.Nodos[i].Atributo("", nombre) }

// heredar aplica atributos de presentación y style del nodo i.
func (l *lector) heredar(i int, e estado) (estado, bool) {
	n := &l.doc.Nodos[i]
	decl := map[string]string{}
	for _, a := range n.Atributos {
		if a.Espacio == "" {
			decl[a.Local] = a.Valor
		}
	}
	// style tiene prioridad sobre los atributos de presentación.
	maps.Copy(decl, declaraciones(n.Atributo("", "style")))
	// Las propiedades personalizadas se copian solo si cambian.
	copiado := false
	for k, v := range decl {
		if strings.HasPrefix(k, "--") {
			if !copiado {
				p := make(map[string]string, len(e.props)+8)
				maps.Copy(p, e.props)
				e.props, copiado = p, true
			}
			e.props[k] = v
		}
	}
	if decl["display"] == "none" {
		return e, false
	}
	asignar := func(nombre string, destino *string) {
		if v, ok := decl[nombre]; ok && strings.TrimSpace(v) != "inherit" {
			*destino = strings.TrimSpace(v)
		}
	}
	asignar("fill", &e.fill)
	asignar("stroke", &e.stroke)
	asignar("stroke-width", &e.grosor)
	asignar("font-family", &e.fuente)
	asignar("font-size", &e.tamano)
	asignar("font-weight", &e.peso)
	asignar("font-style", &e.estilo)
	asignar("text-anchor", &e.anclaje)
	asignar("dominant-baseline", &e.base)
	asignar("color", &e.color)
	asignar("stroke-dasharray", &e.guiones)
	asignar("stroke-linecap", &e.extremo)
	asignar("stroke-linejoin", &e.union)
	numero := func(nombre string, destino *float64, multiplicar bool) {
		if v, ok := decl[nombre]; ok {
			if f, ok := l.fraccion(v, e); ok {
				if multiplicar {
					*destino *= f
				} else {
					*destino = f
				}
			}
		}
	}
	numero("fill-opacity", &e.fillOp, false)
	numero("stroke-opacity", &e.strokeOp, false)
	numero("opacity", &e.opacidad, true)
	if _, ok := decl["filter"]; ok {
		l.aviso(AvisoFiltro)
	}
	if t, ok := decl["transform"]; ok {
		m, ok := transformacion(t)
		if !ok {
			l.aviso(AvisoTransform)
		} else {
			e.matriz = e.matriz.Por(m)
		}
	}
	return e, true
}

func (l *lector) fraccion(v string, e estado) (float64, bool) {
	r, ok := l.resolver(v, e)
	if !ok {
		return 0, false
	}
	r = strings.TrimSpace(r)
	if p, ok := strings.CutSuffix(r, "%"); ok {
		f, err := strconv.ParseFloat(p, 64)
		return clamp(f/100, 0, 1), err == nil
	}
	f, err := strconv.ParseFloat(r, 64)
	return clamp(f, 0, 1), err == nil && !math.IsNaN(f)
}

func (l *lector) elemento(i int, e estado) {
	if l.err != nil {
		return
	}
	n := &l.doc.Nodos[i]
	if n.Espacio != espacioSVG {
		l.aviso(AvisoElemento)
		return
	}
	switch n.Local {
	case "title", "desc", "metadata":
		return
	case "defs", "linearGradient", "radialGradient", "stop", "clipPath", "mask", "marker", "symbol", "pattern", "filter":
		return
	case "style":
		l.aviso(AvisoEstiloCSS)
		return
	case "image", "use", "foreignObject", "script", "a", "switch", "iframe", "video", "audio":
		if n.Local == "image" || n.Local == "use" || n.Local == "a" {
			l.aviso(AvisoExterno)
		} else {
			l.aviso(AvisoElemento)
		}
		return
	}
	e, visible := l.heredar(i, e)
	if !visible {
		return
	}
	switch n.Local {
	case "svg", "g":
		if i != 0 && n.Local == "svg" {
			// svg anidado: solo su desplazamiento x, y.
			x, _ := l.longitud(l.atributo(i, "x"), e)
			y, _ := l.longitud(l.atributo(i, "y"), e)
			e.matriz = e.matriz.Por(Matriz{1, 0, 0, 1, x, y})
		}
		for _, h := range l.hijos[i] {
			l.elemento(h, e)
		}
	case "text":
		l.texto(i, e)
	case "path", "rect", "circle", "ellipse", "line", "polyline", "polygon":
		segs, ok := l.forma(i, e)
		if !ok {
			l.aviso(AvisoTrazado)
			return
		}
		l.figuraTrazado(i, segs, e)
	default:
		l.aviso(AvisoElemento)
	}
}

func (l *lector) anadir(f Figura) {
	if len(l.dibujo.Figuras) >= l.topes.Figuras {
		l.err = validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "figuras", "maximo": strconv.Itoa(l.topes.Figuras)})
		return
	}
	l.segmentos += len(f.Trazado)
	if l.segmentos > l.topes.Segmentos {
		l.err = validation.Nuevo(validation.CodigoTope, map[string]string{"campo": "segmentos", "maximo": strconv.Itoa(l.topes.Segmentos)})
		return
	}
	l.dibujo.Figuras = append(l.dibujo.Figuras, f)
}

func (l *lector) pintura(valor string, op float64, e estado) *Color {
	r, ok := l.resolver(valor, e)
	if !ok {
		l.aviso(AvisoColor)
		return nil
	}
	r = strings.TrimSpace(r)
	if r == "none" || r == "" {
		return nil
	}
	if strings.HasPrefix(r, "url(") {
		l.aviso(AvisoGradiente)
		return l.gradiente(r, op, e)
	}
	if strings.EqualFold(r, "currentColor") {
		r, ok = l.resolver(e.color, e)
		if !ok {
			l.aviso(AvisoColor)
			return nil
		}
	}
	c, ok := ParsearColor(r)
	if !ok {
		l.aviso(AvisoColor)
		return nil
	}
	c.A *= op * e.opacidad
	if c.A == 0 {
		return nil // transparente: no se pinta
	}
	return &c
}

// gradiente aproxima un url(#id) a la media de sus paradas.
func (l *lector) gradiente(r string, op float64, e estado) *Color {
	id := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(r, "url(")), "#"), ")")
	id = strings.Trim(id, `"' `)
	i, ok := l.doc.PorID(id)
	if !ok {
		return nil
	}
	var suma Color
	n := 0.0
	for _, h := range l.hijos[i] {
		s := &l.doc.Nodos[h]
		if s.Local != "stop" {
			continue
		}
		v := s.Atributo("", "stop-color")
		if d, ok := declaraciones(s.Atributo("", "style"))["stop-color"]; ok {
			v = d
		}
		v, _ = l.resolver(v, e)
		if c, ok := ParsearColor(strings.TrimSpace(v)); ok {
			suma.R, suma.G, suma.B, suma.A = suma.R+c.R, suma.G+c.G, suma.B+c.B, suma.A+c.A
			n++
		}
	}
	if n == 0 {
		return nil
	}
	c := Color{suma.R / n, suma.G / n, suma.B / n, suma.A / n * op * e.opacidad}
	return &c
}

func (l *lector) figuraTrazado(i int, segs []Segmento, e estado) {
	f := Figura{Extremo: e.extremo, Union: e.union}
	// Una línea no tiene área que rellenar.
	if l.doc.Nodos[i].Local != "line" {
		f.Relleno = l.pintura(e.fill, e.fillOp, e)
	}
	f.Trazo = l.pintura(e.stroke, e.strokeOp, e)
	if f.Trazo != nil {
		g, ok := l.longitud(e.grosor, e)
		if !ok {
			g = 1
		}
		f.Grosor = g * e.matriz.escala()
		if gs := numerosResueltos(l, e.guiones, e); len(gs) > 0 {
			for _, v := range gs {
				f.Discontinuo = append(f.Discontinuo, v*e.matriz.escala())
			}
		}
	}
	if f.Relleno == nil && f.Trazo == nil {
		return
	}
	f.Trazado = transformar(segs, e.matriz)
	l.anadir(f)
}

func numerosResueltos(l *lector, v string, e estado) []float64 {
	if v == "" || v == "none" {
		return nil
	}
	r, ok := l.resolver(v, e)
	if !ok {
		return nil
	}
	var out []float64
	for _, c := range campos(r) {
		f, ok := l.longitud(c, e)
		if !ok || f < 0 {
			return nil
		}
		out = append(out, f)
	}
	return out
}

func transformar(segs []Segmento, m Matriz) []Segmento {
	out := make([]Segmento, len(segs))
	for k, s := range segs {
		out[k].Orden = s.Orden
		for j := range s.Puntos {
			out[k].Puntos[j] = m.Aplicar(s.Puntos[j])
		}
	}
	return out
}

func (l *lector) texto(i int, e estado) {
	x, _ := l.longitud(primero(l.atributo(i, "x")), e)
	y, _ := l.longitud(primero(l.atributo(i, "y")), e)
	l.textoNodo(i, e, x, y)
	for _, h := range l.hijos[i] {
		hn := &l.doc.Nodos[h]
		if hn.Espacio != espacioSVG || hn.Local != "tspan" {
			if hn.Local != "title" {
				l.aviso(AvisoElemento)
			}
			continue
		}
		he, visible := l.heredar(h, e)
		if !visible {
			continue
		}
		tx, ty := x, y
		if v := l.atributo(h, "x"); v != "" {
			tx, _ = l.longitud(primero(v), he)
		}
		if v := l.atributo(h, "y"); v != "" {
			ty, _ = l.longitud(primero(v), he)
		}
		if v := l.atributo(h, "dx"); v != "" {
			d, _ := l.longitud(primero(v), he)
			tx += d
		}
		if v := l.atributo(h, "dy"); v != "" {
			d, _ := l.longitud(primero(v), he)
			ty += d
		}
		l.textoNodo(h, he, tx, ty)
		x, y = tx, ty
	}
}

func (l *lector) textoNodo(i int, e estado, x, y float64) {
	cad := l.doc.Nodos[i].Texto
	if cad == "" {
		return
	}
	tam, ok := l.longitud(e.tamano, e)
	if !ok || tam <= 0 {
		tam = 16
	}
	fam, _ := l.resolver(e.fuente, e)
	peso, _ := l.resolver(e.peso, e)
	t := &Texto{Cadena: cad, X: x, Y: y, Matriz: e.matriz, Tamano: tam, Familia: familia(fam),
		Negrita: peso == "bold" || peso == "bolder" || atoi(peso) >= 600, Cursiva: e.estilo == "italic" || e.estilo == "oblique",
		Anclaje: Inicio, LineaBase: e.base}
	switch e.anclaje {
	case "middle":
		t.Anclaje = Medio
	case "end":
		t.Anclaje = Fin
	}
	t.Relleno = l.pintura(e.fill, e.fillOp, e)
	if t.Relleno == nil {
		return
	}
	l.anadir(Figura{Texto: t})
}

func atoi(s string) int { n, _ := strconv.Atoi(strings.TrimSpace(s)); return n }

func primero(s string) string {
	c := campos(s)
	if len(c) == 0 {
		return ""
	}
	return c[0]
}

// familia devuelve la primera familia de la lista, sin comillas.
func familia(s string) string {
	for parte := range strings.SplitSeq(s, ",") {
		p := strings.Trim(strings.TrimSpace(parte), `"'`)
		if p != "" {
			return p
		}
	}
	return "sans-serif"
}

// longitud resuelve var() y convierte a unidades de usuario.
func (l *lector) longitud(v string, e estado) (float64, bool) {
	if v == "" {
		return 0, false
	}
	r, ok := l.resolver(v, e)
	if !ok {
		return 0, false
	}
	r = strings.TrimSpace(r)
	if strings.HasSuffix(r, "em") && !strings.HasSuffix(r, "rem") {
		f, err := strconv.ParseFloat(strings.TrimSuffix(r, "em"), 64)
		if err != nil {
			return 0, false
		}
		base, okBase := l.longitud(e.tamano, estado{props: e.props, tamano: "16px"})
		if !okBase || strings.HasSuffix(strings.TrimSpace(e.tamano), "em") {
			base = 16
		}
		return f * base, true
	}
	f, ok := longitudSimple(r)
	if !ok {
		l.aviso(AvisoUnidad)
	}
	return f, ok
}

var unidades = map[string]float64{"": 1, "px": 1, "pt": 96.0 / 72, "pc": 16, "mm": 96 / 25.4, "cm": 96 / 2.54, "in": 96}

func longitudSimple(r string) (float64, bool) {
	r = strings.TrimSpace(r)
	k := len(r)
	for k > 0 && (r[k-1] >= 'a' && r[k-1] <= 'z' || r[k-1] == '%') {
		k--
	}
	f, err := strconv.ParseFloat(r[:k], 64)
	u, ok := unidades[r[k:]]
	if err != nil || !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f * u, true
}

// declaraciones separa un atributo style en propiedades, respetando
// paréntesis.
func declaraciones(s string) map[string]string {
	out := map[string]string{}
	prof, ini := 0, 0
	partir := func(d string) {
		if k := strings.IndexByte(d, ':'); k > 0 {
			nombre := strings.TrimSpace(d[:k])
			if !strings.HasPrefix(nombre, "--") {
				nombre = strings.ToLower(nombre)
			}
			out[nombre] = strings.TrimSpace(d[k+1:])
		}
	}
	for k := range len(s) {
		switch s[k] {
		case '(':
			prof++
		case ')':
			prof = max(prof-1, 0)
		case ';':
			if prof == 0 {
				partir(s[ini:k])
				ini = k + 1
			}
		}
	}
	partir(s[ini:])
	return out
}

const maxProfundidadVar = 32

// resolver sustituye var(--x, alternativa) con las propiedades heredadas.
func (l *lector) resolver(v string, e estado) (string, bool) {
	r, ok := resolverVar(v, e.props, 0)
	if !ok && strings.Contains(v, "var(") {
		return "", false
	}
	return r, ok
}

func resolverVar(v string, props map[string]string, prof int) (string, bool) {
	if prof > maxProfundidadVar || len(v) > 1<<16 {
		return "", false
	}
	k := strings.Index(v, "var(")
	if k < 0 {
		return v, true
	}
	fin := cierre(v, k+3)
	if fin < 0 {
		return "", false
	}
	dentro := v[k+4 : fin]
	nombre, alternativa, tiene := strings.Cut(dentro, ",")
	nombre = strings.TrimSpace(nombre)
	var sust string
	if val, ok := props[nombre]; ok {
		r, ok := resolverVar(val, props, prof+1)
		if !ok {
			return "", false
		}
		sust = r
	} else if tiene {
		r, ok := resolverVar(strings.TrimSpace(alternativa), props, prof+1)
		if !ok {
			return "", false
		}
		sust = r
	} else {
		return "", false
	}
	return resolverVar(v[:k]+sust+v[fin+1:], props, prof+1)
}

// cierre devuelve el índice del paréntesis que cierra el abierto en k.
func cierre(s string, k int) int {
	prof := 0
	for j := k; j < len(s); j++ {
		switch s[j] {
		case '(':
			prof++
		case ')':
			prof--
			if prof == 0 {
				return j
			}
		}
	}
	return -1
}

// campos separa por espacios y comas.
func campos(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == ',' || r == '\t' || r == '\n' || r == '\r' })
}

func numeros(s string) []float64 {
	var out []float64
	for _, c := range campos(s) {
		f, err := strconv.ParseFloat(c, 64)
		if err != nil {
			return nil
		}
		out = append(out, f)
	}
	return out
}

func clamp(v, a, b float64) float64 { return math.Max(a, math.Min(b, v)) }
