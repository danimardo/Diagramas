//go:build bases

package bases

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/url"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	isql "diagramas/internal/interchange/sql"
	"diagramas/internal/migrations/emit"
)

// 015 T011 y T020: el arnés valida la sintaxis del SQL que genera la
// aplicación ejecutándolo en bases desechables creadas por el propio arnés
// (contenedor efímero, solo en 127.0.0.1). La aplicación nunca ejecuta nada.

// ErrCadenaAjena indica una cadena que no apunta a una base del arnés.
var ErrCadenaAjena = errors.New("cadena de conexión no permitida: solo bases desechables en loopback")

// ValidarCadena acepta únicamente cadenas hacia el propio equipo (loopback).
// Rechaza cualquier nombre de host, IP privada o pública, y las cadenas que
// no se pueden interpretar (R2-25).
func ValidarCadena(cadena string) error {
	u, err := url.Parse(cadena)
	if err != nil || u.Host == "" {
		return ErrCadenaAjena
	}
	host := u.Hostname()
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	if strings.EqualFold(host, "localhost") {
		return nil
	}
	return ErrCadenaAjena
}

func TestElArnesRechazaCadenasAjenas(t *testing.T) {
	for _, c := range []string{
		"postgres://u:p@db.ejemplo.com:5432/x", "postgres://u:p@10.0.0.5:5432/x", "sqlserver://u:p@192.168.1.4:1433",
		"mysql://u:p@landing-landing-1:3306/x", "postgres://u:p@jesus-lorenzo-web-1/x", "postgres://u:p@127.0.0.1.evil.com/x",
		"", "no es una url", "postgres:///x",
	} {
		if err := ValidarCadena(c); !errors.Is(err, ErrCadenaAjena) {
			t.Errorf("%q: se esperaba rechazo, llegó %v", c, err)
		}
	}
	for _, c := range []string{"postgres://u:p@127.0.0.1:5432/x", "sqlserver://u:p@localhost:1433", "postgres://u:p@[::1]:5432/x"} {
		if err := ValidarCadena(c); err != nil {
			t.Errorf("%q: %v", c, err)
		}
	}
}

func TestLasBasesDelArnesEstanEnLoopback(t *testing.T) {
	b := Postgres(t)
	if err := ValidarCadena(b.URLPostgres(b.admin)); err != nil {
		t.Fatal(err)
	}
}

func secuencia(esq string) []emit.Op {
	str := func(n string, t, tp string, nula bool) emit.Columna {
		return emit.Columna{Nombre: n, Tipo: tp, Nula: nula}
	}
	return []emit.Op{
		{Tipo: emit.CrearTabla, Esquema: esq, Tabla: "pedido", Definiciones: []emit.Columna{str("id", "", "integer", false), str("nombre", "", "varchar(50)", true)}, Clave: []string{"id"}},
		{Tipo: emit.CrearTabla, Esquema: esq, Tabla: "cliente", Definiciones: []emit.Columna{str("id", "", "integer", false)}, Clave: []string{"id"}},
		{Tipo: emit.AnadirColumna, Esquema: esq, Tabla: "pedido", Columna: "cliente_id", TipoDespues: "integer", Nula: true},
		{Tipo: emit.CrearForanea, Esquema: esq, Tabla: "pedido", Nombre: "fk_pedido_cliente", Columnas: []string{"cliente_id"}, RefEsquema: esq, RefTabla: "cliente", RefColumnas: []string{"id"}, AlBorrar: "CASCADE"},
		{Tipo: emit.CrearIndice, Esquema: esq, Tabla: "pedido", Nombre: "ix_pedido_nombre", Columnas: []string{"nombre"}},
		{Tipo: emit.CrearUnica, Esquema: esq, Tabla: "pedido", Nombre: "uq_pedido_nombre", Columnas: []string{"nombre"}},
		{Tipo: emit.BorrarUnica, Esquema: esq, Tabla: "pedido", Nombre: "uq_pedido_nombre"},
		{Tipo: emit.BorrarIndice, Esquema: esq, Tabla: "pedido", Nombre: "ix_pedido_nombre"},
		{Tipo: emit.CambiarTipo, Esquema: esq, Tabla: "pedido", Columna: "nombre", TipoAntes: "varchar(50)", TipoDespues: "varchar(80)", Nula: true},
		{Tipo: emit.CambiarNulidad, Esquema: esq, Tabla: "pedido", Columna: "nombre", TipoAntes: "varchar(80)", TipoDespues: "varchar(80)", Nula: false},
		{Tipo: emit.RenombrarColumna, Esquema: esq, Tabla: "pedido", Columna: "nombre", Nuevo: "titulo"},
		{Tipo: emit.BorrarForanea, Esquema: esq, Tabla: "pedido", Nombre: "fk_pedido_cliente"},
		{Tipo: emit.BorrarColumna, Esquema: esq, Tabla: "pedido", Columna: "cliente_id"},
		{Tipo: emit.RenombrarTabla, Esquema: esq, Tabla: "pedido", Nuevo: "pedido2"},
		{Tipo: emit.BorrarTabla, Esquema: esq, Tabla: "pedido2"},
	}
}

// ejecutarSecuencia genera cada operación con el emisor y la ejecuta en la
// base desechable, que es lo único que valida la sintaxis real del motor.
func ejecutarSecuencia(t *testing.T, d isql.Dialecto, db *sql.DB, esq string) {
	t.Helper()
	for i, o := range secuencia(esq) {
		r, err := emit.Sentencias(d, o)
		if err != nil {
			t.Fatalf("%s paso %d (%s): emisión: %v", d, i, o.Tipo, err)
		}
		if r.Manual != "" {
			t.Logf("%s paso %d (%s): sin equivalente directo (%s)", d, i, o.Tipo, r.Manual)
			continue
		}
		for _, s := range r.Sentencias {
			if _, err = db.ExecContext(context.Background(), s); err != nil {
				t.Fatalf("%s paso %d (%s): el motor rechazó %q: %v", d, i, o.Tipo, s, err)
			}
		}
	}
}

func TestSintaxisMigracionSQLite(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ejecutarSecuencia(t, isql.SQLite, db, "")
}

func TestSintaxisMigracionPostgres(t *testing.T) {
	b := Postgres(t)
	b.Ejecutar(t, `DROP SCHEMA IF EXISTS mig CASCADE`, `CREATE SCHEMA mig`)
	ejecutarSecuencia(t, isql.PostgreSQL, b.Admin(), "mig")
}

func TestSintaxisMigracionMySQL(t *testing.T) {
	b := MySQL(t)
	b.Ejecutar(t, "DROP DATABASE IF EXISTS mig", "CREATE DATABASE mig")
	ejecutarSecuencia(t, isql.MySQL, b.Admin(), "mig")
}

func TestSintaxisMigracionMariaDB(t *testing.T) {
	b := MariaDB(t)
	b.Ejecutar(t, "DROP DATABASE IF EXISTS mig", "CREATE DATABASE mig")
	ejecutarSecuencia(t, isql.MariaDB, b.Admin(), "mig")
}

func TestSintaxisMigracionSQLServer(t *testing.T) {
	b := SQLServer(t)
	b.Ejecutar(t, `IF SCHEMA_ID('mig') IS NULL EXEC('CREATE SCHEMA mig')`)
	ejecutarSecuencia(t, isql.SQLServer, b.Admin(), "mig")
}
