package mermaid

// Aspecto de flujo, clases, entidad-relación y estados (009 RF-115a a c): la
// forma, el color, el icono, las tarjetas y los colores escritos en la fuente.
// Es el único sitio donde se deciden: la pantalla y la exportación solo leen
// la escena.

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/styles"
)

type parteJS struct {
	Clase     string `json:"clase"`
	Texto     string `json:"texto"`
	Subrayado bool   `json:"subrayado"`
	Cursiva   bool   `json:"cursiva"`
}

type estiloJS struct {
	Clase   bool     `json:"clase"`
	Refs    []string `json:"refs"`
	Relleno string   `json:"relleno"`
	Borde   string   `json:"borde"`
	Texto   string   `json:"texto"`
}

// Medidas de una tarjeta, iguales que las de las tablas (006 RF-054f).
const (
	cabeceraTarjeta   = 32.0
	cabeceraConRotulo = 44.0
	filaTarjeta       = 24.0
)

var formasFlujo = map[string]string{
	"": diagrams.FormaRectangulo, "square": diagrams.FormaRectangulo, "rect": diagrams.FormaRectangulo,
	"round": diagrams.FormaRedondeada, "rounded": diagrams.FormaRedondeada, "event": diagrams.FormaRedondeada,
	"stadium": diagrams.FormaEstadio, "pill": diagrams.FormaEstadio, "terminal": diagrams.FormaEstadio,
	"diamond": diagrams.FormaRombo, "diam": diagrams.FormaRombo, "decision": diagrams.FormaRombo, "question": diagrams.FormaRombo,
	"cylinder": diagrams.FormaCilindro, "cyl": diagrams.FormaCilindro, "db": diagrams.FormaCilindro, "database": diagrams.FormaCilindro,
	"circle": diagrams.FormaCirculo, "circ": diagrams.FormaCirculo, "ellipse": diagrams.FormaCirculo,
	"doublecircle": diagrams.FormaDobleCirculo, "dbl-circ": diagrams.FormaDobleCirculo,
	"hexagon": diagrams.FormaHexagono, "hex": diagrams.FormaHexagono,
	"lean_right": diagrams.FormaParalelogramo, "lean-r": diagrams.FormaParalelogramo,
	"lean_left": diagrams.FormaParalelogramoI, "lean-l": diagrams.FormaParalelogramoI,
	"trapezoid": diagrams.FormaTrapecio, "trap-b": diagrams.FormaTrapecio,
	"inv_trapezoid": diagrams.FormaTrapecioI, "trap-t": diagrams.FormaTrapecioI,
	"odd":        diagrams.FormaBandera,
	"subroutine": diagrams.FormaSubrutina, "subproc": diagrams.FormaSubrutina, "fr-rect": diagrams.FormaSubrutina,
}

var colorForma = map[string]string{
	diagrams.FormaRectangulo: "cat-0", diagrams.FormaSubrutina: "cat-0",
	diagrams.FormaRedondeada: "cat-5", diagrams.FormaEstadio: "cat-5",
	diagrams.FormaRombo: "cat-2", diagrams.FormaCilindro: "cat-6",
	diagrams.FormaCirculo: "cat-4", diagrams.FormaDobleCirculo: "cat-4",
	diagrams.FormaHexagono: "cat-7", diagrams.FormaParalelogramo: "cat-7", diagrams.FormaParalelogramoI: "cat-7",
	diagrams.FormaTrapecio: "cat-7", diagrams.FormaTrapecioI: "cat-7", diagrams.FormaBandera: "cat-7",
}

// tonosZona son los de las zonas, en el orden en que aparecen.
var tonosZona = []int{0, 7, 4, 6, 1, 2, 5, 3}

func cat(n int) string { return "cat-" + strconv.Itoa(n) }

// aspecto completa la escena de las cuatro familias; las demás no cambian.
func aspecto(familia string, e *diagrams.Escena, js escenaJS) {
	switch familia {
	case "flowchart", "class", "er", "state":
	default:
		return
	}
	crudos := make(map[diagrams.ID]elementoJS, len(js.Elementos))
	for _, el := range js.Elementos {
		id := diagrams.NuevoID(tipoAST(el.AST, "elemento"), escaparID(el.ID))
		if _, ya := crudos[id]; !ya {
			crudos[id] = el
		}
	}
	relaciones(familia, e, js)
	zonas := 0
	for i := range e.Elementos {
		el := &e.Elementos[i]
		c := crudos[el.ID]
		switch {
		case c.Clase == "cluster" || slices.Contains(c.Clases, "statediagram-cluster"):
			if slices.Contains(c.Clases, "statediagram-region") {
				el.Forma = diagrams.FormaRegion
				el.Etiqueta = ""
				continue
			}
			el.Forma, el.Color = diagrams.FormaZona, cat(tonosZona[zonas%len(tonosZona)])
			zonas++
		case el.Tipo == "note":
			el.Forma, el.Color = diagrams.FormaNota, "cat-2"
		case familia == "flowchart" && el.Tipo == "n":
			el.Forma = cmp.Or(formasFlujo[c.Forma], diagrams.FormaRectangulo)
			el.Color = colorForma[el.Forma]
		case (familia == "class" || familia == "er") && el.Tipo == "n":
			tarjeta(el, c)
		case el.Tipo == "m":
			miembro(el, c)
		case el.Tipo == "a":
			atributo(el, c)
		case familia == "state" && el.Tipo == "n":
			switch {
			case strings.HasSuffix(c.ID, "_start"):
				el.Forma = diagrams.FormaInicio
			case strings.HasSuffix(c.ID, "_end"):
				el.Forma = diagrams.FormaFin
			case c.Forma == "fork" || c.Forma == "join":
				el.Forma = diagrams.FormaBarra
			case c.Forma == "choice":
				el.Forma, el.Color = diagrams.FormaRombo, "neutro"
			default:
				el.Forma = diagrams.FormaRedondeada
			}
		}
	}
	filas(e)
	switch familia {
	case "flowchart":
		inicioYFin(e)
	case "state":
		coloresDeEstado(e)
	}
	declarados(e, crudos, js.Estilos)
}

func tarjeta(el *diagrams.Elemento, c elementoJS) {
	var nombre, rotulo []string
	for _, p := range c.Partes {
		switch p.Clase {
		case "title", "name":
			nombre = append(nombre, p.Texto)
		case "annotation":
			rotulo = append(rotulo, p.Texto)
		}
	}
	if len(nombre) == 0 {
		return
	}
	el.Forma, el.Color = diagrams.FormaTarjeta, "cat-0"
	el.Etiqueta = etiqueta(strings.Join(nombre, " "))
	if len(rotulo) > 0 {
		el.Estereotipo, el.Color = etiqueta(strings.Join(rotulo, " ")), "cat-5"
	}
}

// miembro interpreta el texto que dibuja mermaid: «+abrir() : bool»,
// «-uuid id» o «#id : int».
func miembro(el *diagrams.Elemento, c elementoJS) {
	campo := &diagrams.Campo{}
	var textos []string
	for _, p := range c.Partes {
		textos = append(textos, p.Texto)
		campo.Estatico = campo.Estatico || p.Subrayado
		campo.Abstracto = campo.Abstracto || p.Cursiva
	}
	s := strings.TrimSpace(strings.Join(textos, " "))
	if s == "" {
		s = el.Etiqueta
	}
	if s != "" && strings.ContainsRune("+-#~", rune(s[0])) {
		campo.Visibilidad, s = s[:1], strings.TrimSpace(s[1:])
	}
	nombre, tipo := s, ""
	if fin := strings.LastIndexByte(s, ')'); fin >= 0 && strings.Contains(s[:fin], "(") {
		nombre, tipo = s[:fin+1], strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s[fin+1:]), ":"))
		campo.Familia = "metodo"
	} else {
		if n, t, ok := strings.Cut(s, " : "); ok {
			nombre, tipo = n, t
		} else if i := strings.LastIndexByte(s, ' '); i > 0 {
			tipo, nombre = s[:i], s[i+1:]
		}
		campo.Familia = dbml.Familia(tipo)
	}
	campo.Tipo = etiqueta(tipo)
	el.Forma, el.Etiqueta, el.Campo = diagrams.FormaFila, etiqueta(nombre), campo
}

func atributo(el *diagrams.Elemento, c elementoJS) {
	campo := &diagrams.Campo{}
	nombre := ""
	for _, p := range c.Partes {
		switch p.Clase {
		case "attribute-type":
			campo.Tipo = etiqueta(strings.TrimSpace(campo.Tipo + " " + p.Texto))
		case "attribute-name":
			nombre = strings.TrimSpace(nombre + " " + p.Texto)
		case "attribute-keys":
			for _, k := range strings.FieldsFunc(p.Texto, func(r rune) bool { return r == ',' || r == ' ' }) {
				campo.PK = campo.PK || k == "PK"
				campo.FK = campo.FK || k == "FK"
				campo.Unico = campo.Unico || k == "UK"
			}
		case "attribute-comment":
			campo.Extra = etiqueta(strings.TrimSpace(campo.Extra + " " + p.Texto))
		}
	}
	if nombre == "" {
		return
	}
	campo.Familia = dbml.Familia(campo.Tipo)
	el.Forma, el.Etiqueta, el.Campo = diagrams.FormaFila, etiqueta(nombre), campo
}

// anchoFila estima lo que ocupa una fila: icono, visibilidad, nombre, marcas y
// tipo.
func anchoFila(el diagrams.Elemento) float64 {
	c := el.Campo
	w := 48 + 7.6*float64(utf8.RuneCountInString(el.Etiqueta)) + 7*float64(utf8.RuneCountInString(c.Tipo))
	if c.Visibilidad != "" {
		w += 12
	}
	for _, m := range []bool{c.PK, c.FK, c.Unico} {
		if m {
			w += 16
		}
	}
	return w
}

// ensanche máximo de una tarjeta sobre lo que midió mermaid.
const maxEnsanche = 80.0

// filas coloca los miembros dentro de la tarjeta: cabecera y una fila de 24
// (menos si no caben). La tarjeta se ciñe a sus filas sin mover su borde
// superior y, si sus textos no entran, se ensancha desde el centro.
func filas(e *diagrams.Escena) {
	porPadre := map[diagrams.ID][]int{}
	for i, el := range e.Elementos {
		if el.Forma == diagrams.FormaFila {
			porPadre[el.Padre] = append(porPadre[el.Padre], i)
		}
	}
	for k := range e.Elementos {
		p := &e.Elementos[k]
		is := porPadre[p.ID]
		if len(is) == 0 {
			continue
		}
		cab := cabeceraTarjeta
		if p.Estereotipo != "" {
			cab = cabeceraConRotulo
		}
		alto := math.Min(filaTarjeta, math.Max(p.Geometria.Alto-cab, 0)/float64(len(is)))
		p.Geometria.Alto = math.Min(p.Geometria.Alto, cab+alto*float64(len(is))+1)
		ancho := p.Geometria.Ancho
		for _, i := range is {
			ancho = math.Max(ancho, math.Min(anchoFila(e.Elementos[i]), p.Geometria.Ancho+maxEnsanche))
		}
		p.Geometria.X -= (ancho - p.Geometria.Ancho) / 2
		p.Geometria.Ancho = ancho
		for n, i := range is {
			e.Elementos[i].Geometria = diagrams.Rect{X: p.Geometria.X, Y: p.Geometria.Y + cab + alto*float64(n), Ancho: p.Geometria.Ancho, Alto: alto}
		}
	}
}

// inicioYFin marca los nodos de forma terminal que la estructura señala sin
// duda: sin entradas, inicio; sin salidas, fin. Una unión sin punta o con dos
// no dice el sentido y deja el nodo como está.
func inicioYFin(e *diagrams.Escena) {
	entra, sale, duda := map[diagrams.ID]int{}, map[diagrams.ID]int{}, map[diagrams.ID]bool{}
	for _, r := range e.Relaciones {
		if r.PuntaDestino == "" || r.PuntaOrigen != "" {
			duda[r.Origen], duda[r.Destino] = true, true
			continue
		}
		if r.Origen != r.Destino {
			sale[r.Origen]++
			entra[r.Destino]++
		}
	}
	for i := range e.Elementos {
		el := &e.Elementos[i]
		if duda[el.ID] || (el.Forma != diagrams.FormaEstadio && el.Forma != diagrams.FormaCirculo && el.Forma != diagrams.FormaDobleCirculo) {
			continue
		}
		switch {
		case entra[el.ID] == 0 && sale[el.ID] > 0:
			el.Color, el.Icono = "cat-1", "play"
		case sale[el.ID] == 0 && entra[el.ID] > 0:
			el.Color, el.Icono = "cat-3", "square"
		}
	}
}

// coloresDeEstado reparte un tono estable a cada estado, en el orden de la
// fuente, solo para diferenciarlos.
func coloresDeEstado(e *diagrams.Escena) {
	var indices []int
	for i, el := range e.Elementos {
		if el.Forma == diagrams.FormaRedondeada {
			indices = append(indices, i)
		}
	}
	desde := func(i int) int {
		if r := e.Elementos[i].Rango; r != nil {
			return r.Desde
		}
		return math.MaxInt
	}
	slices.SortStableFunc(indices, func(a, b int) int { return cmp.Compare(desde(a), desde(b)) })
	claves := make([]string, len(indices))
	for n, i := range indices {
		claves[n] = string(e.Elementos[i].ID)
	}
	for n, tono := range styles.Repartir(claves) {
		e.Elementos[indices[n]].Color = cat(tono)
	}
}

// relaciones añade puntas, trazo, etiqueta, cardinalidades y color escrito.
func relaciones(familia string, e *diagrams.Escena, js escenaJS) {
	crudas := make(map[diagrams.ID]relacionJS, len(js.Relaciones))
	for _, r := range js.Relaciones {
		crudas[diagrams.NuevoID(tipoAST(r.AST, "relacion"), escaparID(r.ID))] = r
	}
	punta := func(s string) string {
		switch s {
		case "flecha", "triangulo", "rombo", "rombo-hueco", "circulo", "cruz":
			return s
		}
		return ""
	}
	for i := range e.Relaciones {
		r := &e.Relaciones[i]
		c := crudas[r.ID]
		r.PuntaOrigen, r.PuntaDestino = punta(c.PuntaOrigen), punta(c.PuntaDestino)
		if c.Trazo == "discontinuo" || c.Trazo == "punteado" {
			r.Trazo = c.Trazo
		}
		r.Grueso = c.Grueso
		r.Etiqueta = etiqueta(c.Etiqueta)
		if color, ok := colorCSS(c.Color); ok {
			r.Color = color
		}
		a, b := c.CardinalOrigen, c.CardinalDestino
		if familia == "class" && len(c.Terminales) == 2 {
			a, b = c.Terminales[0], c.Terminales[1]
		}
		if a != "" && b != "" {
			r.Cardinalidad = etiqueta(a + " : " + b)
		}
	}
}

// declarados aplica los colores de la fuente: classDef «default», los de las
// clases del elemento y, por último, su «style».
func declarados(e *diagrams.Escena, crudos map[diagrams.ID]elementoJS, estilos []estiloJS) {
	if len(estilos) == 0 {
		return
	}
	clases, propios := map[string][]estiloJS{}, map[string][]estiloJS{}
	for _, s := range estilos {
		for _, ref := range s.Refs {
			if s.Clase {
				clases[ref] = append(clases[ref], s)
			} else {
				propios[ref] = append(propios[ref], s)
			}
		}
	}
	for i := range e.Elementos {
		el := &e.Elementos[i]
		c, ok := crudos[el.ID]
		if !ok || el.Forma == diagrams.FormaFila {
			continue
		}
		var out diagrams.Colores
		var aplicar []estiloJS
		for _, n := range c.Clases {
			aplicar = append(aplicar, clases[n]...)
		}
		aplicar = append(aplicar, propios[c.ID]...)
		for _, s := range aplicar {
			if v, ok := colorCSS(s.Relleno); ok {
				out.Relleno = v
			}
			if v, ok := colorCSS(s.Borde); ok {
				out.Borde = v
			}
			if v, ok := colorCSS(s.Texto); ok {
				out.Texto = v
			}
		}
		if out == (diagrams.Colores{}) {
			continue
		}
		if out.Texto == "" && out.Relleno != "" {
			out.Texto, _ = styles.Legible(out.Relleno)
		}
		el.Declarado = &out
	}
}

var coloresCSS = map[string]string{
	"aqua": "#00FFFF", "black": "#000000", "blue": "#0000FF", "brown": "#A52A2A", "cyan": "#00FFFF", "fuchsia": "#FF00FF",
	"gold": "#FFD700", "gray": "#808080", "green": "#008000", "grey": "#808080", "lightblue": "#ADD8E6", "lightgray": "#D3D3D3",
	"lightgreen": "#90EE90", "lightgrey": "#D3D3D3", "lightyellow": "#FFFFE0", "lime": "#00FF00", "magenta": "#FF00FF",
	"maroon": "#800000", "navy": "#000080", "olive": "#808000", "orange": "#FFA500", "pink": "#FFC0CB", "purple": "#800080",
	"red": "#FF0000", "silver": "#C0C0C0", "teal": "#008080", "white": "#FFFFFF", "yellow": "#FFFF00",
}

// colorCSS convierte #RGB, #RRGGBB, #RRGGBBAA, rgb() o un nombre común a
// #RRGGBB. Lo demás no se aplica.
func colorCSS(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if v, ok := coloresCSS[s]; ok {
		return v, true
	}
	if h, ok := strings.CutPrefix(s, "#"); ok {
		switch len(h) {
		case 3, 4:
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		case 6, 8:
			h = h[:6]
		default:
			return "", false
		}
		if _, err := strconv.ParseUint(h, 16, 32); err != nil {
			return "", false
		}
		return "#" + strings.ToUpper(h), true
	}
	abre := strings.IndexByte(s, '(')
	if abre < 0 || !strings.HasPrefix(s, "rgb") || !strings.HasSuffix(s, ")") {
		return "", false
	}
	partes := strings.FieldsFunc(s[abre+1:len(s)-1], func(r rune) bool { return r == ',' || r == ' ' })
	if len(partes) < 3 {
		return "", false
	}
	var rgb [3]uint64
	for i, p := range partes[:3] {
		n, err := strconv.ParseUint(p, 10, 8)
		if err != nil {
			return "", false
		}
		rgb[i] = n
	}
	return fmt.Sprintf("#%02X%02X%02X", rgb[0], rgb[1], rgb[2]), true
}

// ExportaDesdeEscena indica que la exportación dibuja la misma escena que la
// pantalla (011 RF-042e): flujo, clases, entidad-relación, estados y
// secuencias. Las demás familias salen con el SVG de mermaid.
func ExportaDesdeEscena(fuente string) bool {
	doc, d := Detectar(fuente)
	if d != nil {
		return false
	}
	switch doc.Familia.ID {
	case "flowchart", "class", "er", "state":
		return true
	}
	return doc.Familia.Estado == Delegada
}
