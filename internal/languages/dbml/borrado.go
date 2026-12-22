package dbml

import (
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
)

// Lo que un borrado arrastra para que la fuente siga compilando (RF-055g).

// finDeLinea es el de la edición o, si no lo indica, el de la fuente.
func finDeLinea(fuente string, op Edicion) string {
	if op.FinDeLinea != "" {
		return op.FinDeLinea
	}
	return FinDeLinea(fuente)
}

// entrada amplía [i, j) a su línea entera; si detrás queda algo en la línea,
// como un comentario, conserva también la sangría.
func (e *editor) entrada(i, j int) (int, int) {
	a, b := e.lineaCompleta(i, j)
	if b == j {
		return i, j
	}
	return a, b
}

// indicesCon localiza los índices de esas tablas que nombran la columna. Se
// borran enteros: quitar solo la columna de un índice compuesto endurecería
// una restricción de unicidad sin que nadie lo pida.
func (e *editor) indicesCon(tablas map[diagrams.ID]bool, columna string) [][2]int {
	var out [][2]int
	for _, t := range e.m.Tablas {
		if !tablas[t.ID] {
			continue
		}
		for _, x := range t.Indices {
			if x.Rango == nil || !slices.Contains(x.Columnas, columna) {
				continue
			}
			i, j := e.bytes(*x.Rango)
			if !slices.Contains(out, [2]int{i, j}) { // índice de un parcial
				out = append(out, [2]int{i, j})
			}
		}
	}
	return out
}

// reEntradaGrupo recorre el cuerpo de un TableGroup: cadenas, llaves y rutas
// [esquema.]nombre. Una ruta seguida de «:» o «{» es la nota del grupo.
var reEntradaGrupo = regexp.MustCompile(`'''(?s:.*?)'''|'(?:[^'\\]|\\.)*'|[{}]|(` + identPat + `)(?:\s*\.\s*(` + identPat + `))?(\s*[:{])?`)

func nombreDe(s string) string {
	if len(s) >= 2 && s[0] == '"' {
		return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(s[1 : len(s)-1])
	}
	return s
}

// entradaGrupo es una entrada de un TableGroup en bytes: entera y el token
// con el nombre de la tabla, que no existe si la entrada usa su alias.
type entradaGrupo struct {
	entera, nombre [2]int
	porAlias       bool
}

// NombresEnGrupos localiza en bytes los tokens de los TableGroup que escriben
// el nombre de la tabla: los que un renombrado debe actualizar (RF-049). Las
// entradas con alias no cambian.
func NombresEnGrupos(fuente string, m *Modelo, t *Tabla) [][2]int {
	e := &editor{f: fuente, m: m}
	var out [][2]int
	for _, x := range e.gruposCon(t) {
		if !x.porAlias {
			out = append(out, x.nombre)
		}
	}
	return out
}

// entradasDeGrupo localiza en bytes las entradas que nombran la tabla, por su
// nombre o su alias. Los grupos se conservan aunque queden vacíos.
func (e *editor) entradasDeGrupo(t *Tabla) [][2]int {
	var out [][2]int
	for _, x := range e.gruposCon(t) {
		out = append(out, x.entera)
	}
	return out
}

func (e *editor) gruposCon(t *Tabla) []entradaGrupo {
	var out []entradaGrupo
	for _, g := range e.m.Grupos {
		if !slices.Contains(g.Tablas, t.ID) {
			continue
		}
		i, j := e.bytes(g.Rango)
		frag := sinComentarios(e.f[i:j])
		profundidad := 0
		for _, x := range reEntradaGrupo.FindAllStringSubmatchIndex(frag, -1) {
			switch {
			case frag[x[0]:x[1]] == "{":
				profundidad++
			case frag[x[0]:x[1]] == "}":
				profundidad--
			case x[2] < 0: // cadena
			case x[6] >= 0:
				if frag[x[1]-1] == '{' {
					profundidad++
				}
			case profundidad == 1:
				primero, segundo := nombreDe(frag[x[2]:x[3]]), ""
				if x[4] >= 0 {
					segundo = nombreDe(frag[x[4]:x[5]])
				}
				entrada := entradaGrupo{entera: [2]int{i + x[0], i + x[1]}, nombre: [2]int{i + x[2], i + x[3]}}
				switch {
				case x[4] < 0 && t.Alias != "" && primero == t.Alias:
					entrada.porAlias = true
				case x[4] < 0 && t.Esquema == esquemaPorDefecto && primero == t.Nombre:
				case x[4] >= 0 && primero == t.Esquema && segundo == t.Nombre:
					entrada.nombre = [2]int{i + x[4], i + x[5]}
				default:
					continue
				}
				out = append(out, entrada)
			}
		}
	}
	return out
}
