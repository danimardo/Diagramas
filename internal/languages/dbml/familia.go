package dbml

import (
	"slices"
	"strings"
)

// Familias de tipo de dato con las que se dibuja el icono de un campo
// (006 RF-054c). La interfaz y la exportación solo conocen estas.
const (
	FamiliaNumero  = "numero"
	FamiliaTexto   = "texto"
	FamiliaFecha   = "fecha"
	FamiliaLogico  = "logico"
	FamiliaEnum    = "enumeracion"
	FamiliaJSON    = "json"
	FamiliaBinario = "binario"
	FamiliaID      = "identificador"
	FamiliaOtro    = "otro"
)

// Tipos de PostgreSQL, SQL Server, MySQL, MariaDB, SQLite y Oracle, sin
// argumentos y en minúsculas. «bit» se trata aparte: depende de su longitud.
var familias = map[string][]string{
	FamiliaNumero: {"int", "int2", "int4", "int8", "integer", "smallint", "bigint", "tinyint", "mediumint", "serial", "serial2", "serial4", "serial8",
		"smallserial", "bigserial", "decimal", "dec", "numeric", "fixed", "real", "float", "float4", "float8", "double", "double precision",
		"money", "smallmoney", "number", "binary_float", "binary_double", "binary_integer", "pls_integer", "oid"},
	FamiliaTexto: {"char", "character", "varchar", "character varying", "char varying", "nchar", "nvarchar", "national character varying",
		"nvarchar2", "varchar2", "text", "tinytext", "mediumtext", "longtext", "ntext", "clob", "nclob", "citext", "long", "long varchar",
		"string", "xml", "sysname", "name", "bpchar"},
	FamiliaFecha:   {"date", "time", "datetime", "datetime2", "smalldatetime", "datetimeoffset", "timestamp", "timestamptz", "timetz", "interval", "year"},
	FamiliaLogico:  {"bool", "boolean"},
	FamiliaEnum:    {"enum", "set"},
	FamiliaJSON:    {"json", "jsonb"},
	FamiliaBinario: {"binary", "varbinary", "blob", "tinyblob", "mediumblob", "longblob", "bytea", "image", "raw", "long raw", "bfile", "rowversion", "bit varying", "varbit"},
	FamiliaID:      {"uuid", "uniqueidentifier", "guid"},
}

// Familia clasifica un tipo escrito en la fuente.
func Familia(tipo string) string {
	t := strings.ToLower(strings.TrimSpace(tipo))
	if strings.HasSuffix(t, "]") {
		return FamiliaOtro // Una matriz no es de la familia de sus elementos.
	}
	args := ""
	if i := strings.IndexByte(t, '('); i >= 0 {
		resto := ""
		if j := strings.IndexByte(t[i:], ')'); j >= 0 {
			args, resto = strings.TrimSpace(t[i+1:i+j]), t[i+j+1:]
		}
		t = t[:i] + " " + resto
	}
	t = strings.ReplaceAll(t, `"`, "")
	palabras := strings.Fields(t)
	// Modificadores que no cambian la familia.
	palabras = slices.DeleteFunc(palabras, func(p string) bool { return p == "unsigned" || p == "signed" || p == "zerofill" })
	if len(palabras) == 0 {
		return FamiliaOtro
	}
	// Un nombre calificado por su esquema se clasifica por su última parte.
	if i := strings.LastIndexByte(palabras[0], '.'); i >= 0 {
		palabras[0] = palabras[0][i+1:]
	}
	switch palabras[0] {
	case "timestamp", "time", "interval":
		return FamiliaFecha // with/without time zone, day to second, year to month…
	}
	base := strings.Join(palabras, " ")
	switch base {
	case "bit":
		if args == "" || args == "1" {
			return FamiliaLogico
		}
		return FamiliaBinario
	case "tinyint":
		if args == "1" {
			return FamiliaLogico
		}
	}
	for familia, tipos := range familias {
		if slices.Contains(tipos, base) {
			return familia
		}
	}
	return FamiliaOtro
}
