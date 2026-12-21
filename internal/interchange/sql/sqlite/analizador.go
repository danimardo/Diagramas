// Package sqlite analiza y emite el DDL de SQLite que admite la primera
// versión: CREATE TABLE, CREATE INDEX y claves (D-011-3, T019). Lo demás se
// informa como sentencia no interpretada. Trabaja sobre las sentencias del
// divisor (internal/interchange/sql) y nunca ejecuta nada.
package sqlite

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/sql"
)

// Códigos de error por sentencia.
const (
	CodigoSintaxis              = "SQLITE-SINTAXIS"
	CodigoReferenciaDesconocida = "SQLITE-REFERENCIA-DESCONOCIDA"
	maxTextoNoInterpretada      = 512
)

// NoInterpretada es una sentencia fuera del alcance de la primera versión.
type NoInterpretada struct {
	Linea int
	Texto string
}

// Resultado del análisis.
type Resultado struct {
	Esquema         ddl.Esquema
	NoInterpretadas []NoInterpretada
	Errores         []sql.Incidencia
}

// Analizar interpreta las sentencias DDL admitidas. Las de datos ya
// descartadas por el divisor se ignoran. Un error se registra en su línea y
// no impide analizar las siguientes.
func Analizar(sentencias []sql.Sentencia) Resultado {
	var r Resultado
	for _, s := range sentencias {
		if s.Descartada {
			continue
		}
		p := &analizador{toks: tokens(s.Texto, s.Linea), texto: s.Texto, linea: s.Linea, res: &r}
		ok, err := p.sentencia()
		var e *errorLinea
		switch {
		case errors.As(err, &e):
			r.Errores = append(r.Errores, sql.Incidencia{Codigo: e.codigo, Linea: e.linea})
		case !ok:
			r.NoInterpretadas = append(r.NoInterpretadas, NoInterpretada{Linea: s.Linea, Texto: acotar(s.Texto)})
		}
	}
	completarReferencias(&r.Esquema)
	return r
}

func acotar(s string) string {
	if len(s) <= maxTextoNoInterpretada {
		return s
	}
	n := maxTextoNoInterpretada
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// completarReferencias rellena las columnas de una clave foránea sin lista
// con la clave primaria de la tabla referida, como hace SQLite.
func completarReferencias(e *ddl.Esquema) {
	for i := range e.ClavesForaneas {
		fk := &e.ClavesForaneas[i]
		if len(fk.ColumnasRef) > 0 {
			continue
		}
		for _, t := range e.Tablas {
			if t.Ref() == fk.Referencia {
				fk.ColumnasRef = slices.Clone(t.ClavePrimaria)
			}
		}
	}
}

// --- Léxico -----------------------------------------------------------------

type clase int

const (
	palabra clase = iota // sin comillas: palabra clave o nombre
	nombre               // entre comillas dobles, corchetes o invertidas
	cadena
	numero
	simbolo
)

type token struct {
	clase      clase
	valor      string
	linea      int
	desde, fin int
}

func tokens(s string, linea int) []token {
	var ts []token
	i := 0
	for i < len(s) {
		c := s[i]
		switch {
		case c == '\n':
			linea++
			i++
		case c == ' ' || c == '\t' || c == '\r' || c == '\v' || c == '\f':
			i++
		case c == '-' && i+1 < len(s) && s[i+1] == '-':
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(s) && s[i+1] == '*':
			j := strings.Index(s[i+2:], "*/")
			fin := len(s)
			if j >= 0 {
				fin = i + 2 + j + 2
			}
			linea += strings.Count(s[i:fin], "\n")
			i = fin
		case c == '\'' || c == '"' || c == '`' || c == '[':
			cierre := c
			if c == '[' {
				cierre = ']'
			}
			var b strings.Builder
			j := i + 1
			for j < len(s) {
				if s[j] == cierre {
					if c != '[' && j+1 < len(s) && s[j+1] == cierre {
						b.WriteByte(cierre)
						j += 2
						continue
					}
					break
				}
				b.WriteByte(s[j])
				j++
			}
			k := nombre
			if c == '\'' {
				k = cadena
			}
			ts = append(ts, token{clase: k, valor: b.String(), linea: linea, desde: i, fin: min(j+1, len(s))})
			linea += strings.Count(s[i:min(j+1, len(s))], "\n")
			i = min(j+1, len(s))
		case c >= '0' && c <= '9' || c == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9':
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.' || s[j] == 'e' || s[j] == 'E' || s[j] == 'x' || s[j] == 'X' ||
				s[j] >= 'a' && s[j] <= 'f' || s[j] >= 'A' && s[j] <= 'F' || (s[j] == '+' || s[j] == '-') && (s[j-1] == 'e' || s[j-1] == 'E')) {
				j++
			}
			ts = append(ts, token{clase: numero, valor: s[i:j], linea: linea, desde: i, fin: j})
			i = j
		case c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80:
			j := i
			for j < len(s) && (s[j] == '_' || s[j] == '$' || s[j] >= 'a' && s[j] <= 'z' || s[j] >= 'A' && s[j] <= 'Z' || s[j] >= '0' && s[j] <= '9' || s[j] >= 0x80) {
				j++
			}
			ts = append(ts, token{clase: palabra, valor: s[i:j], linea: linea, desde: i, fin: j})
			i = j
		default:
			ts = append(ts, token{clase: simbolo, valor: s[i : i+1], linea: linea, desde: i, fin: i + 1})
			i++
		}
	}
	return ts
}

// --- Sintaxis ---------------------------------------------------------------

type errorLinea struct {
	codigo string
	linea  int
}

func (e *errorLinea) Error() string { return e.codigo }

type analizador struct {
	toks  []token
	texto string
	pos   int
	linea int
	res   *Resultado
}

func (p *analizador) fallo(codigo string) error {
	l := p.linea
	if p.pos < len(p.toks) {
		l = p.toks[p.pos].linea
	} else if len(p.toks) > 0 {
		l = p.toks[len(p.toks)-1].linea
	}
	return &errorLinea{codigo: codigo, linea: l}
}

func (p *analizador) actual() (token, bool) {
	if p.pos < len(p.toks) {
		return p.toks[p.pos], true
	}
	return token{}, false
}

// es indica si el token actual es la palabra clave k (sin consumirla).
func (p *analizador) es(k string) bool {
	t, ok := p.actual()
	return ok && t.clase == palabra && strings.EqualFold(t.valor, k)
}

func (p *analizador) esSimbolo(s string) bool {
	t, ok := p.actual()
	return ok && t.clase == simbolo && t.valor == s
}

// acepta consume las palabras clave si están todas en orden.
func (p *analizador) acepta(ks ...string) bool {
	for i, k := range ks {
		j := p.pos + i
		if j >= len(p.toks) || p.toks[j].clase != palabra || !strings.EqualFold(p.toks[j].valor, k) {
			return false
		}
	}
	p.pos += len(ks)
	return true
}

func (p *analizador) exige(ks ...string) error {
	if !p.acepta(ks...) {
		return p.fallo(CodigoSintaxis)
	}
	return nil
}

func (p *analizador) simbolo(s string) error {
	if !p.esSimbolo(s) {
		return p.fallo(CodigoSintaxis)
	}
	p.pos++
	return nil
}

// palabras reservadas que no pueden ser un nombre sin comillas aquí.
var reservadas = []string{"CONSTRAINT", "PRIMARY", "NOT", "NULL", "UNIQUE", "CHECK", "DEFAULT", "COLLATE", "REFERENCES", "GENERATED", "AS", "FOREIGN", "ON", "WHERE", "TABLE", "INDEX"}

func (p *analizador) nombre() (string, error) {
	t, ok := p.actual()
	if !ok || t.clase != nombre && t.clase != palabra && t.clase != cadena {
		return "", p.fallo(CodigoSintaxis)
	}
	if t.clase == palabra && slices.ContainsFunc(reservadas, func(r string) bool { return strings.EqualFold(r, t.valor) }) {
		return "", p.fallo(CodigoSintaxis)
	}
	p.pos++
	return t.valor, nil
}

// ref lee [esquema.]nombre; el esquema «main» es el predeterminado.
func (p *analizador) ref() (ddl.Ref, error) {
	a, err := p.nombre()
	if err != nil {
		return ddl.Ref{}, err
	}
	if p.esSimbolo(".") {
		p.pos++
		b, err := p.nombre()
		if err != nil {
			return ddl.Ref{}, err
		}
		if strings.EqualFold(a, "main") {
			a = ""
		}
		return ddl.Ref{Esquema: a, Nombre: b}, nil
	}
	return ddl.Ref{Nombre: a}, nil
}

// balanceado consume «( … )» y devuelve el texto interior.
func (p *analizador) balanceado(fuente string) (string, error) {
	if err := p.simbolo("("); err != nil {
		return "", err
	}
	inicio := p.pos
	nivel := 1
	for p.pos < len(p.toks) {
		t := p.toks[p.pos]
		if t.clase == simbolo {
			switch t.valor {
			case "(":
				nivel++
			case ")":
				nivel--
				if nivel == 0 {
					txt := ""
					if p.pos > inicio {
						txt = fuente[p.toks[inicio].desde:p.toks[p.pos-1].fin]
					}
					p.pos++
					return txt, nil
				}
			}
		}
		p.pos++
	}
	return "", p.fallo(CodigoSintaxis)
}

// columnas lee «(a [COLLATE x] [ASC|DESC], …)». Devuelve ok=false si alguna
// es una expresión.
func (p *analizador) columnas() ([]string, bool, error) {
	if err := p.simbolo("("); err != nil {
		return nil, false, err
	}
	var cs []string
	for {
		n, err := p.nombre()
		if err != nil {
			return nil, false, err
		}
		if p.esSimbolo("(") {
			return nil, false, nil
		}
		if p.acepta("COLLATE") {
			if _, err := p.nombre(); err != nil {
				return nil, false, err
			}
		}
		_ = p.acepta("ASC") || p.acepta("DESC")
		cs = append(cs, n)
		if p.esSimbolo(")") {
			p.pos++
			return cs, true, nil
		}
		if err := p.simbolo(","); err != nil {
			if t, ok := p.actual(); ok && t.clase == simbolo {
				return nil, false, nil // expresión con operadores
			}
			return nil, false, err
		}
	}
}

func (p *analizador) sentencia() (bool, error) {
	if !p.acepta("CREATE") {
		return false, nil
	}
	_ = p.acepta("TEMP") || p.acepta("TEMPORARY")
	switch {
	case p.acepta("TABLE"):
		return p.tabla()
	case p.acepta("UNIQUE", "INDEX"):
		return p.indice(true)
	case p.acepta("INDEX"):
		return p.indice(false)
	}
	return false, nil
}

func (p *analizador) tabla() (bool, error) {
	_ = p.acepta("IF", "NOT", "EXISTS")
	ref, err := p.ref()
	if err != nil {
		return false, err
	}
	if p.es("AS") {
		return false, nil
	}
	t := ddl.Tabla{Esquema: ref.Esquema, Nombre: ref.Nombre}
	var fks []ddl.ClaveForanea
	if err := p.simbolo("("); err != nil {
		return false, err
	}
	for {
		if p.es("CONSTRAINT") || p.es("PRIMARY") || p.es("UNIQUE") || p.es("CHECK") || p.es("FOREIGN") {
			fk, err := p.restriccionTabla(&t)
			if err != nil {
				return false, err
			}
			if fk != nil {
				fks = append(fks, *fk)
			}
		} else {
			fk, err := p.columna(&t)
			if err != nil {
				return false, err
			}
			if fk != nil {
				fks = append(fks, *fk)
			}
		}
		if p.esSimbolo(")") {
			p.pos++
			break
		}
		if err := p.simbolo(","); err != nil {
			return false, err
		}
	}
	for p.pos < len(p.toks) {
		switch {
		case p.acepta("WITHOUT", "ROWID"), p.acepta("STRICT"):
		case p.esSimbolo(","):
			p.pos++
		default:
			return false, p.fallo(CodigoSintaxis)
		}
	}
	for i := range fks {
		fks[i].Tabla = t.Ref()
	}
	p.res.Esquema.Tablas = append(p.res.Esquema.Tablas, t)
	p.res.Esquema.ClavesForaneas = append(p.res.Esquema.ClavesForaneas, fks...)
	return true, nil
}

var inicioRestriccion = []string{"CONSTRAINT", "PRIMARY", "NOT", "NULL", "UNIQUE", "CHECK", "DEFAULT", "COLLATE", "REFERENCES", "GENERATED", "AS"}

func (p *analizador) conflicto() error {
	if !p.acepta("ON", "CONFLICT") {
		return nil
	}
	_, err := p.nombre()
	return err
}

func (p *analizador) columna(t *ddl.Tabla) (*ddl.ClaveForanea, error) {
	n, err := p.nombre()
	if err != nil {
		return nil, err
	}
	c := ddl.Columna{Nombre: n}
	// Tipo: palabras y un paréntesis opcional con números.
	var tipo []string
	for {
		tk, ok := p.actual()
		if !ok || tk.clase != palabra && tk.clase != nombre || slices.ContainsFunc(inicioRestriccion, func(r string) bool { return tk.clase == palabra && strings.EqualFold(r, tk.valor) }) {
			break
		}
		tipo = append(tipo, tk.valor)
		p.pos++
	}
	if len(tipo) > 0 && p.esSimbolo("(") {
		txt, err := p.balanceado(p.texto)
		if err != nil {
			return nil, err
		}
		tipo[len(tipo)-1] += "(" + strings.Join(strings.Fields(txt), "") + ")"
	}
	c.Tipo = strings.Join(tipo, " ")
	var fk *ddl.ClaveForanea
	for !p.esSimbolo(",") && !p.esSimbolo(")") {
		if _, ok := p.actual(); !ok {
			return nil, p.fallo(CodigoSintaxis)
		}
		switch {
		case p.acepta("CONSTRAINT"):
			if _, err := p.nombre(); err != nil {
				return nil, err
			}
		case p.acepta("PRIMARY", "KEY"):
			_ = p.acepta("ASC") || p.acepta("DESC")
			if err := p.conflicto(); err != nil {
				return nil, err
			}
			if p.acepta("AUTOINCREMENT") {
				c.Incremento = true
			}
			t.ClavePrimaria = []string{n}
			c.NoNula = true
		case p.acepta("NOT", "NULL"):
			c.NoNula = true
			if err := p.conflicto(); err != nil {
				return nil, err
			}
		case p.acepta("NULL"):
		case p.acepta("UNIQUE"):
			c.Unica = true
			if err := p.conflicto(); err != nil {
				return nil, err
			}
		case p.acepta("CHECK"):
			if _, err := p.balanceado(p.texto); err != nil {
				return nil, err
			}
		case p.acepta("DEFAULT"):
			d, err := p.predeterminado()
			if err != nil {
				return nil, err
			}
			c.Predeterminado = d
		case p.acepta("COLLATE"):
			if _, err := p.nombre(); err != nil {
				return nil, err
			}
		case p.acepta("REFERENCES"):
			f, err := p.referencia([]string{n})
			if err != nil {
				return nil, err
			}
			fk = f
		case p.acepta("GENERATED", "ALWAYS", "AS"), p.acepta("AS"):
			if _, err := p.balanceado(p.texto); err != nil {
				return nil, err
			}
			_ = p.acepta("STORED") || p.acepta("VIRTUAL")
		default:
			return nil, p.fallo(CodigoSintaxis)
		}
	}
	t.Columnas = append(t.Columnas, c)
	return fk, nil
}

func (p *analizador) predeterminado() (*ddl.Predeterminado, error) {
	tk, ok := p.actual()
	if !ok {
		return nil, p.fallo(CodigoSintaxis)
	}
	switch {
	case tk.clase == simbolo && tk.valor == "(":
		txt, err := p.balanceado(p.texto)
		if err != nil {
			return nil, err
		}
		return &ddl.Predeterminado{Valor: txt, Tipo: "expression"}, nil
	case tk.clase == cadena:
		p.pos++
		return &ddl.Predeterminado{Valor: tk.valor, Tipo: "string"}, nil
	case tk.clase == simbolo && (tk.valor == "-" || tk.valor == "+"):
		p.pos++
		n, ok := p.actual()
		if !ok || n.clase != numero {
			return nil, p.fallo(CodigoSintaxis)
		}
		p.pos++
		v := n.valor
		if tk.valor == "-" {
			v = "-" + v
		}
		return &ddl.Predeterminado{Valor: v, Tipo: "number"}, nil
	case tk.clase == numero:
		p.pos++
		return &ddl.Predeterminado{Valor: tk.valor, Tipo: "number"}, nil
	case tk.clase == palabra && (strings.EqualFold(tk.valor, "TRUE") || strings.EqualFold(tk.valor, "FALSE")):
		p.pos++
		return &ddl.Predeterminado{Valor: strings.ToLower(tk.valor), Tipo: "boolean"}, nil
	case tk.clase == palabra && strings.EqualFold(tk.valor, "NULL"):
		p.pos++
		return nil, nil
	case tk.clase == palabra && !slices.ContainsFunc(inicioRestriccion, func(r string) bool { return strings.EqualFold(r, tk.valor) }):
		p.pos++
		return &ddl.Predeterminado{Valor: tk.valor, Tipo: "expression"}, nil
	}
	return nil, p.fallo(CodigoSintaxis)
}

func (p *analizador) referencia(columnas []string) (*ddl.ClaveForanea, error) {
	ref, err := p.ref()
	if err != nil {
		return nil, err
	}
	fk := &ddl.ClaveForanea{Columnas: columnas, Referencia: ref}
	if p.esSimbolo("(") {
		cs, ok, err := p.columnas()
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, p.fallo(CodigoSintaxis)
		}
		fk.ColumnasRef = cs
	}
	for {
		switch {
		case p.acepta("ON", "DELETE"), p.acepta("ON", "UPDATE"):
			switch {
			case p.acepta("SET", "NULL"), p.acepta("SET", "DEFAULT"), p.acepta("CASCADE"), p.acepta("RESTRICT"), p.acepta("NO", "ACTION"):
			default:
				return nil, p.fallo(CodigoSintaxis)
			}
		case p.acepta("MATCH"):
			if _, err := p.nombre(); err != nil {
				return nil, err
			}
		case p.acepta("NOT", "DEFERRABLE"), p.acepta("DEFERRABLE"):
			_ = p.acepta("INITIALLY", "DEFERRED") || p.acepta("INITIALLY", "IMMEDIATE")
		default:
			return fk, nil
		}
	}
}

func (p *analizador) restriccionTabla(t *ddl.Tabla) (*ddl.ClaveForanea, error) {
	if p.acepta("CONSTRAINT") {
		if _, err := p.nombre(); err != nil {
			return nil, err
		}
	}
	switch {
	case p.acepta("PRIMARY", "KEY"):
		cs, ok, err := p.columnas()
		if err != nil || !ok {
			return nil, errOr(err, p)
		}
		t.ClavePrimaria = cs
		for i := range t.Columnas {
			if slices.Contains(cs, t.Columnas[i].Nombre) {
				t.Columnas[i].NoNula = true
			}
		}
		return nil, p.conflicto()
	case p.acepta("UNIQUE"):
		cs, ok, err := p.columnas()
		if err != nil || !ok {
			return nil, errOr(err, p)
		}
		if len(cs) == 1 {
			for i := range t.Columnas {
				if t.Columnas[i].Nombre == cs[0] {
					t.Columnas[i].Unica = true
				}
			}
		} else {
			t.Indices = append(t.Indices, ddl.Indice{Columnas: cs, Unico: true})
		}
		return nil, p.conflicto()
	case p.acepta("CHECK"):
		_, err := p.balanceado(p.texto)
		return nil, err
	case p.acepta("FOREIGN", "KEY"):
		cs, ok, err := p.columnas()
		if err != nil || !ok {
			return nil, errOr(err, p)
		}
		if err := p.exige("REFERENCES"); err != nil {
			return nil, err
		}
		return p.referencia(cs)
	}
	return nil, p.fallo(CodigoSintaxis)
}

func errOr(err error, p *analizador) error {
	if err != nil {
		return err
	}
	return p.fallo(CodigoSintaxis)
}

func (p *analizador) indice(unico bool) (bool, error) {
	_ = p.acepta("IF", "NOT", "EXISTS")
	ref, err := p.ref()
	if err != nil {
		return false, err
	}
	if err = p.exige("ON"); err != nil {
		return false, err
	}
	tabla, err := p.nombre()
	if err != nil {
		return false, err
	}
	cs, ok, err := p.columnas()
	if err != nil {
		return false, err
	}
	if !ok || p.pos < len(p.toks) {
		// Índice de expresiones o parcial (WHERE): fuera de alcance.
		return false, nil
	}
	for i := range p.res.Esquema.Tablas {
		t := &p.res.Esquema.Tablas[i]
		if t.Nombre == tabla && (ref.Esquema == "" || ref.Esquema == t.Esquema) {
			t.Indices = append(t.Indices, ddl.Indice{Nombre: ref.Nombre, Columnas: cs, Unico: unico})
			return true, nil
		}
	}
	p.pos = 0
	return false, &errorLinea{codigo: CodigoReferenciaDesconocida, linea: p.linea}
}
