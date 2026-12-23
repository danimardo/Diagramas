package dbml

import "regexp"

// reFichaRecords recorre la fuente sin comentarios: cadenas, expresiones,
// llaves, cabeceras «records [esquema.]nombre(» y los demás identificadores
// entre comillas, que pueden contener llaves.
var reFichaRecords = regexp.MustCompile(`'''(?s:.*?)'''|'(?:[^'\\]|\\.)*'|` + "`[^`]*`" +
	`|[{}]|(?i:\brecords)\s+(` + identPat + `)(?:\s*\.\s*(` + identPat + `))?\s*\(|` + identPat)

// NombresEnRecords localiza en bytes los tokens que escriben el nombre de la
// tabla en las cabeceras «records tabla(columnas)»: los que un renombrado debe
// actualizar (RF-055j). Los bloques escritos dentro de una tabla no la nombran
// y las cabeceras con el alias no cambian.
func NombresEnRecords(fuente string, t *Tabla) [][2]int {
	frag := sinComentarios(fuente)
	var out [][2]int
	profundidad := 0
	for _, x := range reFichaRecords.FindAllStringSubmatchIndex(frag, -1) {
		switch ficha := frag[x[0]:x[1]]; {
		case ficha == "{":
			profundidad++
		case ficha == "}":
			profundidad--
		case x[2] < 0 || profundidad != 0:
		case x[4] >= 0:
			if nombreDe(frag[x[2]:x[3]]) == t.Esquema && nombreDe(frag[x[4]:x[5]]) == t.Nombre {
				out = append(out, [2]int{x[4], x[5]})
			}
		default:
			// El alias tiene preferencia, como en los TableGroup.
			n := nombreDe(frag[x[2]:x[3]])
			if n != t.Alias && t.Esquema == esquemaPorDefecto && n == t.Nombre {
				out = append(out, [2]int{x[2], x[3]})
			}
		}
	}
	return out
}
