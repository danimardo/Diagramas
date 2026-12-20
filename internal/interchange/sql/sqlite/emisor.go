package sqlite

import (
	"regexp"
	"slices"
	"strings"

	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/sql"
	"diagramas/internal/validation"
)

// Emisor genera DDL de SQLite limitado a CREATE TABLE, CREATE INDEX y
// claves (D-011-3). Implementa ddl.Emisor.
type Emisor struct{}

var (
	reTipo   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*( [A-Za-z_][A-Za-z0-9_]*)*( ?\(\s*[+-]?\d+\s*(,\s*[+-]?\d+\s*)?\))?$`)
	reNumero = regexp.MustCompile(`^[+-]?(\d+(\.\d*)?|\.\d+)([eE][+-]?\d+)?$|^0[xX][0-9a-fA-F]+$`)
	// esquemas que SQLite trata como el predeterminado.
	esquemasPorOmision = []string{"", "public", "main", "dbo"}
)

func clave(n string) string { return strings.ToLower(n) }

// Emitir implementa ddl.Emisor.
func (Emisor) Emitir(e ddl.Esquema, c ddl.Cabecera) (string, []ddl.Aviso, error) {
	c.Dialecto = sql.SQLite
	var avisos []ddl.Aviso
	q := func(s string) (string, error) { return ddl.Identificador(sql.SQLite, s) }
	// SQLite no tiene esquemas: el nombre de tabla debe ser único sin él.
	vistos := map[string]bool{}
	for _, t := range e.Tablas {
		if vistos[clave(t.Nombre)] {
			return "", nil, validation.Nuevo(ddl.CodigoColision, map[string]string{"objeto": "tabla"})
		}
		vistos[clave(t.Nombre)] = true
		if !slices.Contains(esquemasPorOmision, t.Esquema) {
			avisos = append(avisos, ddl.NuevoAviso(ddl.CodigoSinEquivalente, "esquema", t.Esquema+"."+t.Nombre))
		}
	}
	var b strings.Builder
	b.WriteString(c.Texto())
	for _, t := range e.Tablas {
		qt, err := q(t.Nombre)
		if err != nil {
			return "", nil, err
		}
		b.WriteString("\nCREATE TABLE " + qt + " (\n")
		var lineas []string
		pkEnLinea := ""
		if len(t.ClavePrimaria) == 1 {
			for _, k := range t.Columnas {
				if k.Nombre == t.ClavePrimaria[0] && k.Incremento {
					pkEnLinea = k.Nombre
				}
			}
		}
		for _, k := range t.Columnas {
			l, av, err := columna(t, k, k.Nombre == pkEnLinea)
			if err != nil {
				return "", nil, err
			}
			avisos = append(avisos, av...)
			lineas = append(lineas, "  "+l)
		}
		if len(t.ClavePrimaria) > 0 && pkEnLinea == "" {
			cs, err := lista(t.ClavePrimaria)
			if err != nil {
				return "", nil, err
			}
			lineas = append(lineas, "  PRIMARY KEY ("+cs+")")
		}
		for _, ix := range t.Indices {
			if ix.Unico && ix.Nombre == "" {
				cs, err := lista(ix.Columnas)
				if err != nil {
					return "", nil, err
				}
				lineas = append(lineas, "  UNIQUE ("+cs+")")
			}
		}
		for _, fk := range e.ClavesForaneas {
			if clave(fk.Tabla.Nombre) != clave(t.Nombre) {
				continue
			}
			l, err := foranea(fk)
			if err != nil {
				return "", nil, err
			}
			lineas = append(lineas, "  "+l)
		}
		b.WriteString(strings.Join(lineas, ",\n"))
		b.WriteString("\n);\n")
		for _, ix := range t.Indices {
			if ix.Unico && ix.Nombre == "" {
				continue
			}
			nombre := ix.Nombre
			if nombre == "" {
				// SQLite exige nombre: se compone uno determinista y se avisa.
				nombre = t.Nombre + "_" + strings.Join(ix.Columnas, "_") + "_idx"
				avisos = append(avisos, ddl.NuevoAviso(ddl.CodigoSinEquivalente, "indice-sin-nombre", t.Nombre))
			}
			qn, err := q(nombre)
			if err != nil {
				return "", nil, err
			}
			cs, err := lista(ix.Columnas)
			if err != nil {
				return "", nil, err
			}
			u := ""
			if ix.Unico {
				u = "UNIQUE "
			}
			b.WriteString("CREATE " + u + "INDEX " + qn + " ON " + qt + " (" + cs + ");\n")
		}
	}
	return b.String(), avisos, nil
}

func lista(cs []string) (string, error) {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		x, err := ddl.Identificador(sql.SQLite, c)
		if err != nil {
			return "", err
		}
		out = append(out, x)
	}
	return strings.Join(out, ", "), nil
}

func foranea(fk ddl.ClaveForanea) (string, error) {
	cs, err := lista(fk.Columnas)
	if err != nil {
		return "", err
	}
	rt, err := ddl.Identificador(sql.SQLite, fk.Referencia.Nombre)
	if err != nil {
		return "", err
	}
	l := ""
	if fk.Nombre != "" {
		n, err := ddl.Identificador(sql.SQLite, fk.Nombre)
		if err != nil {
			return "", err
		}
		l = "CONSTRAINT " + n + " "
	}
	l += "FOREIGN KEY (" + cs + ") REFERENCES " + rt
	if len(fk.ColumnasRef) > 0 {
		rc, err := lista(fk.ColumnasRef)
		if err != nil {
			return "", err
		}
		l += " (" + rc + ")"
	}
	return l, nil
}

func columna(t ddl.Tabla, k ddl.Columna, pkIncremento bool) (string, []ddl.Aviso, error) {
	var avisos []ddl.Aviso
	objeto := t.Nombre + "." + k.Nombre
	qc, err := ddl.Identificador(sql.SQLite, k.Nombre)
	if err != nil {
		return "", nil, err
	}
	partes := []string{qc}
	switch {
	case pkIncremento:
		// Solo INTEGER PRIMARY KEY admite AUTOINCREMENT.
		partes = append(partes, "INTEGER PRIMARY KEY AUTOINCREMENT")
	case len(k.Enumeracion) > 0:
		vals := make([]string, 0, len(k.Enumeracion))
		for _, v := range k.Enumeracion {
			vals = append(vals, ddl.Cadena(sql.SQLite, v))
		}
		partes = append(partes, "TEXT CHECK ("+qc+" IN ("+strings.Join(vals, ", ")+"))")
	case reTipo.MatchString(k.Tipo):
		partes = append(partes, k.Tipo)
	case k.Tipo != "":
		avisos = append(avisos, ddl.NuevoAviso(ddl.CodigoSinEquivalente, "tipo", objeto))
	}
	if k.Incremento && !pkIncremento {
		avisos = append(avisos, ddl.NuevoAviso(ddl.CodigoSinEquivalente, "incremento", objeto))
	}
	if k.NoNula && !pkIncremento {
		partes = append(partes, "NOT NULL")
	}
	if k.Unica && !pkIncremento {
		partes = append(partes, "UNIQUE")
	}
	if d := k.Predeterminado; d != nil {
		if v, ok := predeterminado(*d); ok {
			partes = append(partes, "DEFAULT "+v)
		} else {
			avisos = append(avisos, ddl.NuevoAviso(ddl.CodigoSinEquivalente, "predeterminado", objeto))
		}
	}
	return strings.Join(partes, " "), avisos, nil
}

func predeterminado(d ddl.Predeterminado) (string, bool) {
	switch d.Tipo {
	case "string":
		return ddl.Cadena(sql.SQLite, d.Valor), true
	case "number":
		return d.Valor, reNumero.MatchString(d.Valor)
	case "boolean":
		switch strings.ToLower(d.Valor) {
		case "true":
			return "TRUE", true
		case "false":
			return "FALSE", true
		}
	case "expression":
		if expresionSegura(d.Valor) {
			return "(" + d.Valor + ")", true
		}
	}
	return "", false
}

// expresionSegura admite solo nombres, números, cadenas, paréntesis
// equilibrados, comas, puntos y operadores; nunca «;», comentarios ni
// comillas sin cerrar. Lo demás se avisa y no se escribe.
func expresionSegura(s string) bool {
	if strings.TrimSpace(s) == "" || len(s) > 1024 {
		return false
	}
	nivel := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'':
			j := i + 1
			for ; j < len(s); j++ {
				if s[j] == '\'' {
					if j+1 < len(s) && s[j+1] == '\'' {
						j++
						continue
					}
					break
				}
			}
			if j >= len(s) {
				return false
			}
			i = j
		case c == '(':
			nivel++
		case c == ')':
			nivel--
			if nivel < 0 {
				return false
			}
		case c == '-' && i+1 < len(s) && s[i+1] == '-', c == '/' && i+1 < len(s) && s[i+1] == '*':
			return false
		case c == '_' || c == ' ' || c == ',' || c == '.' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
		case strings.IndexByte("+-*/%<>=!|&", c) >= 0:
		default:
			return false
		}
	}
	return nivel == 0
}
