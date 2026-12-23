package dbml

import (
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
)

// reFichaRecords recorre la fuente sin comentarios: cadenas, expresiones,
// llaves, cabeceras «records [[esquema.]nombre](», bloques sin lista de
// columnas «records {» y los demás identificadores entre comillas, que pueden
// contener llaves.
var reFichaRecords = regexp.MustCompile(`'''(?s:.*?)'''|'(?:[^'\\]|\\.)*'|` + "`[^`]*`" +
	`|(?i:\brecords)(?:\s+(` + identPat + `)(?:\s*\.\s*(` + identPat + `))?)?\s*\(` +
	`|((?i:\brecords)(?:\s*\[[^\]]*\])?\s*\{)` +
	`|[{}]|` + identPat)

// bloqueRecords es un bloque «records» de la fuente, en bytes.
type bloqueRecords struct {
	// tabla es la que recibe las filas: la nombrada en la cabecera o, si el
	// bloque está dentro de una tabla, esa.
	tabla *Tabla
	// nombre es el token de la cabecera que escribe el nombre de la tabla;
	// vacío si está dentro de ella o la cabecera usa el alias. fuera indica
	// que el bloque está escrito fuera de las tablas.
	nombre [2]int
	fuera  bool
	// columnas son los tokens de la lista de columnas; sinLista indica que el
	// bloque no la tiene y abarca todas, y conFilas, que tiene datos.
	columnas           [][2]int
	sinLista, conFilas bool
}

// bloquesRecords localiza los bloques «records» de las tablas del modelo.
func bloquesRecords(fuente string, m *Modelo) []bloqueRecords {
	e := &editor{f: fuente, m: m}
	frag := sinComentarios(fuente)
	// nombrada devuelve la tabla de una cabecera escrita fuera de las tablas.
	// El alias tiene preferencia, como en los TableGroup.
	nombrada := func(x []int) (*Tabla, [2]int) {
		primero := nombreDe(frag[x[2]:x[3]])
		for i := range m.Tablas {
			t := &m.Tablas[i]
			switch {
			case x[4] >= 0:
				if primero == t.Esquema && nombreDe(frag[x[4]:x[5]]) == t.Nombre {
					return t, [2]int{x[4], x[5]}
				}
			case t.Alias != "" && primero == t.Alias:
				return t, [2]int{}
			}
		}
		if x[4] >= 0 {
			return nil, [2]int{}
		}
		if t, ok := m.Tabla(IDTabla(esquemaPorDefecto, primero)); ok {
			return t, [2]int{x[2], x[3]}
		}
		return nil, [2]int{}
	}
	contenedora := func(pos int) *Tabla {
		for i := range m.Tablas {
			if a, b := e.bytes(m.Tablas[i].Rango); a <= pos && pos < b {
				return &m.Tablas[i]
			}
		}
		return nil
	}
	var out []bloqueRecords
	profundidad := 0
	for _, x := range reFichaRecords.FindAllStringSubmatchIndex(frag, -1) {
		var b bloqueRecords
		switch ficha := frag[x[0]:x[1]]; {
		case ficha == "{":
			profundidad++
			continue
		case ficha == "}":
			profundidad--
			continue
		case x[6] >= 0: // «records {»
			profundidad++
			if profundidad != 2 {
				continue
			}
			b = bloqueRecords{tabla: contenedora(x[0]), sinLista: true,
				conFilas: !strings.HasPrefix(strings.TrimSpace(frag[x[1]:]), "}")}
		case !strings.HasSuffix(ficha, "("):
			continue
		case profundidad == 0 && x[2] >= 0:
			b.tabla, b.nombre = nombrada(x)
			b.fuera = true
			b.columnas = listaDeColumnas(frag, x[1])
		case profundidad == 1 && x[2] < 0:
			b.tabla = contenedora(x[0])
			b.columnas = listaDeColumnas(frag, x[1])
		default:
			continue
		}
		if b.tabla != nil {
			out = append(out, b)
		}
	}
	return out
}

// listaDeColumnas devuelve los tokens de la lista que empieza en desde.
func listaDeColumnas(frag string, desde int) [][2]int {
	var out [][2]int
	for _, x := range reFicha.FindAllStringIndex(frag[desde:], -1) {
		ficha := frag[desde+x[0] : desde+x[1]]
		if ficha == ")" {
			break
		}
		if esIdentificador(ficha) {
			out = append(out, [2]int{desde + x[0], desde + x[1]})
		}
	}
	return out
}

// NombresEnRecords localiza en bytes los tokens que escriben el nombre de la
// tabla en las cabeceras «records tabla(columnas)»: los que un renombrado debe
// actualizar (RF-055j). Los bloques escritos dentro de una tabla no la nombran
// y las cabeceras con el alias no cambian.
func NombresEnRecords(fuente string, m *Modelo, t *Tabla) [][2]int {
	var out [][2]int
	for _, b := range bloquesRecords(fuente, m) {
		if b.tabla.ID == t.ID && b.nombre != [2]int{} {
			out = append(out, b.nombre)
		}
	}
	return out
}

// nombra indica si la lista de columnas del bloque contiene el nombre.
func (b *bloqueRecords) nombra(fuente, columna string) bool {
	return slices.ContainsFunc(b.columnas, func(k [2]int) bool { return nombreDe(fuente[k[0]:k[1]]) == columna })
}

// BorradoConRecords indica si el borrado dejaría filas de «records» sin tabla
// o sin columna (RF-055l). Los bloques escritos dentro de la tabla que se
// borra se van con ella.
func BorradoConRecords(fuente string, m *Modelo, op Edicion) bool {
	t, ok := m.Tabla(op.Tabla)
	if !ok {
		return false
	}
	var reciben map[diagrams.ID]bool
	switch op.Operacion {
	case OpBorrarTabla:
		return slices.ContainsFunc(bloquesRecords(fuente, m), func(b bloqueRecords) bool { return b.fuera && b.tabla.ID == t.ID })
	case OpBorrarColumna:
		i := slices.IndexFunc(t.Columnas, func(c Columna) bool { return c.Nombre == op.Columna })
		if i < 0 {
			return false
		}
		reciben = m.TablasConColumna(&t.Columnas[i])
	default:
		return false
	}
	return slices.ContainsFunc(bloquesRecords(fuente, m), func(b bloqueRecords) bool {
		return reciben[b.tabla.ID] && (b.sinLista && b.conFilas || b.nombra(fuente, op.Columna))
	})
}
