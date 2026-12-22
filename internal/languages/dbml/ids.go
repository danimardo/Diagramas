package dbml

import (
	"hash/fnv"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/diagrams"
)

// codificar escribe con %XX los caracteres que romperían la forma
// tipo:<esquema>.<nombre> (T017, R1-37): «.», «"», «%», el espacio y, por la
// misma razón, cualquier otro espacio o carácter de control, que el contrato
// de escena no admite en un identificador.
func codificar(s string) string {
	if !strings.ContainsFunc(s, necesitaCodigo) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		if !necesitaCodigo(r) {
			b.WriteRune(r)
			continue
		}
		var buf [utf8.UTFMax]byte
		n := utf8.EncodeRune(buf[:], r)
		for _, x := range buf[:n] {
			b.WriteByte('%')
			b.WriteString(strings.ToUpper(strconv.FormatUint(uint64(x)|0x100, 16)[1:]))
		}
	}
	return b.String()
}

func necesitaCodigo(r rune) bool {
	return r == '.' || r == '"' || r == '%' || unicode.IsSpace(r) || unicode.IsControl(r) || r == utf8.RuneError
}

// acotar mantiene el identificador dentro de diagrams.MaxID: si es más largo,
// conserva el principio y añade ~ y una huella FNV-1a de todo el texto.
func acotar(id string) diagrams.ID {
	if len(id) <= diagrams.MaxID {
		return diagrams.ID(id)
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(id))
	sufijo := "~" + strconv.FormatUint(uint64(h.Sum32()), 16)
	corte := diagrams.MaxID - len(sufijo)
	for corte > 0 && !utf8.RuneStart(id[corte]) {
		corte--
	}
	return diagrams.ID(id[:corte] + sufijo)
}

// componer forma tipo:<parte>.<parte>... con cada parte codificada.
func componer(tipo string, partes ...string) diagrams.ID {
	cod := make([]string, len(partes))
	for i, p := range partes {
		cod[i] = codificar(p)
	}
	return acotar(tipo + ":" + strings.Join(cod, "."))
}

// IDTabla devuelve tabla:<esquema>.<nombre>.
func IDTabla(esquema, nombre string) diagrams.ID { return componer("tabla", esquema, nombre) }

// IDColumna devuelve columna:<esquema>.<tabla>.<columna>.
func IDColumna(esquema, tabla, columna string) diagrams.ID {
	return componer("columna", esquema, tabla, columna)
}

// IDEnumeracion devuelve enum:<esquema>.<nombre>.
func IDEnumeracion(esquema, nombre string) diagrams.ID { return componer("enum", esquema, nombre) }

// IDRelacion devuelve relacion:<tabla origen>.<columnas>-><tabla destino>.<columnas>,
// con las columnas separadas por comas.
func IDRelacion(o, d Extremo) diagrams.ID {
	parte := func(e Extremo) string {
		cols := make([]string, len(e.Columnas))
		for i, c := range e.Columnas {
			cols[i] = codificar(c)
		}
		_, resto, _ := strings.Cut(string(e.Tabla), ":")
		return resto + "." + strings.Join(cols, ",")
	}
	return acotar("relacion:" + parte(o) + "->" + parte(d))
}

// TopesPrevios aplica los topes antes de invocar el analizador (VAL-003):
// el tamaño de la fuente y una cota del número de tablas obtenida por una
// lectura léxica de las líneas que empiezan por «Table».
func TopesPrevios(fuente string) error {
	if len(fuente) > diagrams.MaxFuente {
		return topeSuperado("fuente", diagrams.MaxFuente)
	}
	n := 0
	for linea := range strings.Lines(fuente) {
		l := strings.TrimLeft(linea, " \t")
		if len(l) > 5 && strings.EqualFold(l[:5], "table") && (l[5] == ' ' || l[5] == '\t' || l[5] == '"') {
			n++
			if n > MaxTablas {
				return topeSuperado("tablas", MaxTablas)
			}
		}
	}
	return nil
}
