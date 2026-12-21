package reverse

import (
	"regexp"
	"slices"
	"strings"
)

// Conservacion son las anotaciones del documento DBML actual que se
// mantienen al regenerarlo desde una importación (CA-059): notas, color y
// alias de tablas y notas de columnas, por identificador.
type Conservacion struct {
	Tablas   map[string]AnotacionTabla
	Columnas map[string]string
}

// AnotacionTabla de una tabla del documento.
type AnotacionTabla struct {
	Nota  *string
	Color string
	Alias string
}

var (
	reTipoSimple = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\(\s*[0-9]+(\s*,\s*[0-9]+)*\s*\))?(\[\])?$`)
	reAliasDBML  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	reColorDBML  = regexp.MustCompile(`^#[0-9A-Fa-f]{3}([0-9A-Fa-f]{3})?$`)
)

func citar(n string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(n) + `"`
}

func cadena(s string) string {
	return `'` + strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`, "\r", "").Replace(s) + `'`
}

func tipoDBML(t string) string {
	if t == "" {
		return "unknown"
	}
	if reTipoSimple.MatchString(t) {
		return t
	}
	return citar(t)
}

func columnasRef(o Objeto, cols []string) string {
	pref := citar(o.Esquema) + "." + citar(o.Nombre) + "."
	if len(cols) == 1 {
		return pref + citar(cols[0])
	}
	q := make([]string, len(cols))
	for i, c := range cols {
		q[i] = citar(c)
	}
	return pref + "(" + strings.Join(q, ", ") + ")"
}

var accionesDBML = map[string]string{
	"cascada": "cascade", "restringir": "restrict", "nulo": "set null", "predeterminado": "set default", "sin-accion": "no action",
}

// EmitirDBML genera el documento DBML de las tablas importadas: columnas,
// claves primarias, únicas, índices y relaciones entre tablas importadas.
// Vistas, rutinas, triggers y secuencias quedan en la importación (DBML no
// los representa). Las anotaciones de cons se conservan.
func EmitirDBML(imp Importacion, cons *Conservacion) string {
	var b strings.Builder
	b.WriteString("// Generado desde el catálogo por la ingeniería inversa de Diagramas.\n")
	tablas := map[string]Objeto{}
	for _, o := range imp.Objetos {
		if o.Categoria == CategoriaTabla {
			tablas[o.ID] = o
		}
	}
	var refs []string
	for _, o := range imp.Objetos {
		if o.Categoria != CategoriaTabla {
			continue
		}
		var an AnotacionTabla
		if cons != nil {
			an = cons.Tablas[o.ID]
		}
		b.WriteString("\nTable " + citar(o.Esquema) + "." + citar(o.Nombre))
		if reAliasDBML.MatchString(an.Alias) {
			b.WriteString(" as " + an.Alias)
		}
		if reColorDBML.MatchString(an.Color) {
			b.WriteString(" [headercolor: " + an.Color + "]")
		}
		b.WriteString(" {\n")
		unicaSimple := map[string]bool{}
		for _, u := range o.Unicas {
			if len(u) == 1 {
				unicaSimple[u[0]] = true
			}
		}
		for _, c := range o.Columnas {
			var ajustes []string
			if len(o.Clave) == 1 && o.Clave[0] == c.Nombre {
				ajustes = append(ajustes, "pk")
			} else if !c.Nula {
				ajustes = append(ajustes, "not null")
			}
			if unicaSimple[c.Nombre] {
				ajustes = append(ajustes, "unique")
			}
			if c.Predeterminado != nil && *c.Predeterminado != "" && !strings.ContainsAny(*c.Predeterminado, "`\n\r") {
				ajustes = append(ajustes, "default: `"+*c.Predeterminado+"`")
			}
			if cons != nil {
				if n, ok := cons.Columnas[IDColumna(o.Esquema, o.Nombre, c.Nombre)]; ok {
					ajustes = append(ajustes, "note: "+cadena(n))
				}
			}
			b.WriteString("  " + citar(c.Nombre) + " " + tipoDBML(c.Tipo))
			if len(ajustes) > 0 {
				b.WriteString(" [" + strings.Join(ajustes, ", ") + "]")
			}
			b.WriteString("\n")
		}
		var indices []string
		lista := func(cols []string) (string, bool) {
			q := make([]string, len(cols))
			for i, c := range cols {
				if c == "" {
					return "", false // expresión: DBML no la representa sin texto
				}
				q[i] = citar(c)
			}
			return "(" + strings.Join(q, ", ") + ")", true
		}
		if len(o.Clave) > 1 {
			if l, ok := lista(o.Clave); ok {
				indices = append(indices, l+" [pk]")
			}
		}
		for _, u := range o.Unicas {
			if len(u) > 1 {
				if l, ok := lista(u); ok {
					indices = append(indices, l+" [unique]")
				}
			}
		}
		for _, ix := range o.Indices {
			l, ok := lista(ix.Columnas)
			if !ok || len(ix.Columnas) == 0 {
				continue
			}
			a := []string{"name: " + cadena(ix.Nombre)}
			if ix.Unico {
				a = append(a, "unique")
			}
			indices = append(indices, l+" ["+strings.Join(a, ", ")+"]")
		}
		if len(indices) > 0 {
			b.WriteString("\n  indexes {\n")
			for _, ix := range indices {
				b.WriteString("    " + ix + "\n")
			}
			b.WriteString("  }\n")
		}
		if an.Nota != nil {
			b.WriteString("\n  Note: " + cadena(*an.Nota) + "\n")
		}
		b.WriteString("}\n")
		for _, fk := range o.Foraneas {
			destino, ok := tablas[fk.Destino()]
			if !ok || len(fk.Columnas) == 0 || len(fk.Columnas) != len(fk.Referidas) {
				continue
			}
			r := "Ref"
			if reAliasDBML.MatchString(fk.Nombre) {
				r += " " + fk.Nombre
			}
			r += ": " + columnasRef(o, fk.Columnas) + " > " + columnasRef(destino, fk.Referidas)
			var a []string
			if x, ok := accionesDBML[fk.AlBorrar]; ok {
				a = append(a, "delete: "+x)
			}
			if x, ok := accionesDBML[fk.AlActualizar]; ok {
				a = append(a, "update: "+x)
			}
			if len(a) > 0 {
				r += " [" + strings.Join(a, ", ") + "]"
			}
			refs = append(refs, r)
		}
	}
	if len(refs) > 0 {
		slices.Sort(refs)
		b.WriteString("\n")
		for _, r := range refs {
			b.WriteString(r + "\n")
		}
	}
	return b.String()
}
