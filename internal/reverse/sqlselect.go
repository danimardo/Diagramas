package reverse

import (
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Analizador propio de la consulta SELECT de vistas y vistas materializadas
// para el linaje de columnas (D-014-1, R-002). Reconoce proyecciones,
// agregaciones, conversiones, filtros, uniones (JOIN y UNION), subconsultas
// en FROM y CTE, con las comillas de cada dialecto. No ejecuta nada ni
// guarda el texto: devuelve referencias y tipos de transformación. Lo que no
// reconoce lo deja incierto o devuelve ErrNoAnalizable.

// ErrNoAnalizable indica una definición que el analizador no reconoce.
var ErrNoAnalizable = errors.New("definición no analizable")

// Topes del analizador (VAL-003).
const (
	maxDefinicion  = 1 << 20
	maxTokens      = 100000
	maxAnidamiento = 32
)

// Dialectos admitidos: los motores de 013.
var dialectos = []string{"postgres", "sqlserver", "mysql", "mariadb", "sqlite", "odbc"}

type tipoToken int

const (
	tIdent tipoToken = iota
	tCitado
	tCadena
	tNumero
	tSimbolo
	tParam
)

type token struct {
	tipo  tipoToken
	texto string
}

func (t token) kw(palabras ...string) bool {
	if t.tipo != tIdent {
		return false
	}
	return slices.Contains(palabras, strings.ToUpper(t.texto))
}

func (t token) sim(s string) bool { return t.tipo == tSimbolo && t.texto == s }

var palabrasClave = map[string]bool{}

func init() {
	for _, p := range strings.Fields(`SELECT FROM WHERE GROUP BY HAVING ORDER LIMIT OFFSET FETCH UNION INTERSECT EXCEPT ALL
		DISTINCT AS ON USING JOIN INNER LEFT RIGHT FULL OUTER CROSS NATURAL APPLY AND OR NOT NULL IS IN LIKE ILIKE
		BETWEEN EXISTS CASE WHEN THEN ELSE END TRUE FALSE WITH TOP PERCENT ASC DESC NULLS FIRST LAST INTERVAL
		CURRENT_DATE CURRENT_TIME CURRENT_TIMESTAMP LOCALTIME LOCALTIMESTAMP CURRENT_USER SESSION_USER OVER
		PARTITION ROWS RANGE PRECEDING FOLLOWING UNBOUNDED CURRENT WINDOW FOR COLLATE ESCAPE SIMILAR TO ANY SOME
		DIV MOD XOR REGEXP RLIKE BINARY UNKNOWN`) {
		palabrasClave[p] = true
	}
}

func esPalabraClave(t token) bool { return t.tipo == tIdent && palabrasClave[strings.ToUpper(t.texto)] }

func esIdent(t token) bool { return (t.tipo == tIdent && !esPalabraClave(t)) || t.tipo == tCitado }

func tokenizar(s, dialecto string) ([]token, error) {
	mysql := dialecto == "mysql" || dialecto == "mariadb"
	corchetes := dialecto == "sqlserver" || dialecto == "sqlite" || dialecto == "odbc"
	var r []token
	profundidad := 0
	i := 0
	citado := func(cierre byte, tipo tipoToken) error {
		var b strings.Builder
		for i++; i < len(s); i++ {
			if s[i] == cierre {
				if i+1 < len(s) && s[i+1] == cierre {
					b.WriteByte(cierre)
					i++
					continue
				}
				i++
				r = append(r, token{tipo, b.String()})
				return nil
			}
			if s[i] == '\\' && mysql && tipo == tCadena && i+1 < len(s) {
				i++
			}
			b.WriteByte(s[i])
		}
		return ErrNoAnalizable
	}
	for i < len(s) {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f':
			i++
		case strings.HasPrefix(s[i:], "--") || (mysql && c == '#'):
			for i < len(s) && s[i] != '\n' {
				i++
			}
		case strings.HasPrefix(s[i:], "/*"):
			fin := strings.Index(s[i+2:], "*/")
			if fin < 0 {
				return nil, ErrNoAnalizable
			}
			i += fin + 4
		case c == '\'':
			if err := citado('\'', tCadena); err != nil {
				return nil, err
			}
		case c == '"':
			tipo := tCitado
			if mysql {
				tipo = tCadena
			}
			if err := citado('"', tipo); err != nil {
				return nil, err
			}
		case c == '`':
			if err := citado('`', tCitado); err != nil {
				return nil, err
			}
		case c == '[' && corchetes:
			fin := strings.IndexByte(s[i:], ']')
			if fin < 0 {
				return nil, ErrNoAnalizable
			}
			r = append(r, token{tCitado, s[i+1 : i+fin]})
			i += fin + 1
		case c == '$' && i+1 < len(s) && (s[i+1] == '$' || unicode.IsLetter(rune(s[i+1]))) && dialecto == "postgres":
			fin := strings.IndexByte(s[i+1:], '$')
			if fin < 0 {
				return nil, ErrNoAnalizable
			}
			etiqueta := s[i : i+fin+2]
			cierre := strings.Index(s[i+len(etiqueta):], etiqueta)
			if cierre < 0 {
				return nil, ErrNoAnalizable
			}
			r = append(r, token{tCadena, ""})
			i += len(etiqueta)*2 + cierre
		case c == '$' || c == '?' || c == '@' || (c == ':' && i+1 < len(s) && unicode.IsLetter(rune(s[i+1]))):
			j := i + 1
			for j < len(s) && (s[j] == '_' || s[j] == '@' || unicode.IsLetter(rune(s[j])) || unicode.IsDigit(rune(s[j]))) {
				j++
			}
			r = append(r, token{tParam, s[i:j]})
			i = j
		case c >= '0' && c <= '9':
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.' || s[j] == 'e' || s[j] == 'E') {
				j++
			}
			r = append(r, token{tNumero, s[i:j]})
			i = j
		case c == '_' || c >= utf8.RuneSelf || unicode.IsLetter(rune(c)):
			j := i
			for j < len(s) {
				ru, n := utf8.DecodeRuneInString(s[j:])
				if ru != '_' && ru != '$' && !unicode.IsLetter(ru) && !unicode.IsDigit(ru) {
					break
				}
				j += n
			}
			if j == i {
				return nil, ErrNoAnalizable
			}
			r = append(r, token{tIdent, s[i:j]})
			i = j
		case strings.HasPrefix(s[i:], "::"):
			r = append(r, token{tSimbolo, "::"})
			i += 2
		default:
			switch c {
			case '(':
				profundidad++
			case ')':
				profundidad--
				if profundidad < 0 {
					return nil, ErrNoAnalizable
				}
			}
			r = append(r, token{tSimbolo, string(c)})
			i++
		}
		if len(r) > maxTokens {
			return nil, ErrNoAnalizable
		}
	}
	if profundidad != 0 {
		return nil, ErrNoAnalizable
	}
	for len(r) > 0 && r[len(r)-1].sim(";") {
		r = r[:len(r)-1]
	}
	return r, nil
}

// ---- Análisis ----

type origenRef struct {
	id string
	t  Transformacion
}

type fuenteFrom struct {
	alias    string
	nombre   string
	objeto   string
	columnas map[string][]origenRef
	orden    []string
	// conocidas: se conocen sus columnas; si no, cualquier columna es
	// incierta y se atribuye al objeto.
	conocidas bool
}

type salida struct {
	nombre   string
	origenes []origenRef
}

type analizador struct {
	toks     []token
	p        int
	f        Fuente
	ctes     map[string]*fuenteFrom
	nivel    int
	filtros  []origenRef
	uniones  []origenRef
	defecto  []string
	dialecto string
}

var finesCore = []string{"WHERE", "GROUP", "HAVING", "ORDER", "LIMIT", "OFFSET", "FETCH", "UNION", "INTERSECT", "EXCEPT", "WINDOW", "FOR"}

func (a *analizador) actual() token {
	if a.p < len(a.toks) {
		return a.toks[a.p]
	}
	return token{tSimbolo, ""}
}

func (a *analizador) fin() bool { return a.p >= len(a.toks) }

// segmento devuelve los tokens hasta una palabra de parada en el nivel 0 o
// hasta el paréntesis que cierra el nivel actual, sin consumirlos.
func (a *analizador) segmento(parada ...string) []token {
	ini, prof := a.p, 0
	for ; a.p < len(a.toks); a.p++ {
		t := a.toks[a.p]
		if prof == 0 && (t.sim(")") || t.kw(parada...) || (slices.Contains(parada, ",") && t.sim(","))) {
			break
		}
		if t.sim("(") {
			prof++
		} else if t.sim(")") {
			prof--
		}
	}
	return a.toks[ini:a.p]
}

// AnalizarVista calcula el linaje de columnas de una vista a partir de su
// SELECT. El texto se analiza en memoria y no se conserva.
func AnalizarVista(f Fuente, dialecto string, vista Objeto, definicion string) ([]Linaje, error) {
	if !slices.Contains(dialectos, dialecto) || len(definicion) > maxDefinicion {
		return nil, ErrNoAnalizable
	}
	toks, err := tokenizar(definicion, dialecto)
	if err != nil || len(toks) == 0 {
		return nil, ErrNoAnalizable
	}
	a := &analizador{toks: toks, f: f, ctes: map[string]*fuenteFrom{}, dialecto: dialecto,
		defecto: []string{vista.Esquema, "public", "dbo", "main"}}
	salidas, err := a.consulta()
	if err != nil || !a.fin() {
		return nil, ErrNoAnalizable
	}
	nombres := make([]string, len(salidas))
	for i, s := range salidas {
		nombres[i] = s.nombre
	}
	if len(vista.Columnas) == len(salidas) {
		for i := range salidas {
			nombres[i] = vista.Columnas[i].Nombre
		}
	}
	var r []Linaje
	for i, s := range salidas {
		if nombres[i] == "" {
			continue
		}
		if len(vista.Columnas) > 0 && indiceColumna(vista.Columnas, nombres[i]) < 0 {
			continue
		}
		destino := IDColumna(vista.Esquema, vista.Nombre, nombres[i])
		for _, o := range s.origenes {
			r = append(r, Linaje{Origen: o.id, Destino: destino, Transformacion: o.t})
		}
	}
	for _, o := range a.filtros {
		t := Filtro
		if o.t == Indeterminado {
			t = Indeterminado
		}
		r = append(r, Linaje{Origen: o.id, Destino: vista.ID, Transformacion: t})
	}
	for _, o := range a.uniones {
		t := Union
		if o.t == Indeterminado {
			t = Indeterminado
		}
		r = append(r, Linaje{Origen: o.id, Destino: vista.ID, Transformacion: t})
	}
	return ordenarLinaje(r), nil
}

// consulta: [WITH …] núcleo {UNION|INTERSECT|EXCEPT núcleo} [ORDER BY …].
func (a *analizador) consulta() ([]salida, error) {
	a.nivel++
	defer func() { a.nivel-- }()
	if a.nivel > maxAnidamiento {
		return nil, ErrNoAnalizable
	}
	if a.actual().kw("WITH") {
		a.p++
		if a.actual().kw("RECURSIVE") {
			a.p++
		}
		for {
			if !esIdent(a.actual()) {
				return nil, ErrNoAnalizable
			}
			nombre := strings.ToLower(a.actual().texto)
			a.p++
			var columnas []string
			if a.actual().sim("(") {
				a.p++
				for !a.actual().sim(")") && !a.fin() {
					if esIdent(a.actual()) {
						columnas = append(columnas, a.actual().texto)
					}
					a.p++
				}
				a.p++
			}
			if !a.actual().kw("AS") {
				return nil, ErrNoAnalizable
			}
			a.p++
			if a.actual().kw("NOT") {
				a.p++
			}
			if a.actual().kw("MATERIALIZED") {
				a.p++
			}
			sub, err := a.parentesis()
			if err != nil {
				return nil, err
			}
			a.ctes[nombre] = derivada(nombre, sub, columnas)
			if !a.actual().sim(",") {
				break
			}
			a.p++
		}
	}
	salidas, err := a.nucleo()
	if err != nil {
		return nil, err
	}
	combinada := false
	for a.actual().kw("UNION", "INTERSECT", "EXCEPT") {
		a.p++
		if a.actual().kw("ALL", "DISTINCT") {
			a.p++
		}
		otra, err := a.nucleo()
		if err != nil {
			return nil, err
		}
		combinada = true
		for i := range salidas {
			if i < len(otra) {
				salidas[i].origenes = append(salidas[i].origenes, otra[i].origenes...)
			}
		}
	}
	if combinada {
		for i := range salidas {
			for j := range salidas[i].origenes {
				if salidas[i].origenes[j].t == Proyeccion {
					salidas[i].origenes[j].t = Union
				}
			}
		}
	}
	// ORDER BY, LIMIT, OFFSET y FETCH no afectan al linaje.
	a.segmento()
	return salidas, nil
}

// parentesis analiza «( consulta )».
func (a *analizador) parentesis() ([]salida, error) {
	if !a.actual().sim("(") {
		return nil, ErrNoAnalizable
	}
	a.p++
	s, err := a.consulta()
	if err != nil {
		return nil, err
	}
	if !a.actual().sim(")") {
		return nil, ErrNoAnalizable
	}
	a.p++
	return s, nil
}

func derivada(alias string, sub []salida, columnas []string) *fuenteFrom {
	d := &fuenteFrom{alias: alias, nombre: alias, columnas: map[string][]origenRef{}, conocidas: true}
	for i, s := range sub {
		n := s.nombre
		if i < len(columnas) {
			n = columnas[i]
		}
		if n == "" {
			continue
		}
		k := strings.ToLower(n)
		d.columnas[k] = s.origenes
		d.orden = append(d.orden, k)
	}
	return d
}

func (a *analizador) nucleo() ([]salida, error) {
	if a.actual().sim("(") {
		return a.parentesis()
	}
	if !a.actual().kw("SELECT") {
		return nil, ErrNoAnalizable
	}
	a.p++
	for {
		switch {
		case a.actual().kw("DISTINCT"):
			a.p++
			if a.actual().kw("ON") {
				a.p++
				a.p++ // (
				a.segmento()
				a.p++ // )
			}
			continue
		case a.actual().kw("ALL"):
			a.p++
			continue
		case a.actual().kw("TOP"):
			a.p++
			if a.actual().sim("(") {
				a.p++
				a.segmento()
			}
			a.p++
			if a.actual().kw("PERCENT") {
				a.p++
			}
			continue
		}
		break
	}
	var items [][]token
	for {
		it := a.segmento(append([]string{",", "FROM"}, finesCore...)...)
		if len(it) == 0 {
			return nil, ErrNoAnalizable
		}
		items = append(items, it)
		if !a.actual().sim(",") {
			break
		}
		a.p++
	}
	var fuentes []*fuenteFrom
	var condiciones [][]token
	if a.actual().kw("FROM") {
		a.p++
		var err error
		fuentes, condiciones, err = a.desde()
		if err != nil {
			return nil, err
		}
	}
	for _, c := range condiciones {
		a.uniones = append(a.uniones, a.referencias(c, fuentes)...)
	}
	for a.actual().kw("WHERE", "GROUP", "HAVING", "WINDOW") {
		k := strings.ToUpper(a.actual().texto)
		a.p++
		if a.actual().kw("BY") {
			a.p++
		}
		seg := a.segmento(finesCore...)
		if k == "WHERE" || k == "HAVING" {
			a.filtros = append(a.filtros, a.referencias(seg, fuentes)...)
		}
	}
	var salidas []salida
	for _, it := range items {
		salidas = append(salidas, a.item(it, fuentes)...)
	}
	return salidas, nil
}

var palabrasUnion = []string{"JOIN", "INNER", "LEFT", "RIGHT", "FULL", "CROSS", "NATURAL", "OUTER", "STRAIGHT_JOIN"}

// desde analiza la lista de FROM y devuelve las fuentes y las condiciones
// de unión (ON y USING).
func (a *analizador) desde() ([]*fuenteFrom, [][]token, error) {
	var fuentes []*fuenteFrom
	var condiciones [][]token
	fu, err := a.referenciaTabla()
	if err != nil {
		return nil, nil, err
	}
	fuentes = append(fuentes, fu)
	for a.actual().sim(",") || a.actual().kw(palabrasUnion...) {
		if a.actual().sim(",") {
			a.p++
		} else {
			for a.actual().kw(palabrasUnion...) && !a.actual().kw("JOIN", "STRAIGHT_JOIN") {
				if a.actual().kw("CROSS", "OUTER") && a.p+1 < len(a.toks) && a.toks[a.p+1].kw("APPLY") {
					a.p++
					break
				}
				a.p++
			}
			a.p++ // JOIN o APPLY
		}
		otra, err := a.referenciaTabla()
		if err != nil {
			return nil, nil, err
		}
		fuentes = append(fuentes, otra)
		switch {
		case a.actual().kw("ON"):
			a.p++
			condiciones = append(condiciones, a.segmento(append([]string{","}, append(palabrasUnion, finesCore...)...)...))
		case a.actual().kw("USING"):
			a.p++
			if !a.actual().sim("(") {
				return nil, nil, ErrNoAnalizable
			}
			a.p++
			condiciones = append(condiciones, a.segmento())
			a.p++
		}
	}
	return fuentes, condiciones, nil
}

// referenciaTabla: nombre [AS] alias, (subconsulta) [AS] alias o función.
func (a *analizador) referenciaTabla() (*fuenteFrom, error) {
	var fu *fuenteFrom
	if a.actual().kw("LATERAL") {
		a.p++
	}
	switch {
	case a.actual().sim("("):
		if a.p+1 < len(a.toks) && a.toks[a.p+1].kw("SELECT", "WITH") {
			sub, err := a.parentesis()
			if err != nil {
				return nil, err
			}
			fu = derivada("", sub, nil)
		} else {
			return nil, ErrNoAnalizable
		}
	case esIdent(a.actual()):
		partes := []string{a.actual().texto}
		a.p++
		for a.actual().sim(".") && a.p+1 < len(a.toks) && esIdent(a.toks[a.p+1]) {
			partes = append(partes, a.toks[a.p+1].texto)
			a.p += 2
		}
		if a.actual().sim("(") {
			a.p++
			a.segmento()
			a.p++
			fu = &fuenteFrom{nombre: partes[len(partes)-1], columnas: map[string][]origenRef{}}
		} else {
			fu = a.resolverTabla(partes)
		}
	default:
		return nil, ErrNoAnalizable
	}
	if a.actual().kw("AS") {
		a.p++
	}
	if esIdent(a.actual()) && !a.actual().kw("LATERAL") {
		fu.alias = a.actual().texto
		a.p++
		if a.actual().sim("(") { // alias(col1, col2)
			a.p++
			a.segmento()
			a.p++
		}
	}
	if a.actual().kw("WITH") && a.p+1 < len(a.toks) && a.toks[a.p+1].sim("(") { // sugerencias de SQL Server
		a.p += 2
		a.segmento()
		a.p++
	}
	return fu, nil
}

func (a *analizador) resolverTabla(partes []string) *fuenteFrom {
	nombre := partes[len(partes)-1]
	if len(partes) == 1 {
		if c, ok := a.ctes[strings.ToLower(nombre)]; ok {
			cp := *c
			return &cp
		}
	}
	esquema := ""
	if len(partes) >= 2 {
		esquema = partes[len(partes)-2]
	}
	var candidatos []Objeto
	for _, o := range a.f.Objetos {
		if !conColumnas(o.Categoria) || !strings.EqualFold(o.Nombre, nombre) {
			continue
		}
		if esquema != "" && !strings.EqualFold(o.Esquema, esquema) {
			continue
		}
		candidatos = append(candidatos, o)
	}
	if len(candidatos) > 1 {
		for _, d := range a.defecto {
			for _, o := range candidatos {
				if strings.EqualFold(o.Esquema, d) {
					candidatos = []Objeto{o}
					break
				}
			}
			if len(candidatos) == 1 {
				break
			}
		}
	}
	fu := &fuenteFrom{nombre: nombre, columnas: map[string][]origenRef{}}
	if len(candidatos) != 1 {
		return fu
	}
	o := candidatos[0]
	fu.objeto = o.ID
	fu.conocidas = len(o.Columnas) > 0
	for _, c := range o.Columnas {
		k := strings.ToLower(c.Nombre)
		fu.columnas[k] = []origenRef{{IDColumna(o.Esquema, o.Nombre, c.Nombre), Proyeccion}}
		fu.orden = append(fu.orden, k)
	}
	return fu
}

func (fu *fuenteFrom) responde(nombre string) bool {
	return (fu.alias != "" && strings.EqualFold(fu.alias, nombre)) || (fu.alias == "" && strings.EqualFold(fu.nombre, nombre))
}

// columna resuelve una referencia [tabla.]columna.
func columna(partes []string, fuentes []*fuenteFrom) []origenRef {
	col := strings.ToLower(partes[len(partes)-1])
	var candidatas []*fuenteFrom
	if len(partes) >= 2 {
		tabla := partes[len(partes)-2]
		for _, fu := range fuentes {
			if fu.responde(tabla) || (fu.alias != "" && strings.EqualFold(fu.nombre, tabla) && len(partes) >= 3) {
				candidatas = append(candidatas, fu)
			}
		}
	} else {
		for _, fu := range fuentes {
			if _, ok := fu.columnas[col]; ok || (!fu.conocidas && fu.objeto != "") {
				candidatas = append(candidatas, fu)
			}
		}
	}
	if len(candidatas) == 1 {
		fu := candidatas[0]
		if o, ok := fu.columnas[col]; ok {
			return slices.Clone(o)
		}
		if fu.objeto != "" {
			return []origenRef{{fu.objeto, Indeterminado}}
		}
		return nil
	}
	var r []origenRef
	for _, fu := range candidatas {
		if fu.objeto != "" {
			r = append(r, origenRef{fu.objeto, Indeterminado})
			continue
		}
		for _, o := range fu.columnas[col] {
			r = append(r, origenRef{o.id, Indeterminado})
		}
	}
	return r
}

var (
	agregados    = strings.Fields("SUM COUNT AVG MIN MAX STRING_AGG ARRAY_AGG GROUP_CONCAT LISTAGG STDDEV STDDEV_POP STDDEV_SAMP VARIANCE VAR_POP VAR_SAMP BOOL_AND BOOL_OR EVERY JSON_AGG JSONB_AGG COUNT_BIG STDEV VAR TOTAL")
	conversiones = strings.Fields("CAST TRY_CAST CONVERT TRY_CONVERT EXTRACT DATE DATETIME TO_CHAR TO_DATE TO_NUMBER TO_TIMESTAMP DATE_TRUNC DATE_FORMAT STRFTIME FORMAT PARSE TRY_PARSE")
)

// referencias devuelve las columnas citadas en una expresión con su tipo de
// transformación: agregación dentro de una función de agregado, conversión
// dentro de una conversión o con «::», proyección en otro caso.
func (a *analizador) referencias(toks []token, fuentes []*fuenteFrom) []origenRef {
	type marco struct {
		funcion string
		inicio  int
	}
	var pila []marco
	var r []origenRef
	saltarHasta := -1
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		if saltarHasta >= 0 {
			if t.sim("(") {
				pila = append(pila, marco{"", len(r)})
			}
			if t.sim(")") {
				if len(pila)-1 < saltarHasta {
					saltarHasta = -1
				} else {
					pila = pila[:len(pila)-1]
					continue
				}
			} else {
				continue
			}
		}
		switch {
		case t.sim("("):
			f := ""
			if i > 0 && (toks[i-1].tipo == tIdent || toks[i-1].tipo == tCitado) {
				f = strings.ToUpper(toks[i-1].texto)
			}
			if i+1 < len(toks) && toks[i+1].kw("SELECT", "WITH") {
				fin := cierre(toks, i)
				sub := &analizador{toks: toks[i+1 : fin], f: a.f, ctes: a.ctes, nivel: a.nivel, defecto: a.defecto, dialecto: a.dialecto}
				if s, err := sub.consulta(); err == nil {
					for _, x := range s {
						for _, o := range x.origenes {
							r = append(r, origenRef{o.id, Indeterminado})
						}
					}
				}
				i = fin
				continue
			}
			pila = append(pila, marco{f, len(r)})
		case t.sim(")"):
			if len(pila) > 0 {
				m := pila[len(pila)-1]
				pila = pila[:len(pila)-1]
				if i+1 < len(toks) && toks[i+1].sim("::") {
					for j := m.inicio; j < len(r); j++ {
						r[j].t = combinar(r[j].t, Conversion)
					}
				}
			}
		case t.sim("::"):
			// Tipo de la conversión: un nombre y, quizá, sus parámetros.
			if i+1 < len(toks) {
				i++
				if i+1 < len(toks) && toks[i+1].sim("(") {
					i = cierre(toks, i+1)
				}
			}
		case t.kw("AS") && len(pila) > 0 && slices.Contains([]string{"CAST", "TRY_CAST"}, pila[len(pila)-1].funcion):
			saltarHasta = len(pila) - 1
		case esIdent(t):
			if i+1 < len(toks) && toks[i+1].sim("(") {
				continue // nombre de función
			}
			if i > 0 && toks[i-1].sim(".") {
				continue
			}
			partes := []string{t.texto}
			j := i
			for j+2 < len(toks) && toks[j+1].sim(".") && (esIdent(toks[j+2]) || toks[j+2].sim("*")) {
				partes = append(partes, toks[j+2].texto)
				j += 2
			}
			i = j
			if partes[len(partes)-1] == "*" {
				continue
			}
			tr := Proyeccion
			for _, m := range pila {
				switch {
				case slices.Contains(agregados, m.funcion):
					tr = combinar(tr, Agregacion)
				case slices.Contains(conversiones, m.funcion):
					tr = combinar(tr, Conversion)
				}
			}
			conv := i+1 < len(toks) && toks[i+1].sim("::")
			for _, o := range columna(partes, fuentes) {
				o.t = combinar(o.t, tr)
				if conv {
					o.t = combinar(o.t, Conversion)
				}
				r = append(r, o)
			}
		}
	}
	return r
}

func cierre(toks []token, i int) int {
	prof := 0
	for j := i; j < len(toks); j++ {
		if toks[j].sim("(") {
			prof++
		} else if toks[j].sim(")") {
			prof--
			if prof == 0 {
				return j
			}
		}
	}
	return len(toks) - 1
}

func tieneAgregado(toks []token) bool {
	for i := 0; i+1 < len(toks); i++ {
		if toks[i+1].sim("(") && (toks[i].tipo == tIdent) && slices.Contains(agregados, strings.ToUpper(toks[i].texto)) {
			return true
		}
	}
	return false
}

// item analiza un elemento de la lista de SELECT: *, t.*, o expresión con
// alias opcional.
func (a *analizador) item(toks []token, fuentes []*fuenteFrom) []salida {
	if len(toks) == 1 && toks[0].sim("*") {
		var r []salida
		for _, fu := range fuentes {
			r = append(r, expandir(fu)...)
		}
		return r
	}
	if n := len(toks); n >= 3 && toks[n-1].sim("*") && toks[n-2].sim(".") {
		for _, fu := range fuentes {
			if fu.responde(toks[n-3].texto) {
				return expandir(fu)
			}
		}
		return nil
	}
	alias := ""
	if n := len(toks); n >= 2 && esIdent(toks[n-1]) {
		prev := toks[n-2]
		switch {
		case prev.kw("AS"):
			alias, toks = toks[n-1].texto, toks[:n-2]
		case !prev.sim(".") && !prev.sim("::") && (esIdent(prev) || prev.sim(")") || prev.tipo == tNumero || prev.tipo == tCadena || prev.kw("END")):
			alias, toks = toks[n-1].texto, toks[:n-1]
		}
	}
	s := salida{nombre: alias, origenes: a.referencias(toks, fuentes)}
	if s.nombre == "" && len(toks) > 0 && esIdent(toks[len(toks)-1]) {
		s.nombre = toks[len(toks)-1].texto
	}
	if len(s.origenes) == 0 && tieneAgregado(toks) {
		for _, fu := range fuentes {
			if fu.objeto != "" {
				s.origenes = append(s.origenes, origenRef{fu.objeto, Agregacion})
			}
		}
	}
	return []salida{s}
}

func expandir(fu *fuenteFrom) []salida {
	var r []salida
	for _, k := range fu.orden {
		r = append(r, salida{nombre: k, origenes: slices.Clone(fu.columnas[k])})
	}
	return r
}
