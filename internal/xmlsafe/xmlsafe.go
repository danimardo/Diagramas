// Package xmlsafe revisa un documento XML por tokens con encoding/xml antes
// de entregarlo a un motor (008 R-001, T004 y T015). Rechaza las
// declaraciones DOCTYPE y ENTITY, de modo que nunca se resuelven entidades
// externas ni internas, y aplica los topes de VAL-003 (tamaño, profundidad y
// número de elementos). Devuelve el árbol de elementos con sus rangos en
// bytes y en unidades UTF-16, que son la fuente de los rangos de los
// diagnósticos: el motor JS solo valida y modela.
//
// No depende de ningún lenguaje: 008 (BPMN) y 011 (Draw.io) traducen los
// motivos a sus propios códigos de diagnóstico.
package xmlsafe

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// Motivo de un rechazo.
type Motivo string

// Motivos de rechazo.
const (
	// MotivoDTD: declaración DOCTYPE (con o sin entidades internas o externas).
	MotivoDTD Motivo = "dtd"
	// MotivoEntidad: declaración ENTITY fuera de un DOCTYPE.
	MotivoEntidad Motivo = "entidad"
	// MotivoTamano: la fuente supera Topes.Bytes.
	MotivoTamano Motivo = "tamano"
	// MotivoProfundidad: un elemento supera Topes.Profundidad.
	MotivoProfundidad Motivo = "profundidad"
	// MotivoElementos: el documento supera Topes.Elementos.
	MotivoElementos Motivo = "elementos"
	// MotivoSintaxis: el XML no está bien formado (incluye referencias a
	// entidades no predefinidas).
	MotivoSintaxis Motivo = "sintaxis"
	// MotivoCodificacion: UTF-8 no válido o codificación declarada distinta
	// de UTF-8 e ISO-8859-1.
	MotivoCodificacion Motivo = "codificacion"
	// MotivoCaracter: un carácter no cabe en la codificación declarada.
	MotivoCaracter Motivo = "caracter"
)

// Topes de la revisión.
type Topes struct {
	Bytes       int
	Profundidad int
	Elementos   int
}

// TopesPorOmision son los de VAL-003 (008 R-001).
var TopesPorOmision = Topes{Bytes: 16 << 20, Profundidad: 64, Elementos: 25000}

// Error es un rechazo de la revisión. Desde y Hasta son bytes de la fuente;
// RangoUTF16 los da en unidades UTF-16. No lleva texto de la fuente.
type Error struct {
	Motivo       Motivo
	Desde, Hasta int
	RangoUTF16   Rango
	// Tope superado, para los motivos de tope.
	Tope int
	// Codificacion declarada, para MotivoCodificacion (acotada).
	Codificacion string
	// Caracter que no cabe, para MotivoCaracter.
	Caracter string
}

func (e *Error) Error() string {
	return "xmlsafe: " + string(e.Motivo) + " en " + strconv.Itoa(e.Desde)
}

// Rango en unidades UTF-16, [Desde, Hasta).
type Rango struct {
	Desde, Hasta int
}

// Atributo de un elemento, con el espacio de nombres resuelto.
type Atributo struct {
	Espacio, Local, Valor string
}

// Nodo es un elemento del documento.
type Nodo struct {
	// Espacio es el URI resuelto; Prefijo, el prefijo tal como se escribió.
	Espacio, Prefijo, Local string
	Atributos               []Atributo
	// Desde es el byte de «<»; FinApertura, el byte siguiente al «>» de la
	// etiqueta de apertura; Hasta, el siguiente al de cierre.
	Desde, FinApertura, Hasta int
	// Rango es [Desde, Hasta) en unidades UTF-16.
	Rango       Rango
	AutoCerrado bool
	// Padre es el índice del padre en Documento.Nodos, o -1.
	Padre       int
	Profundidad int
	// Texto es el texto directo del elemento sin espacios en los extremos.
	Texto string
}

// Atributo devuelve el valor de un atributo; espacio vacío es sin espacio.
func (n *Nodo) Atributo(espacio, local string) string {
	for _, a := range n.Atributos {
		if a.Espacio == espacio && a.Local == local {
			return a.Valor
		}
	}
	return ""
}

// Documento revisado.
type Documento struct {
	Fuente string
	Nodos  []Nodo
	porID  map[string]int
	lineas []int // byte de inicio de cada línea
	conv   conversor
}

// PorID devuelve el índice del primer nodo con ese atributo id sin espacio.
func (d *Documento) PorID(id string) (int, bool) {
	i, ok := d.porID[id]
	return i, ok
}

// UTF16 convierte un byte de la fuente (inicio de runa) en unidades UTF-16.
// Es lineal en la distancia al byte pedido anteriormente: las llamadas en
// orden creciente recorren la fuente una sola vez. No es seguro para uso
// concurrente.
func (d *Documento) UTF16(b int) int {
	return d.conv.a(b)
}

// Linea devuelve la línea (base 1) de un byte de la fuente.
func (d *Documento) Linea(b int) int {
	lo, hi := 0, len(d.lineas)-1
	for lo < hi {
		m := (lo + hi + 1) / 2
		if d.lineas[m] <= b {
			lo = m
		} else {
			hi = m - 1
		}
	}
	return lo + 1
}

// InicioLinea devuelve el byte de inicio de una línea (base 1).
func (d *Documento) InicioLinea(l int) int {
	if l < 1 || l > len(d.lineas) {
		return -1
	}
	return d.lineas[l-1]
}

// conversor pasa bytes a UTF-16 avanzando de forma monótona; si se pide un
// byte anterior vuelve a empezar.
type conversor struct {
	s    string
	b, u int
}

func (c *conversor) a(b int) int {
	if b < c.b {
		c.b, c.u = 0, 0
	}
	b = min(b, len(c.s))
	for c.b < b {
		r, n := utf8.DecodeRuneInString(c.s[c.b:])
		if r == utf8.RuneError {
			c.u++
		} else {
			c.u += utf16.RuneLen(r)
		}
		c.b += n
	}
	return c.u
}

var reCodificacion = regexp.MustCompile(`(?s)^\s*<\?xml[^>]*?encoding\s*=\s*["']([^"']*)["']`)

func latin1(c string) bool {
	switch strings.ToLower(c) {
	case "iso-8859-1", "iso8859-1", "iso_8859-1", "latin1", "latin-1", "l1", "iso-ir-100", "cp819", "ibm819":
		return true
	}
	return false
}

func utf8Nombre(c string) bool {
	switch strings.ToLower(c) {
	case "utf-8", "utf8":
		return true
	}
	return false
}

func acotar(s string) string {
	if len(s) > 32 {
		s = s[:32]
	}
	return strings.ToValidUTF8(s, "")
}

// Decodificar convierte los bytes de un archivo XML en texto: UTF-8 (con o
// sin BOM) o ISO-8859-1 declarada, con conversión propia. Rechaza UTF-16,
// UTF-8 no válido y cualquier otra codificación con MotivoCodificacion.
func Decodificar(datos []byte) (string, error) {
	if bytes.HasPrefix(datos, []byte{0xFE, 0xFF}) || bytes.HasPrefix(datos, []byte{0xFF, 0xFE}) {
		return "", &Error{Motivo: MotivoCodificacion, Codificacion: "UTF-16"}
	}
	datos = bytes.TrimPrefix(datos, []byte{0xEF, 0xBB, 0xBF})
	c := ""
	if m := reCodificacion.FindSubmatch(datos[:min(len(datos), 512)]); m != nil {
		c = string(m[1])
	}
	switch {
	case c == "" || utf8Nombre(c):
		if !utf8.Valid(datos) {
			return "", &Error{Motivo: MotivoCodificacion, Codificacion: "UTF-8"}
		}
		return string(datos), nil
	case latin1(c):
		var b strings.Builder
		b.Grow(len(datos) + len(datos)/8)
		for _, x := range datos {
			b.WriteRune(rune(x))
		}
		return b.String(), nil
	}
	return "", &Error{Motivo: MotivoCodificacion, Codificacion: acotar(c)}
}

// Codificar convierte el texto en los bytes del archivo según su declaración:
// ISO-8859-1 si la declara y UTF-8 en los demás casos. Es la inversa de
// Decodificar. Un carácter que no cabe se rechaza con MotivoCaracter.
func Codificar(texto string) ([]byte, error) {
	desde, hasta, ok := DeclaracionLatin1(texto)
	if !ok {
		return []byte(texto), nil
	}
	out := make([]byte, 0, len(texto))
	for i, x := range texto {
		if x > 0xFF {
			return nil, &Error{Motivo: MotivoCaracter, Desde: i, Hasta: i + utf8.RuneLen(x), Codificacion: acotar(texto[desde:hasta]), Caracter: string(x)}
		}
		out = append(out, byte(x)) //nolint:gosec // x <= 0xFF, comprobado arriba
	}
	return out, nil
}

// DeclaracionLatin1 devuelve los bytes [desde, hasta) del nombre de la
// codificación si la declaración XML dice ISO-8859-1.
func DeclaracionLatin1(texto string) (desde, hasta int, ok bool) {
	m := reCodificacion.FindStringSubmatchIndex(texto[:min(len(texto), 512)])
	if m == nil || !latin1(texto[m[2]:m[3]]) {
		return 0, 0, false
	}
	return m[2], m[3], true
}

var errCodificacion = errors.New("codificación no admitida")

// Revisar comprueba la fuente, ya en texto, y devuelve su árbol. Una
// declaración ISO-8859-1 se admite porque el texto ya está decodificado
// (Decodificar); cualquier otra distinta de UTF-8 se rechaza.
func Revisar(fuente string, t Topes) (*Documento, error) {
	d := &Documento{Fuente: fuente, porID: map[string]int{}, conv: conversor{s: fuente}}
	if len(fuente) > t.Bytes {
		return nil, d.error(MotivoTamano, 0, 0, t.Bytes)
	}
	if !utf8.ValidString(fuente) {
		i := 0
		for i < len(fuente) {
			r, n := utf8.DecodeRuneInString(fuente[i:])
			if r == utf8.RuneError && n == 1 {
				break
			}
			i += n
		}
		return nil, d.error(MotivoCodificacion, i, i, 0)
	}
	d.lineas = append(d.lineas, 0)
	for i := range len(fuente) {
		if fuente[i] == '\n' {
			d.lineas = append(d.lineas, i+1)
		}
	}
	if err := d.recorrer(t); err != nil {
		return nil, err
	}
	return d, nil
}

func (d *Documento) error(m Motivo, desde, hasta, tope int) *Error {
	c := conversor{s: d.Fuente}
	u := c.a(desde)
	return &Error{Motivo: m, Desde: desde, Hasta: hasta, Tope: tope, RangoUTF16: Rango{u, c.a(hasta)}}
}

func (d *Documento) recorrer(t Topes) error {
	dec := xml.NewDecoder(strings.NewReader(d.Fuente))
	dec.Strict = true
	codificacion := ""
	dec.CharsetReader = func(c string, r io.Reader) (io.Reader, error) {
		if latin1(c) {
			return r, nil
		}
		codificacion = acotar(c)
		return nil, errCodificacion
	}
	var pila []int
	raices := 0
	for {
		antes := int(dec.InputOffset())
		tok, err := dec.Token()
		despues := int(dec.InputOffset())
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if codificacion != "" {
				e := d.error(MotivoCodificacion, antes, antes, 0)
				e.Codificacion = codificacion
				return e
			}
			return d.error(MotivoSintaxis, antes, max(antes, min(despues, len(d.Fuente))), 0)
		}
		switch x := tok.(type) {
		case xml.Directive:
			s := strings.TrimLeft(string(x), " \t\r\n")
			switch {
			case strings.HasPrefix(s, "DOCTYPE"):
				return d.error(MotivoDTD, antes, despues, 0)
			case strings.HasPrefix(s, "ENTITY"):
				return d.error(MotivoEntidad, antes, despues, 0)
			}
			// Cualquier otra declaración (ELEMENT, ATTLIST…) tampoco se admite.
			return d.error(MotivoDTD, antes, despues, 0)
		case xml.StartElement:
			if len(pila) == 0 {
				raices++
				if raices > 1 {
					return d.error(MotivoSintaxis, antes, despues, 0)
				}
			}
			if len(pila)+1 > t.Profundidad {
				return d.error(MotivoProfundidad, antes, despues, t.Profundidad)
			}
			if len(d.Nodos)+1 > t.Elementos {
				return d.error(MotivoElementos, antes, despues, t.Elementos)
			}
			n, ok := d.nodo(x, antes, despues, pila)
			if !ok {
				return d.error(MotivoSintaxis, antes, despues, 0)
			}
			d.Nodos = append(d.Nodos, n)
			i := len(d.Nodos) - 1
			if id := n.Atributo("", "id"); id != "" {
				if _, ya := d.porID[id]; !ya {
					d.porID[id] = i
				}
			}
			pila = append(pila, i)
		case xml.EndElement:
			i := pila[len(pila)-1]
			pila = pila[:len(pila)-1]
			n := &d.Nodos[i]
			n.Hasta = despues
			n.AutoCerrado = despues == n.FinApertura
			n.Rango.Hasta = d.conv.a(despues)
			n.Texto = strings.TrimSpace(n.Texto)
		case xml.CharData:
			if len(pila) == 0 {
				if len(bytes.TrimSpace(x)) > 0 {
					return d.error(MotivoSintaxis, antes, despues, 0)
				}
				continue
			}
			d.Nodos[pila[len(pila)-1]].Texto += string(x)
		}
	}
	if raices == 0 {
		return d.error(MotivoSintaxis, 0, 0, 0)
	}
	return nil
}

func (d *Documento) nodo(x xml.StartElement, antes, despues int, pila []int) (Nodo, bool) {
	n := Nodo{Espacio: x.Name.Space, Local: x.Name.Local, Desde: antes, FinApertura: despues, Padre: -1, Profundidad: len(pila) + 1}
	if len(pila) > 0 {
		n.Padre = pila[len(pila)-1]
	}
	// El prefijo se lee de la fuente: «<p:nombre».
	if q := d.Fuente[antes+1 : despues]; true {
		fin := strings.IndexAny(q, " \t\r\n/>")
		if fin < 0 {
			fin = len(q)
		}
		if p, _, ok := strings.Cut(q[:fin], ":"); ok {
			n.Prefijo = p
		}
	}
	vistos := make(map[xml.Name]bool, len(x.Attr))
	for _, a := range x.Attr {
		if vistos[a.Name] {
			return n, false
		}
		vistos[a.Name] = true
		n.Atributos = append(n.Atributos, Atributo{Espacio: a.Name.Space, Local: a.Name.Local, Valor: a.Value})
	}
	n.Rango.Desde = d.conv.a(antes)
	return n, true
}
