package importar

import (
	"regexp"
	"strings"

	"diagramas/internal/interchange/ddl"
)

var (
	reIdentSimple = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	reTipoSimple  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\[\])?$`)
	reNumero      = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([eE][-+]?[0-9]+)?$`)
)

// IdentificadorDBML escribe un nombre sin comillas si es simple y entre
// comillas dobles si no.
func IdentificadorDBML(s string) string {
	if reIdentSimple.MatchString(s) {
		return s
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func nombreTabla(r ddl.Ref) string {
	if r.Esquema == "" {
		return IdentificadorDBML(r.Nombre)
	}
	return IdentificadorDBML(r.Esquema) + "." + IdentificadorDBML(r.Nombre)
}

func tipoDBML(t string) string {
	if reTipoSimple.MatchString(t) {
		return t
	}
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(t) + `"`
}

func cadenaDBML(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`, "\r", `\r`).Replace(s) + "'"
}

func columnas(cs []string) string {
	partes := make([]string, len(cs))
	for k, c := range cs {
		partes[k] = IdentificadorDBML(c)
	}
	if len(partes) == 1 {
		return partes[0]
	}
	return "(" + strings.Join(partes, ", ") + ")"
}

// EscribirDBML convierte el esquema neutro en DBML determinista. Lo que
// DBML no puede expresar se omite con aviso DDL-SIN-EQUIVALENTE.
func EscribirDBML(e ddl.Esquema) (string, []ddl.Aviso) {
	var b strings.Builder
	var avisos []ddl.Aviso
	for k, t := range e.Tablas {
		if k > 0 {
			b.WriteString("\n")
		}
		ref := t.Ref()
		// Enumeraciones antes de su tabla.
		for _, c := range t.Columnas {
			if len(c.Enumeracion) == 0 {
				continue
			}
			b.WriteString("Enum " + nombreTabla(ddl.Ref{Esquema: ref.Esquema, Nombre: t.Nombre + "_" + c.Nombre}) + " {\n")
			for _, v := range c.Enumeracion {
				b.WriteString("  " + `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(v) + `"` + "\n")
			}
			b.WriteString("}\n\n")
		}
		b.WriteString("Table " + nombreTabla(ref) + " {\n")
		pkSimple := len(t.ClavePrimaria) == 1
		for _, c := range t.Columnas {
			tipo := tipoDBML(c.Tipo)
			if len(c.Enumeracion) > 0 {
				tipo = nombreTabla(ddl.Ref{Esquema: ref.Esquema, Nombre: t.Nombre + "_" + c.Nombre})
			}
			var ajustes []string
			if pkSimple && t.ClavePrimaria[0] == c.Nombre {
				ajustes = append(ajustes, "pk")
			}
			if c.Incremento {
				ajustes = append(ajustes, "increment")
			}
			if c.NoNula {
				ajustes = append(ajustes, "not null")
			}
			if c.Unica {
				ajustes = append(ajustes, "unique")
			}
			if d := c.Predeterminado; d != nil {
				switch {
				case d.Tipo == "number" && reNumero.MatchString(d.Valor):
					ajustes = append(ajustes, "default: "+d.Valor)
				case d.Tipo == "boolean" && (d.Valor == "true" || d.Valor == "false"):
					ajustes = append(ajustes, "default: "+d.Valor)
				case d.Tipo == "string":
					ajustes = append(ajustes, "default: "+cadenaDBML(d.Valor))
				case d.Tipo == "expression" && !strings.ContainsAny(d.Valor, "`\n\r"):
					ajustes = append(ajustes, "default: `"+d.Valor+"`")
				default:
					avisos = append(avisos, ddl.NuevoAviso(ddl.CodigoSinEquivalente, "predeterminado", t.Nombre+"."+c.Nombre))
				}
			}
			b.WriteString("  " + IdentificadorDBML(c.Nombre) + " " + tipo)
			if len(ajustes) > 0 {
				b.WriteString(" [" + strings.Join(ajustes, ", ") + "]")
			}
			b.WriteString("\n")
		}
		if len(t.ClavePrimaria) > 1 || len(t.Indices) > 0 {
			b.WriteString("\n  Indexes {\n")
			if len(t.ClavePrimaria) > 1 {
				b.WriteString("    " + columnas(t.ClavePrimaria) + " [pk]\n")
			}
			for _, ix := range t.Indices {
				var aj []string
				if ix.Unico {
					aj = append(aj, "unique")
				}
				if ix.Nombre != "" {
					aj = append(aj, "name: "+cadenaDBML(ix.Nombre))
				}
				b.WriteString("    " + columnas(ix.Columnas))
				if len(aj) > 0 {
					b.WriteString(" [" + strings.Join(aj, ", ") + "]")
				}
				b.WriteString("\n")
			}
			b.WriteString("  }\n")
		}
		b.WriteString("}\n")
	}
	for k, f := range e.ClavesForaneas {
		if k == 0 {
			b.WriteString("\n")
		}
		nombre := ""
		if f.Nombre != "" {
			nombre = " " + IdentificadorDBML(f.Nombre)
		}
		b.WriteString("Ref" + nombre + ": " + nombreTabla(f.Tabla) + "." + columnas(f.Columnas) + " > " + nombreTabla(f.Referencia) + "." + columnas(f.ColumnasRef) + "\n")
	}
	return b.String(), avisos
}
