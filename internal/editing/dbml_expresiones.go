package editing

import (
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/languages/dbml"
	"diagramas/internal/text"
)

// Expresiones entre acentos graves que usan una columna que se renombra
// (RF-055i de 006). No se reescriben: se avisa de ellas. @dbml/core no las
// analiza, así que se buscan en la fuente.

// reDBML recorre un bloque DBML: comentarios, cadenas, identificadores entre
// comillas, expresiones (grupo 1) y usos de un parcial (grupo 2).
var reDBML = regexp.MustCompile(`//[^\n]*|/\*(?s:.*?)\*/|'''(?s:.*?)'''|'(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*"|` +
	"`([^`]*)`" + `|~\s*(` + identDBML + `)`)

// reSQL separa una expresión: cadenas y comentarios, identificadores entre
// comillas, palabras, la conversión «::» y signos.
var reSQL = regexp.MustCompile(`'(?:[^'\\]|\\.|'')*'|--[^\n]*|/\*(?s:.*?)\*/|"(?:[^"]|"")*"|[\p{L}\p{N}_$@#:]*[\p{L}\p{N}_$@#]|::|\S`)

var rePalabra = regexp.MustCompile(`^[\p{L}\p{N}_]`)

func fichasSQL(expr string) []string {
	var out []string
	for _, f := range reSQL.FindAllString(strings.ReplaceAll(expr, "::", " :: "), -1) {
		if !strings.HasPrefix(f, "--") && !strings.HasPrefix(f, "/*") {
			out = append(out, f)
		}
	}
	return out
}

// nombraSQL indica si la ficha es ese identificador: entre comillas dobles
// distingue mayúsculas; sin ellas, no.
func nombraSQL(ficha, nombre string) bool {
	if len(ficha) >= 2 && ficha[0] == '"' {
		return strings.ReplaceAll(ficha[1:len(ficha)-1], `""`, `"`) == nombre
	}
	return rePalabra.MatchString(ficha) && strings.EqualFold(ficha, nombre)
}

// usaColumna indica si la expresión nombra la columna. Sin calificar solo
// cuenta si la expresión es de una tabla que la recibe (propia); calificada,
// si el calificador es una de esas tablas.
func usaColumna(expr, columna string, propia bool, reciben []*dbml.Tabla) bool {
	fs := fichasSQL(expr)
	// Los corchetes de SQL Server admiten nombres con espacios o signos.
	if propia && !nombreSimple(columna) && strings.Contains(expr, "["+columna+"]") {
		return true
	}
	ver := func(i int) string {
		if i < 0 || i >= len(fs) {
			return ""
		}
		return fs[i]
	}
	for i, f := range fs {
		if !nombraSQL(f, columna) {
			continue
		}
		antes, despues := ver(i-1), ver(i+1)
		// Función, calificador, literal con tipo o tipo de una conversión.
		if despues == "(" || despues == "." || strings.HasPrefix(despues, "'") || antes == "::" || strings.EqualFold(antes, "as") {
			continue
		}
		if antes != "." {
			if propia {
				return true
			}
			continue
		}
		tabla, esquema := ver(i-2), ""
		if ver(i-3) == "." {
			esquema = ver(i - 4)
		}
		if slices.ContainsFunc(reciben, func(t *dbml.Tabla) bool {
			if esquema != "" {
				return nombraSQL(esquema, t.Esquema) && nombraSQL(tabla, t.Nombre)
			}
			return nombraSQL(tabla, t.Nombre) || t.Alias != "" && nombraSQL(tabla, t.Alias)
		}) {
			return true
		}
	}
	return false
}

func nombreSimple(n string) bool { return reIdentSimpleDBML.MatchString(n) }

// bloqueConExpresiones es una tabla o un parcial: sus límites en bytes, cómo
// se nombra y las tablas a las que pertenecen sus expresiones.
type bloqueConExpresiones struct {
	ini, fin int
	origen   string
	tablas   []int // índices en Modelo.Tablas
}

// expresionesAfectadas devuelve, en el orden de la fuente, las expresiones
// que usan la columna que se renombra.
func expresionesAfectadas(f string, m *dbml.Modelo, ed dbml.Edicion) []ExpresionAfectada {
	if ed.Operacion != dbml.OpRenombrarColumna || ed.Nombre == ed.Columna {
		return nil
	}
	ids := tablasQueReciben(m, ed)
	var reciben []*dbml.Tabla
	var bloques []bloqueConExpresiones
	usos := map[string][]int{} // parcial → tablas que lo usan
	for i := range m.Tablas {
		t := &m.Tablas[i]
		if ids[t.ID] {
			reciben = append(reciben, t)
		}
		ini, err1 := text.BytesDesdeUTF16(f, t.Rango.Desde)
		fin, err2 := text.BytesDesdeUTF16(f, t.Rango.Hasta)
		if err1 != nil || err2 != nil {
			continue
		}
		bloques = append(bloques, bloqueConExpresiones{ini: ini, fin: fin, origen: nombreVisible(t), tablas: []int{i}})
		for _, x := range reDBML.FindAllStringSubmatch(f[ini:fin], -1) {
			if x[2] != "" {
				usos[desentrecomillar(x[2])] = append(usos[desentrecomillar(x[2])], i)
			}
		}
	}
	for _, b := range bloquesPrimerNivel(f, reInicioParcial) {
		if c := reCabeceraParcial.FindStringSubmatch(f[b[0]:b[1]]); c != nil {
			nombre := desentrecomillar(c[1])
			bloques = append(bloques, bloqueConExpresiones{ini: b[0], fin: b[1], origen: "~" + nombre, tablas: usos[nombre]})
		}
	}
	slices.SortFunc(bloques, func(a, b bloqueConExpresiones) int { return a.ini - b.ini })
	var out []ExpresionAfectada
	for _, b := range bloques {
		propia := slices.ContainsFunc(b.tablas, func(i int) bool { return ids[m.Tablas[i].ID] })
		for _, x := range reDBML.FindAllStringSubmatchIndex(f[b.ini:b.fin], -1) {
			if x[2] < 0 {
				continue
			}
			expr := f[b.ini+x[2] : b.ini+x[3]]
			e := ExpresionAfectada{Origen: b.origen, Expresion: strings.Join(strings.Fields(expr), " ")}
			if usaColumna(expr, ed.Columna, propia, reciben) && !slices.Contains(out, e) {
				out = append(out, e)
			}
		}
	}
	return out
}
