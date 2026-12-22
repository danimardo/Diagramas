// Package sql divide texto SQL en sentencias y detecta su dialecto, sin
// ejecutar nada ni abrir conexiones (011 R-006, RF-068). Respeta comillas,
// identificadores delimitados, comentarios, bloques con dólar de PostgreSQL,
// el separador GO de SQL Server, DELIMITER de MySQL y los disparadores de
// SQLite. No conoce el modelo de 006 ni la importación de 011: lo reutilizan
// 014 y 015.
package sql

import (
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// Dialecto de SQL.
type Dialecto string

// Dialectos de la primera versión (D-011-3). El vacío es genérico: comillas
// simples, dobles e invertidas, comentarios -- y /* */ y bloques con dólar.
const (
	PostgreSQL Dialecto = "postgres"
	SQLServer  Dialecto = "mssql"
	MySQL      Dialecto = "mysql"
	MariaDB    Dialecto = "mariadb"
	SQLite     Dialecto = "sqlite"
)

// Dialectos admitidos, en orden estable.
var Dialectos = []Dialecto{PostgreSQL, SQLServer, MySQL, MariaDB, SQLite}

// Códigos estables.
const (
	CodigoTopeSuperado        = "IMP-TOPE-SUPERADO"
	CodigoDialectoNoAdmitido  = "SQL-DIALECTO-NO-ADMITIDO"
	CodigoCadenaSinCerrar     = "SQL-CADENA-SIN-CERRAR"
	CodigoComentarioSinCerrar = "SQL-COMENTARIO-SIN-CERRAR"
	CodigoDolarSinCerrar      = "SQL-DOLAR-SIN-CERRAR"
	CodigoDescartada          = "SQL-SENTENCIA-DESCARTADA"
	CodigoConstruccionPropia  = "SQL-CONSTRUCCION-PROPIA"
	CodigoDirectivaCliente    = "SQL-DIRECTIVA-CLIENTE"
)

// Topes por omisión (VAL-003).
const (
	MaxBytesPorOmision      = 16 << 20
	MaxSentenciasPorOmision = 100000
	maxPalabras             = 8
)

// Clase de una sentencia.
type Clase string

// Clases.
const (
	// ClaseDDL: CREATE, ALTER, DROP, COMMENT y RENAME.
	ClaseDDL Clase = "ddl"
	// ClaseDatos: INSERT, UPDATE, DELETE y afines; se descartan con aviso.
	ClaseDatos Clase = "datos"
	// ClaseOtra: cualquier otra (SELECT, SET, GRANT…).
	ClaseOtra Clase = "otra"
)

// Opciones de la división.
type Opciones struct {
	Dialecto      Dialecto
	MaxBytes      int
	MaxSentencias int
}

// Sentencia del texto. Desde y Hasta son bytes del texto original; Texto
// excluye los comentarios previos y el terminador.
type Sentencia struct {
	Texto       string
	Desde       int
	Hasta       int
	Linea       int
	Columna     int // en runas, base 1
	Clase       Clase
	Verbo       string // primera palabra en mayúsculas: CREATE, ALTER…
	Objeto      string // TABLE, INDEX… tras los modificadores; vacío si no aplica
	Descartada  bool
	palabras    []string
	bloque      int
	soloHastaGO bool
}

// Incidencia es un aviso o un error con su línea. Sus parámetros nunca
// contienen texto del archivo.
type Incidencia struct {
	Codigo     string
	Linea      int
	Parametros map[string]string
}

// Division es el resultado: sentencias en orden, avisos y errores. Un error
// detiene la división en su línea y conserva lo anterior.
type Division struct {
	Sentencias []Sentencia
	Avisos     []Incidencia
	Errores    []Incidencia
}

// Dividir separa el texto en sentencias. Solo devuelve error por un dialecto
// desconocido o un tope superado; los problemas del texto van en Errores.
func Dividir(texto string, op Opciones) (Division, error) {
	if op.Dialecto != "" && !slices.Contains(Dialectos, op.Dialecto) {
		return Division{}, validation.Nuevo(CodigoDialectoNoAdmitido, nil)
	}
	if op.MaxBytes <= 0 {
		op.MaxBytes = MaxBytesPorOmision
	}
	if op.MaxSentencias <= 0 {
		op.MaxSentencias = MaxSentenciasPorOmision
	}
	if len(texto) > op.MaxBytes {
		return Division{}, validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": "bytes", "maximo": strconv.Itoa(op.MaxBytes)})
	}
	d := &divisor{src: texto, dia: op.Dialecto, delim: ";", max: op.MaxSentencias}
	d.lineas = append(d.lineas, 0)
	for i := range len(texto) {
		if texto[i] == '\n' {
			d.lineas = append(d.lineas, i+1)
		}
	}
	if err := d.dividir(); err != nil {
		return Division{}, err
	}
	return d.res, nil
}

type divisor struct {
	src    string
	dia    Dialecto
	delim  string
	max    int
	lineas []int
	res    Division
	actual *Sentencia
	ultimo int // byte siguiente al último token de la sentencia actual
}

func (d *divisor) mysql() bool { return d.dia == MySQL || d.dia == MariaDB }

func (d *divisor) linea(b int) int {
	return sort.Search(len(d.lineas), func(i int) bool { return d.lineas[i] > b })
}

func (d *divisor) error(codigo string, b int) {
	d.res.Errores = append(d.res.Errores, Incidencia{Codigo: codigo, Linea: d.linea(b)})
}

func (d *divisor) aviso(codigo string, b int, p map[string]string) {
	d.res.Avisos = append(d.res.Avisos, Incidencia{Codigo: codigo, Linea: d.linea(b), Parametros: p})
}

func (d *divisor) inicioDeLinea(i int) bool {
	for j := i - 1; j >= 0; j-- {
		switch d.src[j] {
		case '\n':
			return true
		case ' ', '\t', '\r':
		default:
			return false
		}
	}
	return true
}

func finDeLinea(s string, i int) int {
	if k := strings.IndexByte(s[i:], '\n'); k >= 0 {
		return i + k
	}
	return len(s)
}

// espacioUnicode devuelve la longitud de un espacio no ASCII al comienzo
// de s, o 0.
func espacioUnicode(s string) int {
	r, n := utf8.DecodeRuneInString(s)
	if unicode.IsSpace(r) {
		return n
	}
	return 0
}

func esPalabra(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// tokenDe marca el comienzo de la sentencia y su último token.
func (d *divisor) token(desde, hasta int) {
	if d.actual == nil {
		d.actual = &Sentencia{Desde: desde}
	}
	d.ultimo = hasta
}

func (d *divisor) cerrar() error {
	s := d.actual
	d.actual = nil
	if s == nil {
		return nil
	}
	if len(d.res.Sentencias) >= d.max {
		return validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": "sentencias", "maximo": strconv.Itoa(d.max)})
	}
	s.Hasta = d.ultimo
	s.Texto = d.src[s.Desde:s.Hasta]
	s.Linea = d.linea(s.Desde)
	s.Columna = utf8.RuneCountInString(d.src[d.lineas[s.Linea-1]:s.Desde]) + 1
	clasificar(s)
	switch {
	case s.Clase == ClaseDatos:
		s.Descartada = true
		d.aviso(CodigoDescartada, s.Desde, map[string]string{"verbo": s.Verbo})
	case d.dia == MariaDB && len(s.palabras) > 2 && s.Verbo == "CREATE" && s.palabras[1] == "OR" && s.palabras[2] == "REPLACE":
		d.aviso(CodigoConstruccionPropia, s.Desde, map[string]string{"construccion": "create-or-replace"})
	case d.dia == MariaDB && s.Verbo == "CREATE" && s.Objeto == "SEQUENCE":
		d.aviso(CodigoConstruccionPropia, s.Desde, map[string]string{"construccion": "sequence"})
	}
	s.palabras = nil
	d.res.Sentencias = append(d.res.Sentencias, *s)
	return nil
}

var (
	modificadores = []string{"OR", "REPLACE", "UNIQUE", "TEMP", "TEMPORARY", "GLOBAL", "LOCAL", "UNLOGGED", "VIRTUAL", "CLUSTERED", "NONCLUSTERED", "MATERIALIZED", "RECURSIVE", "FULLTEXT", "SPATIAL", "ONLINE", "IF", "NOT", "EXISTS"}
	verbosDDL     = []string{"CREATE", "ALTER", "DROP", "COMMENT", "RENAME"}
	verbosDatos   = []string{"INSERT", "UPDATE", "DELETE", "MERGE", "REPLACE", "UPSERT", "COPY", "TRUNCATE"}
)

func clasificar(s *Sentencia) {
	s.Clase = ClaseOtra
	if len(s.palabras) == 0 {
		return
	}
	s.Verbo = s.palabras[0]
	switch {
	case slices.Contains(verbosDatos, s.Verbo):
		s.Clase = ClaseDatos
	case slices.Contains(verbosDDL, s.Verbo):
		s.Clase = ClaseDDL
		resto := s.palabras[1:]
		if s.Verbo == "COMMENT" && len(resto) > 1 && resto[0] == "ON" {
			resto = resto[1:]
		}
		for _, p := range resto {
			if !slices.Contains(modificadores, p) {
				s.Objeto = p
				break
			}
		}
	}
}

// palabra registra una palabra clave de la sentencia actual.
func (d *divisor) palabra(p string) {
	s := d.actual
	u := strings.ToUpper(p)
	if len(s.palabras) < maxPalabras {
		s.palabras = append(s.palabras, u)
		if len(s.palabras) <= 6 {
			// SQL Server: los cuerpos de procedimientos, funciones,
			// disparadores y vistas acaban en GO.
			if d.dia == SQLServer && (s.palabras[0] == "CREATE" || s.palabras[0] == "ALTER") && slices.Contains([]string{"PROCEDURE", "PROC", "FUNCTION", "TRIGGER", "VIEW"}, u) {
				s.soloHastaGO = true
			}
		}
	}
	// SQLite: dentro de CREATE TRIGGER, BEGIN… END y CASE… END anidan.
	if d.dia == SQLite && len(s.palabras) > 1 && s.palabras[0] == "CREATE" && slices.Contains(s.palabras, "TRIGGER") {
		switch u {
		case "BEGIN", "CASE":
			s.bloque++
		case "END":
			s.bloque = max(0, s.bloque-1)
		}
	}
}

func (d *divisor) dividir() error {
	src := d.src
	i := 0
	for i < len(src) {
		c := src[i]
		// Directivas de línea, solo entre sentencias o al comienzo de línea.
		if d.dia == SQLServer && (c == 'G' || c == 'g') && d.inicioDeLinea(i) {
			if fin, ok := d.lineaGO(i); ok {
				if err := d.cerrar(); err != nil {
					return err
				}
				i = fin
				continue
			}
		}
		if d.mysql() && d.actual == nil && (c == 'D' || c == 'd') && d.inicioDeLinea(i) {
			if fin, ok := d.lineaDelimiter(i); ok {
				i = fin
				continue
			}
		}
		if d.actual != nil && d.actual.bloque == 0 && !d.actual.soloHastaGO && strings.HasPrefix(src[i:], d.delim) {
			if err := d.cerrar(); err != nil {
				return err
			}
			i += len(d.delim)
			continue
		}
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\v' || c == '\f':
			i++
		case c >= 0x80 && espacioUnicode(src[i:]) > 0:
			i += espacioUnicode(src[i:])
		case c == '-' && i+1 < len(src) && src[i+1] == '-', c == '#' && d.mysql():
			i = finDeLinea(src, i)
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			fin, ok := d.comentario(i)
			if !ok {
				d.error(CodigoComentarioSinCerrar, i)
				return nil
			}
			i = fin
		case c == '\'':
			fin, ok := d.comillas(i, '\'', d.mysql() || d.escapeE(i))
			if !ok {
				d.error(CodigoCadenaSinCerrar, i)
				return nil
			}
			d.token(i, fin)
			i = fin
		case c == '"':
			fin, ok := d.comillas(i, '"', d.mysql())
			if !ok {
				d.error(CodigoCadenaSinCerrar, i)
				return nil
			}
			d.token(i, fin)
			i = fin
		case c == '`' && d.dia != PostgreSQL && d.dia != SQLServer:
			fin, ok := d.comillas(i, '`', false)
			if !ok {
				d.error(CodigoCadenaSinCerrar, i)
				return nil
			}
			d.token(i, fin)
			i = fin
		case c == '[' && (d.dia == SQLServer || d.dia == SQLite):
			fin, ok := d.comillas(i, ']', false)
			if !ok {
				d.error(CodigoCadenaSinCerrar, i)
				return nil
			}
			d.token(i, fin)
			i = fin
		case c == '$' && (d.dia == PostgreSQL || d.dia == ""):
			if etq, ok := etiquetaDolar(src, i); ok {
				k := strings.Index(src[i+len(etq):], etq)
				if k < 0 {
					d.error(CodigoDolarSinCerrar, i)
					return nil
				}
				fin := i + len(etq) + k + len(etq)
				d.token(i, fin)
				i = fin
				continue
			}
			d.token(i, i+1)
			i++
		case esPalabra(c):
			j := i
			for j < len(src) && esPalabra(src[j]) {
				j++
			}
			d.token(i, j)
			d.palabra(src[i:j])
			i = j
		default:
			d.token(i, i+1)
			i++
		}
	}
	return d.cerrar()
}

// escapeE indica una cadena E'…' de PostgreSQL, con escapes de barra.
func (d *divisor) escapeE(i int) bool {
	return (d.dia == PostgreSQL || d.dia == "") && i > 0 && (d.src[i-1] == 'E' || d.src[i-1] == 'e') && (i < 2 || !esPalabra(d.src[i-2]))
}

// comillas devuelve el byte siguiente al cierre; el cierre duplicado es un
// escape y, con barra, también lo es «\x».
func (d *divisor) comillas(i int, cierre byte, barra bool) (int, bool) {
	src := d.src
	for j := i + 1; j < len(src); j++ {
		switch {
		case barra && src[j] == '\\':
			j++
		case src[j] == cierre:
			if j+1 < len(src) && src[j+1] == cierre {
				j++
				continue
			}
			return j + 1, true
		}
	}
	return 0, false
}

// comentario devuelve el byte siguiente al cierre; PostgreSQL anida.
func (d *divisor) comentario(i int) (int, bool) {
	src := d.src
	nivel := 0
	for j := i; j+1 < len(src); j++ {
		switch {
		case src[j] == '/' && src[j+1] == '*':
			if nivel == 0 || d.dia == PostgreSQL {
				nivel++
			}
			j++
		case src[j] == '*' && src[j+1] == '/':
			nivel--
			j++
			if nivel == 0 {
				return j + 1, true
			}
		}
	}
	return 0, false
}

// etiquetaDolar reconoce $$ o $etiqueta$ que no siga a una palabra.
func etiquetaDolar(s string, i int) (string, bool) {
	if i > 0 && esPalabra(s[i-1]) {
		return "", false
	}
	j := i + 1
	if j < len(s) && s[j] >= '0' && s[j] <= '9' {
		return "", false
	}
	for j < len(s) && esPalabra(s[j]) && s[j] < 0x80 {
		j++
	}
	if j < len(s) && s[j] == '$' {
		return s[i : j+1], true
	}
	return "", false
}

// lineaGO reconoce una línea «GO [n]» de SQL Server y devuelve su final.
func (d *divisor) lineaGO(i int) (int, bool) {
	fin := finDeLinea(d.src, i)
	l := strings.TrimSpace(d.src[i:fin])
	if len(l) < 2 || !strings.EqualFold(l[:2], "GO") {
		return 0, false
	}
	resto := strings.TrimSpace(l[2:])
	if resto != "" {
		if _, err := strconv.Atoi(resto); err != nil {
			return 0, false
		}
	}
	return fin, true
}

// lineaDelimiter reconoce «DELIMITER x» del cliente de MySQL.
func (d *divisor) lineaDelimiter(i int) (int, bool) {
	fin := finDeLinea(d.src, i)
	campos := strings.Fields(d.src[i:fin])
	if len(campos) != 2 || !strings.EqualFold(campos[0], "DELIMITER") {
		return 0, false
	}
	d.delim = campos[1]
	d.aviso(CodigoDirectivaCliente, i, map[string]string{"directiva": "delimiter"})
	return fin, true
}
