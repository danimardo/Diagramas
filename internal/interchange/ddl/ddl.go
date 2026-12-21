// Package ddl representa un esquema relacional neutro (tablas, columnas,
// claves, índices y claves foráneas físicas) y exporta DDL por dialecto sin
// ejecutar nada (011 RF-117, D-011-3). Lo comparten la importación de SQL de
// 011, la comparación de 014 y las migraciones de 015: no conoce perfiles,
// servicios ni documentos. Cada dialecto aporta un Emisor; los de
// PostgreSQL, SQL Server y MySQL los aporta el adaptador de @dbml/core y el
// de SQLite es propio (internal/interchange/sql/sqlite).
package ddl

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/validation"
)

// Códigos estables.
const (
	CodigoDialectoNoAdmitido    = "DDL-DIALECTO-NO-ADMITIDO"
	CodigoIdentificadorNoValido = "DDL-IDENTIFICADOR-NO-VALIDO"
	CodigoColision              = "DDL-COLISION"
	// CodigoSinEquivalente: construcción sin equivalente en el dialecto; se
	// advierte y no se inventa (RF-117). Parámetro construccion.
	CodigoSinEquivalente = "DDL-SIN-EQUIVALENTE"
	// CodigoRelacionOmitida: relación lógica o sugerida que no se exporta
	// como clave foránea (RF-055, RF-117). Informativo.
	CodigoRelacionOmitida = "DDL-RELACION-OMITIDA"
)

// Ref nombra una tabla.
type Ref struct {
	Esquema string
	Nombre  string
}

// Predeterminado de una columna: Tipo es number, string, boolean o
// expression, como en @dbml/core.
type Predeterminado struct {
	Valor string
	Tipo  string
}

// Columna de una tabla.
type Columna struct {
	Nombre         string
	Tipo           string
	NoNula         bool
	Unica          bool
	Incremento     bool
	Predeterminado *Predeterminado
	// Enumeracion: valores admitidos si el tipo es una enumeración.
	Enumeracion []string
}

// Indice no primario.
type Indice struct {
	Nombre   string
	Columnas []string
	Unico    bool
}

// Tabla del esquema.
type Tabla struct {
	Esquema       string
	Nombre        string
	Columnas      []Columna
	ClavePrimaria []string
	Indices       []Indice
}

// Ref devuelve la referencia a la tabla.
func (t *Tabla) Ref() Ref { return Ref{Esquema: t.Esquema, Nombre: t.Nombre} }

// ClaveForanea física.
type ClaveForanea struct {
	Nombre      string
	Tabla       Ref
	Columnas    []string
	Referencia  Ref
	ColumnasRef []string
}

// Esquema neutro. Solo contiene relaciones físicas.
type Esquema struct {
	Tablas         []Tabla
	ClavesForaneas []ClaveForanea
}

// Aviso de una exportación o conversión. Objeto identifica la tabla o la
// relación afectada.
type Aviso struct {
	Codigo     string
	Parametros map[string]string
}

// NuevoAviso compone un aviso con la construcción y el objeto afectados.
func NuevoAviso(codigo, construccion, objeto string) Aviso {
	p := map[string]string{"construccion": construccion}
	if objeto != "" {
		p["objeto"] = acotar(Comentario(objeto), 256)
	}
	return Aviso{Codigo: codigo, Parametros: p}
}

// Cabecera del archivo DDL. Documento es texto de la persona y se sanea.
type Cabecera struct {
	Documento string
	Dialecto  sql.Dialecto
	Version   string
}

// Texto devuelve tres líneas de comentario «-- ». No incluye fecha para que
// la salida sea reproducible.
func (c Cabecera) Texto() string {
	v := c.Version
	if v == "" {
		v = "1"
	}
	var b strings.Builder
	b.WriteString("-- Generado por Diagramas (formato DDL " + Comentario(v) + "). No se ha ejecutado.\n")
	b.WriteString("-- Dialecto: " + Comentario(string(c.Dialecto)) + "\n")
	b.WriteString("-- Documento: " + acotar(Comentario(c.Documento), 200) + "\n")
	return b.String()
}

// Comentario sanea un texto para una línea de comentario «--»: sin saltos de
// línea (incluidos U+2028 y U+2029), sin delimitadores de bloque y sin
// caracteres de control.
func Comentario(s string) string {
	s = strings.ToValidUTF8(s, "?")
	s = strings.Map(func(r rune) rune {
		switch {
		case r == '\r' || r == '\n' || r == '\u2028' || r == '\u2029' || r == '\u0085':
			return ' '
		case r < 0x20 || r == 0x7f:
			return -1
		}
		return r
	}, s)
	for strings.Contains(s, "/*") || strings.Contains(s, "*/") {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "/*", "/ *"), "*/", "* /")
	}
	return s
}

func acotar(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// límites de longitud de identificador: PostgreSQL en bytes (63, NAMEDATALEN
// − 1); MySQL y MariaDB en caracteres (64); SQL Server en caracteres (128).
var limites = map[sql.Dialecto]struct {
	n      int
	enByte bool
}{
	sql.PostgreSQL: {63, true},
	sql.MySQL:      {64, false},
	sql.MariaDB:    {64, false},
	sql.SQLServer:  {128, false},
	sql.SQLite:     {1024, false},
}

func identificadorNoValido(motivo string) error {
	return validation.Nuevo(CodigoIdentificadorNoValido, map[string]string{"motivo": motivo})
}

// Identificador entrecomilla un nombre en el dialecto, duplicando el
// carácter de cierre. Rechaza vacíos, NUL, UTF-8 no válido y longitudes que
// el dialecto truncaría: truncar inventaría otro nombre.
func Identificador(d sql.Dialecto, s string) (string, error) {
	lim, ok := limites[d]
	switch {
	case !ok:
		return "", validation.Nuevo(CodigoDialectoNoAdmitido, nil)
	case s == "":
		return "", identificadorNoValido("vacio")
	case !utf8.ValidString(s):
		return "", identificadorNoValido("utf8")
	case strings.ContainsRune(s, 0):
		return "", identificadorNoValido("nul")
	case lim.enByte && len(s) > lim.n, !lim.enByte && utf8.RuneCountInString(s) > lim.n:
		return "", validation.Nuevo(CodigoIdentificadorNoValido, map[string]string{"motivo": "longitud", "maximo": strconv.Itoa(lim.n)})
	}
	switch d {
	case sql.SQLServer:
		return "[" + strings.ReplaceAll(s, "]", "]]") + "]", nil
	case sql.MySQL, sql.MariaDB:
		return "`" + strings.ReplaceAll(s, "`", "``") + "`", nil
	default:
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`, nil
	}
}

// Cadena devuelve un literal de cadena SQL con la comilla simple duplicada.
// En MySQL y MariaDB también se duplica la barra, que allí es escape.
func Cadena(d sql.Dialecto, s string) string {
	if d == sql.MySQL || d == sql.MariaDB {
		s = strings.ReplaceAll(s, `\`, `\\`)
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

// Emisor genera el DDL de un dialecto.
type Emisor interface {
	Emitir(e Esquema, c Cabecera) (string, []Aviso, error)
}

// Exportar genera el DDL con el emisor del dialecto. Sin emisor devuelve
// DDL-DIALECTO-NO-ADMITIDO.
func Exportar(e Esquema, d sql.Dialecto, c Cabecera, emisores map[sql.Dialecto]Emisor) (string, []Aviso, error) {
	em, ok := emisores[d]
	if !ok || em == nil {
		return "", nil, validation.Nuevo(CodigoDialectoNoAdmitido, map[string]string{"dialecto": acotar(Comentario(string(d)), 32)})
	}
	c.Dialecto = d
	return em.Emitir(e, c)
}
