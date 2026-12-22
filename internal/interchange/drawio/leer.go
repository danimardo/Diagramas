// Package drawio importa y exporta diagramas de Draw.io (.drawio y XML
// editable) sin ejecutar ni cargar nada (011 R-005, RF-067 y RF-113). La
// lectura pasa por la revisión XML de 008 (internal/xmlsafe): sin DTD ni
// entidades y con topes; el contenido comprimido se descomprime con tope de
// tamaño y de proporción (D-002-2). La semántica de tablas y relaciones se
// recupera solo si es inequívoca; lo demás se conserva como gráfico, y el
// contenido activo se bloquea con su diagnóstico. No crea nada: devuelve una
// propuesta que la persona revisa antes de confirmar.
package drawio

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	"errors"
	"html"
	"io"
	"math"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/interchange/ddl"
	"diagramas/internal/validation"
	"diagramas/internal/xmlsafe"
)

// Códigos estables.
const (
	CodigoXMLNoValido     = "IMP-XML-NO-VALIDO"
	CodigoTopeSuperado    = "IMP-TOPE-SUPERADO"
	CodigoContenidoActivo = "DRAWIO-CONTENIDO-ACTIVO"
)

// Pérdidas que se previsualizan antes de confirmar.
const (
	PerdidaFormatoHTML      = "formato-html"
	PerdidaEnlace           = "enlace"
	PerdidaImagen           = "imagen"
	PerdidaFormaDesconocida = "forma-desconocida"
	PerdidaEstilo           = "estilo"
	PerdidaSemantica        = "semantica"
	PerdidaIDRepetido       = "id-repetido"
)

// Tipos de objeto de la propuesta.
const (
	TipoTabla    = "tabla"
	TipoColumna  = "columna"
	TipoRelacion = "relacion"
	TipoGrafico  = "grafico"
)

// Topes por omisión (VAL-003 y D-002-2).
const (
	MaxBytesPorOmision         = 16 << 20
	MaxDescomprimidoPorOmision = 16 << 20
	ProporcionMaxima           = 100
	maxEtiqueta                = 4096
)

// Opciones de la lectura.
type Opciones struct {
	MaxBytes         int
	MaxDescomprimido int
}

// Objeto de la propuesta. Geometria es absoluta, en unidades de Draw.io
// (píxeles); Puntos son los puntos intermedios de una arista.
type Objeto struct {
	ID           string
	Pagina       int
	Tipo         string
	Etiqueta     string
	Geometria    diagrams.Rect
	Padre        string
	Origen       string
	Destino      string
	Puntos       []diagrams.Punto
	Estilo       map[string]string
	Seleccionado bool
	Perdidas     []string
}

// Bloqueado es un objeto con contenido activo que no se importa (RF-113).
type Bloqueado struct {
	ID     string
	Pagina int
	Motivo string
}

// Propuesta de importación: no crea nada hasta que se confirme.
type Propuesta struct {
	Paginas      []string
	Objetos      []Objeto
	Bloqueados   []Bloqueado
	Esquema      ddl.Esquema
	Diagnosticos []diagrams.Diagnostico
}

func noValido(motivo string) error {
	return validation.Nuevo(CodigoXMLNoValido, map[string]string{"motivo": motivo})
}

func tope(campo string, maximo int) error {
	return validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": campo, "maximo": strconv.Itoa(maximo)})
}

func desdeXMLSafe(err error) error {
	if e, ok := errors.AsType[*xmlsafe.Error](err); ok {
		switch e.Motivo {
		case xmlsafe.MotivoTamano, xmlsafe.MotivoElementos, xmlsafe.MotivoProfundidad:
			return tope(string(e.Motivo), e.Tope)
		}
		return noValido(string(e.Motivo))
	}
	return noValido("sintaxis")
}

// Analizar lee un .drawio o un XML editable y devuelve la propuesta. No
// modifica sus datos de entrada.
func Analizar(datos []byte, op Opciones) (*Propuesta, error) {
	if op.MaxBytes <= 0 {
		op.MaxBytes = MaxBytesPorOmision
	}
	if op.MaxDescomprimido <= 0 {
		op.MaxDescomprimido = MaxDescomprimidoPorOmision
	}
	if len(datos) > op.MaxBytes {
		return nil, tope("bytes", op.MaxBytes)
	}
	texto, err := xmlsafe.Decodificar(datos)
	if err != nil {
		return nil, desdeXMLSafe(err)
	}
	topes := xmlsafe.TopesPorOmision
	topes.Bytes = op.MaxBytes
	doc, err := xmlsafe.Revisar(texto, topes)
	if err != nil {
		return nil, desdeXMLSafe(err)
	}
	p := &Propuesta{}
	raiz := &doc.Nodos[0]
	switch raiz.Local {
	case "mxGraphModel":
		p.Paginas = append(p.Paginas, "")
		if err := p.pagina(doc, 0, 0); err != nil {
			return nil, err
		}
	case "mxfile":
		for i := range doc.Nodos {
			n := &doc.Nodos[i]
			if n.Padre != 0 || n.Local != "diagram" {
				continue
			}
			pag := len(p.Paginas)
			p.Paginas = append(p.Paginas, n.Atributo("", "name"))
			if m := hijo(doc, i, "mxGraphModel"); m >= 0 {
				if err := p.pagina(doc, m, pag); err != nil {
					return nil, err
				}
				continue
			}
			sub, err := descomprimir(n.Texto, op.MaxDescomprimido, topes)
			if err != nil {
				return nil, err
			}
			if sub.Nodos[0].Local != "mxGraphModel" {
				return nil, noValido("raiz")
			}
			if err := p.pagina(sub, 0, pag); err != nil {
				return nil, err
			}
		}
	default:
		return nil, noValido("raiz")
	}
	p.recuperarSemantica()
	return p, nil
}

func hijo(doc *xmlsafe.Documento, padre int, local string) int {
	for i := padre + 1; i < len(doc.Nodos); i++ {
		if doc.Nodos[i].Padre == padre && doc.Nodos[i].Local == local {
			return i
		}
	}
	return -1
}

func hijos(doc *xmlsafe.Documento, padre int) []int {
	var out []int
	for i := padre + 1; i < len(doc.Nodos); i++ {
		if doc.Nodos[i].Padre == padre {
			out = append(out, i)
		}
	}
	return out
}

// descomprimir aplica el formato de Draw.io: base64, deflate sin cabecera y
// codificación de URL, con tope de tamaño y de proporción.
func descomprimir(s string, maximo int, topes xmlsafe.Topes) (*xmlsafe.Documento, error) {
	s = strings.Join(strings.Fields(s), "")
	if s == "" {
		return nil, noValido("vacio")
	}
	comp, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, noValido("base64")
	}
	limite := maximo
	campo := "descomprimido"
	if p := ProporcionMaxima * len(comp); p < limite {
		limite, campo = p, "proporcion"
	}
	r := flate.NewReader(bytes.NewReader(comp))
	defer func() { _ = r.Close() }()
	var b bytes.Buffer
	n, err := io.Copy(&b, io.LimitReader(r, int64(limite)+1))
	if err != nil {
		return nil, noValido("deflate")
	}
	if n > int64(limite) {
		return nil, tope(campo, limite)
	}
	xmlTexto, err := url.PathUnescape(b.String())
	if err != nil {
		return nil, noValido("url")
	}
	doc, err := xmlsafe.Revisar(xmlTexto, topes)
	if err != nil {
		return nil, desdeXMLSafe(err)
	}
	return doc, nil
}

// celda leída de la página.
type celda struct {
	id, padre, valor, enlace string
	estilo                   map[string]string
	estiloTexto              string
	vertice, arista          bool
	origen, destino          string
	geo                      diagrams.Rect
	puntos                   []diagrams.Punto
}

func (p *Propuesta) pagina(doc *xmlsafe.Documento, modelo, pag int) error {
	root := hijo(doc, modelo, "root")
	if root < 0 {
		return noValido("raiz")
	}
	var celdas []celda
	for _, i := range hijos(doc, root) {
		n := &doc.Nodos[i]
		var c celda
		cell := i
		switch n.Local {
		case "mxCell":
		case "UserObject", "object":
			c.valor = n.Atributo("", "label")
			c.enlace = n.Atributo("", "link")
			cell = hijo(doc, i, "mxCell")
			if cell < 0 {
				continue
			}
		default:
			continue
		}
		m := &doc.Nodos[cell]
		c.id = n.Atributo("", "id")
		if n.Local == "mxCell" {
			c.valor = m.Atributo("", "value")
			if c.enlace == "" {
				c.enlace = m.Atributo("", "link")
			}
		}
		c.padre = m.Atributo("", "parent")
		c.estiloTexto = m.Atributo("", "style")
		c.estilo = estilo(c.estiloTexto)
		c.vertice = m.Atributo("", "vertex") == "1"
		c.arista = m.Atributo("", "edge") == "1"
		c.origen = m.Atributo("", "source")
		c.destino = m.Atributo("", "target")
		if g := hijo(doc, cell, "mxGeometry"); g >= 0 {
			gn := &doc.Nodos[g]
			c.geo = diagrams.Rect{X: num(gn.Atributo("", "x")), Y: num(gn.Atributo("", "y")), Ancho: num(gn.Atributo("", "width")), Alto: num(gn.Atributo("", "height"))}
			if a := hijo(doc, g, "Array"); a >= 0 {
				for _, k := range hijos(doc, a) {
					if doc.Nodos[k].Local == "mxPoint" {
						c.puntos = append(c.puntos, diagrams.Punto{X: num(doc.Nodos[k].Atributo("", "x")), Y: num(doc.Nodos[k].Atributo("", "y"))})
					}
				}
			}
		}
		if c.id == "" {
			continue
		}
		celdas = append(celdas, c)
	}
	return p.convertir(celdas, pag)
}

func num(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e9 {
		return 0
	}
	return v
}

// estilo descompone «clave=valor;forma;…». Una palabra sin «=» es la forma.
func estilo(s string) map[string]string {
	m := map[string]string{}
	for parte := range strings.SplitSeq(s, ";") {
		parte = strings.TrimSpace(parte)
		if parte == "" {
			continue
		}
		k, v, ok := strings.Cut(parte, "=")
		if !ok {
			m["forma:"+k] = "1"
			continue
		}
		m[k] = v
	}
	return m
}

var (
	clavesConservadas = []string{"fillColor", "strokeColor", "fontColor", "rounded", "dashed", "strokeWidth", "fontStyle", "fontSize", "align", "verticalAlign", "html", "whiteSpace", "shape", "childLayout", "startSize", "horizontal", "edgeStyle", "endArrow", "startArrow", "image", "aspect", "container", "collapsible", "resizeParent", "resizeLast", "points", "portConstraint", "labelBackgroundColor", "spacingLeft", "spacingTop"}
	formasConocidas   = []string{"", "rectangle", "ellipse", "rhombus", "note", "text", "swimlane", "image", "cylinder", "cylinder3", "process", "triangle", "hexagon", "table", "tableRow", "line", "label", "partialRectangle", "doubleEllipse", "parallelogram", "trapezoid", "cloud", "document", "step"}
	reHTMLActivo      = regexp.MustCompile(`(?i)<\s*/?\s*(script|iframe|frame|object|embed|link|style|meta|base|form|svg|math|img|video|audio|source|input|button)\b|\bon[a-z]+\s*=|javascript\s*:|vbscript\s*:|data\s*:|url\s*\(`)
	reEtiquetaHTML    = regexp.MustCompile(`(?s)<[^>]*>`)
	reSaltoHTML       = regexp.MustCompile(`(?i)<\s*(br|/div|/p)\s*/?>`)
	reImagenIncrust   = regexp.MustCompile(`^data:image/(png|jpeg|gif|webp)[,;]`)
	reColumna         = regexp.MustCompile(`^\s*([^:\s][^:]*?)\s*:\s*(\S.*?)\s*$`)
)

// normalizarURL quita espacios y controles y pasa a minúsculas, como hacen
// los navegadores antes de interpretar el esquema.
func normalizarURL(s string) string {
	return strings.ToLower(strings.Map(func(r rune) rune {
		if r <= 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, s))
}

// activo devuelve el motivo de bloqueo de una celda o "".
func activo(c *celda) string {
	if c.enlace != "" {
		u := normalizarURL(c.enlace)
		switch {
		case strings.HasPrefix(u, "javascript:"), strings.HasPrefix(u, "vbscript:"):
			return "javascript"
		case strings.HasPrefix(u, "data:"):
			return "data-url"
		}
	}
	if c.estilo["html"] == "1" && reHTMLActivo.MatchString(c.valor) {
		return "html-activo"
	}
	if img, ok := c.estilo["image"]; ok && img != "" {
		u := normalizarURL(img)
		if !reImagenIncrust.MatchString(u) {
			return "recurso-remoto"
		}
	}
	return ""
}

func textoPlano(c *celda) (string, bool) {
	v := c.valor
	if c.estilo["html"] != "1" {
		return acotar(v), false
	}
	conTags := reEtiquetaHTML.MatchString(v)
	v = reSaltoHTML.ReplaceAllString(v, "\n")
	v = reEtiquetaHTML.ReplaceAllString(v, "")
	v = html.UnescapeString(v)
	return acotar(strings.TrimSpace(v)), conTags
}

func acotar(s string) string {
	s = strings.ToValidUTF8(s, "")
	if len(s) <= maxEtiqueta {
		return s
	}
	n := maxEtiqueta
	for n > 0 && s[n]&0xC0 == 0x80 {
		n--
	}
	return s[:n]
}

func (p *Propuesta) convertir(celdas []celda, pag int) error {
	capas := map[string]bool{}
	porID := map[string]*celda{}
	usados := map[string]bool{}
	for _, o := range p.Objetos {
		usados[o.ID] = true
	}
	for i := range celdas {
		c := &celdas[i]
		if !c.vertice && !c.arista {
			capas[c.id] = true
		}
	}
	for i := range celdas {
		c := &celdas[i]
		if capas[c.id] {
			continue
		}
		id := c.id
		if pag > 0 {
			id = "p" + strconv.Itoa(pag+1) + "/" + id
		}
		var perdidas []string
		if usados[id] {
			base := id
			for k := 2; usados[id]; k++ {
				id = base + "~" + strconv.Itoa(k)
			}
			perdidas = append(perdidas, PerdidaIDRepetido)
		}
		usados[id] = true
		porID[c.id] = c
		if m := activo(c); m != "" {
			p.Bloqueados = append(p.Bloqueados, Bloqueado{ID: id, Pagina: pag, Motivo: m})
			p.Diagnosticos = append(p.Diagnosticos, diagrams.Diagnostico{
				Codigo: CodigoContenidoActivo, Gravedad: diagrams.Advertencia, Clase: diagrams.Semantica,
				Parametros: map[string]string{"motivo": m},
			})
			continue
		}
		etq, html := textoPlano(c)
		if html {
			perdidas = append(perdidas, PerdidaFormatoHTML)
		}
		if c.enlace != "" {
			perdidas = append(perdidas, PerdidaEnlace)
		}
		if _, ok := c.estilo["image"]; ok {
			perdidas = append(perdidas, PerdidaImagen)
		}
		conservado := map[string]string{}
		forma := c.estilo["shape"]
		otras := false
		for k, v := range c.estilo {
			switch {
			case strings.HasPrefix(k, "forma:"):
				if forma == "" {
					forma = strings.TrimPrefix(k, "forma:")
				}
			case slices.Contains(clavesConservadas, k):
				conservado[k] = v
			default:
				otras = true
			}
		}
		if !slices.Contains(formasConocidas, forma) {
			perdidas = append(perdidas, PerdidaFormaDesconocida)
		}
		if otras {
			perdidas = append(perdidas, PerdidaEstilo)
		}
		if forma != "" {
			conservado["shape"] = forma
		}
		o := Objeto{ID: id, Pagina: pag, Tipo: TipoGrafico, Etiqueta: etq, Geometria: c.geo, Estilo: conservado, Seleccionado: true, Perdidas: perdidas}
		if c.arista {
			o.Origen, o.Destino, o.Puntos = c.origen, c.destino, c.puntos
			o.Geometria = diagrams.Rect{}
		}
		if !capas[c.padre] {
			o.Padre = c.padre
		}
		p.Objetos = append(p.Objetos, o)
	}
	// Referencias a ID con el prefijo de página y geometría absoluta.
	prefijo := func(s string) string {
		if s == "" || pag == 0 {
			return s
		}
		return "p" + strconv.Itoa(pag+1) + "/" + s
	}
	inicio := len(p.Objetos)
	for i := range p.Objetos {
		if p.Objetos[i].Pagina == pag {
			inicio = i
			break
		}
	}
	idx := map[string]int{}
	for i := inicio; i < len(p.Objetos); i++ {
		o := &p.Objetos[i]
		o.Padre, o.Origen, o.Destino = prefijo(o.Padre), prefijo(o.Origen), prefijo(o.Destino)
		idx[o.ID] = i
	}
	for i := inicio; i < len(p.Objetos); i++ {
		o := &p.Objetos[i]
		if o.Tipo == TipoGrafico && o.Origen == "" && o.Destino == "" {
			x, y := absoluto(p.Objetos, idx, o.Padre)
			o.Geometria.X += x
			o.Geometria.Y += y
		}
		if o.Origen != "" || o.Destino != "" {
			// Los puntos de una arista son relativos a su padre.
			x, y := absoluto(p.Objetos, idx, o.Padre)
			for k := range o.Puntos {
				o.Puntos[k].X += x
				o.Puntos[k].Y += y
			}
			o.Tipo = TipoRelacion
		}
	}
	return nil
}

// absoluto devuelve el origen absoluto del padre vértice. Draw.io escribe
// los padres antes que los hijos, así que el padre ya tiene su geometría
// absoluta; un padre posterior aporta su geometría relativa.
func absoluto(objs []Objeto, idx map[string]int, padre string) (float64, float64) {
	i, ok := idx[padre]
	if !ok {
		return 0, 0
	}
	return objs[i].Geometria.X, objs[i].Geometria.Y
}

// recuperarSemantica reconoce tablas (swimlane con stackLayout cuyas filas
// son todas «nombre: tipo») y relaciones con flechas ER entre columnas de
// esas tablas. Lo que no es inequívoco sigue siendo gráfico.
func (p *Propuesta) recuperarSemantica() {
	idx := map[string]int{}
	for i, o := range p.Objetos {
		idx[o.ID] = i
	}
	filas := map[string][]int{}
	for i, o := range p.Objetos {
		if o.Padre != "" {
			filas[o.Padre] = append(filas[o.Padre], i)
		}
	}
	columnaDe := map[string][2]string{} // id de fila → tabla, columna
	tablaDe := map[string]ddl.Ref{}
	for i := range p.Objetos {
		o := &p.Objetos[i]
		if o.Estilo["shape"] != "swimlane" || o.Estilo["childLayout"] != "stackLayout" || o.Origen != "" || strings.TrimSpace(o.Etiqueta) == "" {
			continue
		}
		hs := filas[o.ID]
		if len(hs) == 0 {
			continue
		}
		t := ddl.Tabla{Nombre: strings.TrimSpace(o.Etiqueta)}
		ok := true
		for _, h := range hs {
			m := reColumna.FindStringSubmatch(p.Objetos[h].Etiqueta)
			if m == nil || p.Objetos[h].Origen != "" {
				ok = false
				break
			}
			t.Columnas = append(t.Columnas, ddl.Columna{Nombre: m[1], Tipo: m[2]})
		}
		if !ok {
			continue
		}
		o.Tipo = TipoTabla
		for k, h := range hs {
			p.Objetos[h].Tipo = TipoColumna
			columnaDe[p.Objetos[h].ID] = [2]string{o.ID, t.Columnas[k].Nombre}
		}
		tablaDe[o.ID] = t.Ref()
		p.Esquema.Tablas = append(p.Esquema.Tablas, t)
	}
	for i := range p.Objetos {
		o := &p.Objetos[i]
		if o.Tipo != TipoRelacion {
			continue
		}
		a, okA := columnaDe[o.Origen]
		b, okB := columnaDe[o.Destino]
		if !okA || !okB {
			continue
		}
		ca, cb := cardinal(o.Estilo["startArrow"]), cardinal(o.Estilo["endArrow"])
		if ca == "" || cb == "" || ca == "*" && cb == "*" {
			continue
		}
		// El extremo «muchos» lleva la clave foránea; en 1:1, el origen.
		if ca == "1" && cb == "*" {
			a, b = b, a
		}
		p.Esquema.ClavesForaneas = append(p.Esquema.ClavesForaneas, ddl.ClaveForanea{
			Tabla: tablaDe[a[0]], Columnas: []string{a[1]}, Referencia: tablaDe[b[0]], ColumnasRef: []string{b[1]},
		})
	}
}

func cardinal(flecha string) string {
	switch flecha {
	case "ERmany", "ERoneToMany", "ERzeroToMany":
		return "*"
	case "ERone", "ERmandOne", "ERzeroToOne":
		return "1"
	}
	return ""
}
