package dbml

import (
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
)

// Cambios mínimos de la fuente para «Actualizar el modelo» (015 RF-060b): lo
// que la matriz de edición gráfica no cubre. Como Editar, no modifican nada y
// sus posiciones van en unidades UTF-16. Quien los usa vuelve a analizar el
// resultado antes de aceptarlo.

// TieneComentarios indica si el tramo de la fuente contiene algún comentario.
func TieneComentarios(fuente string, r diagrams.Rango) bool {
	e := &editor{f: fuente}
	i, j := e.bytes(r)
	if e.err != nil {
		return true
	}
	return sinComentarios(fuente[i:j]) != fuente[i:j]
}

// AjustesDeColumna devuelve los ajustes escritos de una columna y si su bloque
// se puede reescribir sin perder nada: en una sola línea y sin comentarios.
func AjustesDeColumna(fuente string, m *Modelo, c *Columna) (items []string, varias, comentados bool, err error) {
	e := &editor{f: fuente, m: m}
	a := e.ajustesDe(c)
	if e.err != nil {
		return nil, false, false, e.err
	}
	if a.ini < 0 {
		return nil, false, false, nil
	}
	bloque := fuente[a.ini:a.fin]
	return a.items, strings.ContainsAny(bloque, "\r\n"), sinComentarios(bloque) != bloque, nil
}

// ReemplazarTipo sustituye el tipo escrito de una columna.
func ReemplazarTipo(fuente string, m *Modelo, tabla diagrams.ID, columna, escrito string) ([]Cambio, error) {
	e := &editor{f: fuente, m: m}
	i, loc := e.partesColumna(Edicion{Tabla: tabla, Columna: columna})
	if e.err != nil {
		return nil, e.err
	}
	c := e.cambio(i+loc[4], i+loc[5], escrito)
	return []Cambio{c}, e.err
}

// ReemplazarAjustes cambia en su sitio los ajustes cuya clave está en quitar
// por nuevo (vacío los quita); si no había ninguno, añade nuevo al final.
func ReemplazarAjustes(fuente string, m *Modelo, tabla diagrams.ID, columna string, quitar []string, nuevo string) ([]Cambio, error) {
	e := &editor{f: fuente, m: m}
	c := e.columna(e.tabla(tabla), columna)
	if e.err != nil {
		return nil, e.err
	}
	a := e.ajustesDe(c)
	if e.err != nil {
		return nil, e.err
	}
	var items []string
	puesto := nuevo == ""
	for _, it := range a.items {
		switch {
		case !slices.Contains(quitar, claveAjuste(it)):
			items = append(items, it)
		case !puesto:
			items, puesto = append(items, nuevo), true
		}
	}
	if !puesto {
		items = append(items, nuevo)
	}
	cambio := e.reescribir(a, items)
	return []Cambio{cambio}, e.err
}

// sangriaDe devuelve los espacios que preceden a la posición en su línea.
func sangriaDe(f string, p int) (string, bool) {
	a := p
	for a > 0 && (f[a-1] == ' ' || f[a-1] == '\t') {
		a--
	}
	return f[a:p], a == 0 || f[a-1] == '\n'
}

// InsertarColumna escribe una línea de columna detrás de la última definida
// en la propia tabla, con su misma sangría.
func InsertarColumna(fuente string, m *Modelo, tabla diagrams.ID, c ColumnaNueva, ajustesNuevos []string) ([]Cambio, error) {
	e := &editor{f: fuente, m: m}
	t := e.tabla(tabla)
	if e.err != nil {
		return nil, e.err
	}
	if !nombreValido(c.Nombre) || c.TipoDato == "" || strings.ContainsAny(c.TipoDato, "\r\n") {
		return nil, noValida("columna")
	}
	linea := identificador(c.Nombre) + " " + c.TipoDato
	if len(ajustesNuevos) > 0 {
		linea += " [" + strings.Join(ajustesNuevos, ", ") + "]"
	}
	ti, tj := e.bytes(t.Rango)
	ultima := -1
	sangria := "  "
	for k := range t.Columnas {
		i, j := e.bytes(t.Columnas[k].Rango)
		if i >= ti && j <= tj && j > ultima {
			ultima = j
			if s, sola := sangriaDe(fuente, i); sola {
				sangria = s
			}
		}
	}
	nl := FinDeLinea(fuente)
	if ultima >= 0 {
		// Al final de su línea, detrás de un posible comentario.
		if k := strings.IndexByte(fuente[ultima:tj], '\n'); k >= 0 && !strings.Contains(sinComentarios(fuente[ultima:ultima+k]), "}") {
			p := ultima + k + 1
			cambio := e.cambio(p, p, sangria+linea+nl)
			return []Cambio{cambio}, e.err
		}
	}
	cambio := e.antesDelCierre(ti, tj, sangria+linea+nl)
	return []Cambio{cambio}, e.err
}

// antesDelCierre inserta líneas completas antes de la llave que cierra el
// bloque [i, j).
func (e *editor) antesDelCierre(i, j int, lineas string) Cambio {
	cierre := i + strings.LastIndexByte(sinComentarios(e.f[i:j]), '}')
	if cierre < i {
		e.fallo("tabla")
		return Cambio{}
	}
	if s, sola := sangriaDe(e.f, cierre); sola {
		p := cierre - len(s)
		return e.cambio(p, p, lineas)
	}
	return e.cambio(cierre, cierre, FinDeLinea(e.f)+lineas)
}

var reIndices = regexp.MustCompile(`(?i)\bindexes\s*\{`)

// InsertarIndice añade una línea al bloque «indexes» de la tabla, o crea el
// bloque al final de ella.
func InsertarIndice(fuente string, m *Modelo, tabla diagrams.ID, columnas []string, nombre string, unico bool) ([]Cambio, error) {
	e := &editor{f: fuente, m: m}
	t := e.tabla(tabla)
	if e.err != nil {
		return nil, e.err
	}
	cols := make([]string, len(columnas))
	for i, c := range columnas {
		e.columna(t, c)
		cols[i] = identificador(c)
	}
	if e.err != nil || len(cols) == 0 || (nombre != "" && !nombreValido(nombre)) {
		return nil, noValida("indice")
	}
	linea := "(" + strings.Join(cols, ", ") + ")"
	var a []string
	if nombre != "" {
		a = append(a, "name: '"+strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(nombre)+"'")
	}
	if unico {
		a = append(a, "unique")
	}
	if len(a) > 0 {
		linea += " [" + strings.Join(a, ", ") + "]"
	}
	nl := FinDeLinea(fuente)
	ti, tj := e.bytes(t.Rango)
	limpio := sinComentarios(fuente[ti:tj])
	if loc := reIndices.FindStringIndex(limpio); loc != nil {
		cierre := finDeBloque(limpio, loc[1]-1)
		if cierre < 0 {
			return nil, noValida("indices")
		}
		c := e.antesDelCierre(ti, ti+cierre+1, "    "+linea+nl)
		return []Cambio{c}, e.err
	}
	c := e.antesDelCierre(ti, tj, nl+"  indexes {"+nl+"    "+linea+nl+"  }"+nl)
	return []Cambio{c}, e.err
}

// finDeBloque devuelve la posición de la llave que cierra la abierta en desde,
// sin contar las de cadenas e identificadores.
func finDeBloque(s string, desde int) int {
	nivel, comilla := 0, byte(0)
	for i := desde; i < len(s); i++ {
		switch ch := s[i]; {
		case comilla != 0 && ch == '\\':
			i++
		case comilla != 0:
			if ch == comilla {
				comilla = 0
			}
		case ch == '\'' || ch == '"' || ch == '`':
			comilla = ch
		case ch == '{':
			nivel++
		case ch == '}':
			if nivel--; nivel == 0 {
				return i
			}
		}
	}
	return -1
}

// BorrarIndice quita la línea de un índice; si tenía un comentario detrás, se
// conserva.
func BorrarIndice(fuente string, m *Modelo, r diagrams.Rango) ([]Cambio, error) {
	e := &editor{f: fuente, m: m}
	i, j := e.bytes(r)
	if e.err != nil {
		return nil, e.err
	}
	a, b := e.entrada(i, j)
	c := e.cambio(a, b, "")
	return []Cambio{c}, e.err
}

// InsertarRef añade al final una relación N:1 con nombre y acciones opcionales.
func InsertarRef(fuente string, m *Modelo, nombre string, origen, destino Extremo, acciones []string) ([]Cambio, error) {
	e := &editor{f: fuente, m: m}
	o, d := e.referencia(origen), e.referencia(destino)
	if e.err != nil {
		return nil, e.err
	}
	linea := "Ref"
	if reIdentSimple.MatchString(nombre) {
		linea += " " + nombre
	}
	linea += ": " + o + " > " + d
	if len(acciones) > 0 {
		linea += " [" + strings.Join(acciones, ", ") + "]"
	}
	nl := FinDeLinea(fuente)
	if fuente != "" && !strings.HasSuffix(fuente, "\n") {
		linea = nl + linea
	}
	c := e.cambio(len(fuente), len(fuente), linea+nl)
	return []Cambio{c}, e.err
}
