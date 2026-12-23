package dbml

import (
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
)

// Menciones de una columna que su renombrado actualiza para que la fuente
// siga compilando y apunte a la misma columna: los extremos de las
// relaciones y los índices. Las expresiones entre acentos graves no se tocan.

// TablasConColumna son las tablas que reciben esa misma definición: varias si
// está en un TablePartial.
func (m *Modelo) TablasConColumna(c *Columna) map[diagrams.ID]bool {
	out := map[diagrams.ID]bool{}
	for _, t := range m.Tablas {
		if slices.ContainsFunc(t.Columnas, func(x Columna) bool { return x.Nombre == c.Nombre && x.Rango == c.Rango }) {
			out[t.ID] = true
		}
	}
	return out
}

// sustituto escribe el nombre nuevo y conserva las comillas del original.
func sustituto(original, nuevo string) string {
	s := identificador(nuevo)
	if strings.HasPrefix(original, `"`) && !strings.HasPrefix(s, `"`) {
		return `"` + s + `"`
	}
	return s
}

// reFicha separa un fragmento sin comentarios en identificadores, cadenas,
// expresiones y signos.
var reFicha = regexp.MustCompile(identPat + "|'(?:[^'\\\\]|\\\\.)*'|`[^`]*`|\\S")

func esIdentificador(f string) bool { return f[0] != '\'' && nombreDeColumna.MatchString(f) }

var nombreDeColumna = regexp.MustCompile(`^` + identPat + `$`)

// columnasDeExtremo devuelve las fichas que nombran columnas en la ruta de un
// extremo: [ref: >] [esquema.]tabla.(columna | (columnas)).
func columnasDeExtremo(frag string, fichas [][]int) [][]int {
	if len(fichas) > 1 && strings.EqualFold(frag[fichas[0][0]:fichas[0][1]], "ref") && frag[fichas[1][0]] == ':' {
		fichas = fichas[2:]
	}
	if k := slices.IndexFunc(fichas, func(x []int) bool { return frag[x[0]] == '(' }); k >= 0 {
		return fichas[k+1:]
	}
	for i, x := range slices.Backward(fichas) {
		if esIdentificador(frag[x[0]:x[1]]) {
			return fichas[i : i+1]
		}
	}
	return nil
}

// columnasDeIndice devuelve las fichas que nombran columnas en una entrada de
// «indexes»: columna o (columnas), sin los ajustes.
func columnasDeIndice(frag string, fichas [][]int) [][]int {
	if len(fichas) == 0 || frag[fichas[0][0]] != '(' {
		return fichas[:min(1, len(fichas))]
	}
	if k := slices.IndexFunc(fichas, func(x []int) bool { return frag[x[0]] == ')' }); k >= 0 {
		return fichas[1:k]
	}
	return nil
}

// menciones devuelve los cambios que sustituyen el nombre de la columna c en
// las relaciones, índices y listas de «records» de las tablas que la reciben.
func (e *editor) menciones(c *Columna, nuevo string) []Cambio {
	reciben := e.m.TablasConColumna(c)
	var out []Cambio
	vistos := map[int]bool{} // inicio en bytes: un parcial repite la mención
	sustituir := func(r diagrams.Rango, columnas func(string, [][]int) [][]int) {
		i, j := e.bytes(r)
		frag := sinComentarios(e.f[i:j])
		for _, x := range columnas(frag, reFicha.FindAllStringIndex(frag, -1)) {
			ficha := frag[x[0]:x[1]]
			if !esIdentificador(ficha) || nombreDe(ficha) != c.Nombre || vistos[i+x[0]] {
				continue
			}
			vistos[i+x[0]] = true
			out = append(out, e.cambio(i+x[0], i+x[1], sustituto(ficha, nuevo)))
		}
	}
	// El extremo propio de una referencia en línea es la columna entera: no
	// menciona nada fuera de su definición.
	esColumna := map[diagrams.Rango]bool{}
	for _, t := range e.m.Tablas {
		for _, x := range t.Columnas {
			esColumna[x.Rango] = true
		}
	}
	for _, r := range e.m.Relaciones {
		for _, x := range []Extremo{r.Origen, r.Destino} {
			if x.Rango != nil && !esColumna[*x.Rango] && reciben[x.Tabla] && slices.Contains(x.Columnas, c.Nombre) {
				sustituir(*x.Rango, columnasDeExtremo)
			}
		}
	}
	for _, t := range e.m.Tablas {
		if !reciben[t.ID] {
			continue
		}
		for _, x := range t.Indices {
			if x.Rango != nil && slices.Contains(x.Columnas, c.Nombre) {
				sustituir(*x.Rango, columnasDeIndice)
			}
		}
	}
	for _, b := range bloquesRecords(e.f, e.m) {
		if !reciben[b.tabla.ID] {
			continue
		}
		for _, k := range b.columnas {
			if ficha := e.f[k[0]:k[1]]; nombreDe(ficha) == c.Nombre {
				out = append(out, e.cambio(k[0], k[1], sustituto(ficha, nuevo)))
			}
		}
	}
	return out
}
