package sequence

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"diagramas/internal/diagrams"
)

// Códigos de diagnóstico de 007 (contracts/servicios.md). Sin texto libre:
// los parámetros son datos acotados.
const (
	CodigoLineaNoReconocida       = "SEQ-LINEA-NO-RECONOCIDA"
	CodigoFinSinBloque            = "SEQ-FIN-SIN-BLOQUE"
	CodigoBloqueSinCerrar         = "SEQ-BLOQUE-SIN-CERRAR"
	CodigoRamaSinBloque           = "SEQ-RAMA-SIN-BLOQUE"
	CodigoDirectivaRechazada      = "SEQ-DIRECTIVA-RECHAZADA"
	CodigoTipoNoAdmitido          = "SEQ-TIPO-NO-ADMITIDO"
	CodigoFaltaCabecera           = "SEQ-FALTA-CABECERA"
	CodigoFaltaFin                = "SEQ-FALTA-FIN"
	CodigoDesactivacionSinActivar = "SEQ-DESACTIVACION-SIN-ACTIVACION"
	CodigoFlechaNoAdmitida        = "SEQ-FLECHA-NO-ADMITIDA"
	CodigoConstruccionIgnorada    = "SEQ-CONSTRUCCION-IGNORADA"
	CodigoRetornoSinActivacion    = "SEQ-RETORNO-SIN-ACTIVACION"
	CodigoSinTexto                = "SEQ-MENSAJE-SIN-TEXTO"
)

// Topes del analizador (VAL-003). El tope de elementos de la escena es el
// de 003 (diagrams.MaxElementos).
const (
	MaxAnidamiento = 64
	MaxLineas      = 200000
)

// Linea es una línea de la fuente ya recortada, con su posición.
type Linea struct {
	Numero int
	Texto  string // sin espacios en los extremos ni \r
	desde  int    // UTF-16 del primer carácter de Texto
}

// Lineas divide la fuente en líneas recortadas con posiciones UTF-16.
func Lineas(fuente string) []Linea {
	var out []Linea
	u := 0
	for i, crudo := range strings.Split(fuente, "\n") {
		sin := strings.TrimRight(crudo, "\r")
		izquierda := strings.TrimLeftFunc(strings.TrimPrefix(sin, "\ufeff"), unicode.IsSpace)
		izq := len(sin) - len(izquierda)
		texto := strings.TrimRightFunc(izquierda, unicode.IsSpace)
		out = append(out, Linea{Numero: i + 1, Texto: texto, desde: u + utf16Len(sin[:izq])})
		u += utf16Len(crudo) + 1
	}
	return out
}

func utf16Len(s string) int {
	n := 0
	for _, r := range s {
		if r == utf8.RuneError {
			n++
			continue
		}
		n += utf16.RuneLen(r)
	}
	return n
}

// Pos devuelve la posición de la línea completa.
func (l Linea) Pos() Pos {
	return Pos{Linea: l.Numero, Rango: diagrams.Rango{Desde: l.desde, Hasta: l.desde + utf16Len(l.Texto)}}
}

// Sub devuelve la posición de los bytes [a, b) de Texto.
func (l Linea) Sub(a, b int) Pos {
	a = min(max(a, 0), len(l.Texto))
	b = min(max(b, a), len(l.Texto))
	ini := l.desde + utf16Len(l.Texto[:a])
	return Pos{Linea: l.Numero, Rango: diagrams.Rango{Desde: ini, Hasta: ini + utf16Len(l.Texto[a:b])}}
}

// Diag compone un diagnóstico con rango.
func Diag(codigo string, g diagrams.Gravedad, c diagrams.Clase, p Pos, params map[string]string) diagrams.Diagnostico {
	r := p.Rango
	return diagrams.Diagnostico{Codigo: codigo, Gravedad: g, Clase: c, Rango: &r, Parametros: params}
}

// Recorte acota un parámetro de diagnóstico.
func Recorte(s string) string {
	if len(s) <= 64 {
		return s
	}
	i := 64
	for i > 0 && !utf8.RuneStart(s[i]) {
		i--
	}
	return s[:i]
}

// Resultado de analizar una fuente. Secuencia es nil si la fuente no es una
// secuencia admitida.
type Resultado struct {
	Secuencia    *Secuencia
	Diagnosticos []diagrams.Diagnostico
}

// TieneErrores indica si algún diagnóstico es un error.
func (r Resultado) TieneErrores() bool {
	for _, d := range r.Diagnosticos {
		if d.Gravedad == diagrams.Error {
			return true
		}
	}
	return false
}

type marco struct {
	f       *Fragmento
	destino *[]Paso
}

// Constructor reúne la lógica común de los tres analizadores: pila de
// fragmentos, ramas, activaciones y diagnósticos.
type Constructor struct {
	S      *Secuencia
	Diags  []diagrams.Diagnostico
	pila   []marco
	raiz   *[]Paso
	activa map[string]int
	// topeAvisado evita repetir el diagnóstico de anidamiento.
	topeAvisado bool
}

// NuevoConstructor empieza una secuencia vacía de la sintaxis dada.
func NuevoConstructor(s Sintaxis, fuente string) *Constructor {
	sec := &Secuencia{Sintaxis: s, Rango: diagrams.Rango{Desde: 0, Hasta: utf16Len(fuente)}}
	return &Constructor{S: sec, raiz: &sec.Pasos, activa: map[string]int{}}
}

// Diagnostico añade un diagnóstico.
func (c *Constructor) Diagnostico(codigo string, g diagrams.Gravedad, cl diagrams.Clase, p Pos, params map[string]string) {
	c.Diags = append(c.Diags, Diag(codigo, g, cl, p, params))
}

// NoReconocida marca una línea que no encaja con ninguna construcción.
func (c *Constructor) NoReconocida(l Linea) {
	c.Diagnostico(CodigoLineaNoReconocida, diagrams.Error, diagrams.Sintaxis, l.Pos(), nil)
}

func (c *Constructor) destino() *[]Paso {
	if n := len(c.pila); n > 0 {
		return c.pila[n-1].destino
	}
	return c.raiz
}

// Profundidad devuelve el número de fragmentos abiertos.
func (c *Constructor) Profundidad() int { return len(c.pila) }

// Abierto devuelve el fragmento abierto más interno, o nil.
func (c *Constructor) Abierto() *Fragmento {
	if n := len(c.pila); n > 0 {
		return c.pila[n-1].f
	}
	return nil
}

// Agregar añade un paso en el bloque abierto y comprueba las desactivaciones.
func (c *Constructor) Agregar(p Paso) {
	switch v := p.(type) {
	case *Mensaje:
		c.S.Asegurar(v.Origen, v.Pos)
		c.S.Asegurar(v.Destino, v.Pos)
		if v.Activa {
			c.activa[v.Destino]++
		}
		if v.Desactiva {
			c.desactivar(v.Origen, v.Pos)
		}
	case *Orden:
		c.S.Asegurar(v.Participante, v.Pos)
		if v.Activar {
			c.activa[v.Participante]++
		} else {
			c.desactivar(v.Participante, v.Pos)
		}
	case *Nota:
		for _, a := range v.Participantes {
			c.S.Asegurar(a, v.Pos)
		}
	}
	d := c.destino()
	*d = append(*d, p)
}

func (c *Constructor) desactivar(p string, pos Pos) {
	if c.activa[p] == 0 {
		c.Diagnostico(CodigoDesactivacionSinActivar, diagrams.Advertencia, diagrams.Semantica, pos, map[string]string{"participante": Recorte(p)})
		return
	}
	c.activa[p]--
}

// Activas devuelve cuántas activaciones abiertas tiene un participante.
func (c *Constructor) Activas(p string) int { return c.activa[p] }

// Abrir añade un fragmento y lo deja abierto. Devuelve false si supera el
// tope de anidamiento; entonces el fragmento se añade sin abrir.
func (c *Constructor) Abrir(f *Fragmento) bool {
	if len(c.pila) >= MaxAnidamiento {
		if !c.topeAvisado {
			c.Diagnostico(diagrams.CodigoTopeSuperado, diagrams.Error, diagrams.Sintaxis, f.Pos,
				map[string]string{"campo": "anidamiento", "maximo": strconv.Itoa(MaxAnidamiento)})
			c.topeAvisado = true
		}
		return false
	}
	d := c.destino()
	*d = append(*d, f)
	c.pila = append(c.pila, marco{f: f, destino: &f.Pasos})
	return true
}

// Rama abre una rama en el fragmento abierto. Devuelve false si no hay
// fragmento abierto.
func (c *Constructor) Rama(r *Rama) bool {
	n := len(c.pila)
	if n == 0 {
		return false
	}
	f := c.pila[n-1].f
	f.Ramas = append(f.Ramas, r)
	c.pila[n-1].destino = &r.Pasos
	return true
}

// Cerrar cierra el fragmento abierto. Devuelve false si no hay ninguno.
func (c *Constructor) Cerrar() bool {
	if len(c.pila) == 0 {
		return false
	}
	c.pila = c.pila[:len(c.pila)-1]
	return true
}

// Terminar marca los fragmentos sin cerrar y devuelve el resultado.
func (c *Constructor) Terminar() Resultado {
	for _, m := range c.pila {
		c.Diagnostico(CodigoBloqueSinCerrar, diagrams.Error, diagrams.Sintaxis, m.f.Pos, map[string]string{"bloque": string(m.f.Tipo)})
	}
	c.pila = nil
	return Resultado{Secuencia: c.S, Diagnosticos: c.Diags}
}

// SepararLista divide «A, B» en nombres recortados y no vacíos.
func SepararLista(s string) []string {
	var out []string
	for x := range strings.SplitSeq(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// PalabraClave indica si linea empieza por kw (sin distinguir mayúsculas)
// seguida de fin o de un separador, y devuelve el resto recortado.
func PalabraClave(linea, kw string) (string, bool) {
	if len(linea) < len(kw) || !strings.EqualFold(linea[:len(kw)], kw) {
		return "", false
	}
	resto := linea[len(kw):]
	if resto == "" {
		return "", true
	}
	r, _ := utf8.DecodeRuneInString(resto)
	if r == ' ' || r == '\t' || r == ':' {
		return strings.TrimSpace(resto), true
	}
	return "", false
}
