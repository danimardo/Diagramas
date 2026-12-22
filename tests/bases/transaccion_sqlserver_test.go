//go:build bases

package bases

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	isql "diagramas/internal/interchange/sql"
	"diagramas/internal/migrations/emit"
)

// 015 T020 (evidencia propia): qué DDL de los que genera la aplicación admite
// transacción en SQL Server. Cada operación se ejecuta dentro de
// BEGIN TRANSACTION … ROLLBACK en la base desechable del arnés y se comprueba
// que el cambio fue visible dentro de la transacción y que el catálogo queda
// intacto después. Es una comprobación del motor real y de su versión; no
// sustituye a la documentación.

const catalogoSQLServer = `
SELECT s.name + '.' + t.name + '|' + c.name + '|' + ty.name + '|' + CAST(c.max_length AS varchar(10)) + '|' + CAST(c.is_nullable AS varchar(1)) + '|' + CAST(ISNULL(c.default_object_id, 0) AS varchar(20)) AS fila
FROM sys.tables t JOIN sys.schemas s ON s.schema_id = t.schema_id
LEFT JOIN sys.columns c ON c.object_id = t.object_id LEFT JOIN sys.types ty ON ty.user_type_id = c.user_type_id
WHERE s.name = 'tx'
UNION ALL SELECT 'IX|' + o.name + '|' + i.name + '|' + CAST(i.is_unique AS varchar(1)) + '|' + CAST(i.is_primary_key AS varchar(1)) + '|' + CAST(i.is_unique_constraint AS varchar(1))
FROM sys.indexes i JOIN sys.objects o ON o.object_id = i.object_id JOIN sys.schemas s ON s.schema_id = o.schema_id WHERE s.name = 'tx' AND i.name IS NOT NULL AND o.type = 'U'
UNION ALL SELECT 'FK|' + fk.name + '|' + OBJECT_NAME(fk.parent_object_id) + '|' + OBJECT_NAME(fk.referenced_object_id)
FROM sys.foreign_keys fk JOIN sys.schemas s ON s.schema_id = fk.schema_id WHERE s.name = 'tx'
ORDER BY fila`

func catalogoTx(ctx context.Context, t *testing.T, c *sql.Conn) string {
	t.Helper()
	filas, err := c.QueryContext(ctx, catalogoSQLServer)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var r []string
	for filas.Next() {
		var s sql.NullString
		if err := filas.Scan(&s); err != nil {
			t.Fatal(err)
		}
		r = append(r, s.String)
	}
	if err := filas.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(r, "\n")
}

func TestDDLTransaccionalEnSQLServer(t *testing.T) {
	b := SQLServer(t)
	ctx := context.Background()
	var version, nivel, edicion string
	if err := b.Admin().QueryRowContext(ctx, `SELECT CAST(SERVERPROPERTY('ProductVersion') AS varchar(40)), CAST(SERVERPROPERTY('ProductLevel') AS varchar(40)), CAST(SERVERPROPERTY('Edition') AS varchar(80))`).Scan(&version, &nivel, &edicion); err != nil {
		t.Fatal(err)
	}
	t.Logf("SQL Server probado: versión %s, nivel %s, edición %s (imagen %s)", version, nivel, edicion, ImagenSQLServer)

	b.Ejecutar(t,
		`IF SCHEMA_ID('tx') IS NULL EXEC('CREATE SCHEMA tx')`,
		`DROP TABLE IF EXISTS tx.base`, `DROP TABLE IF EXISTS tx.sinpk`, `DROP TABLE IF EXISTS tx.ref`, `DROP TABLE IF EXISTS tx.nueva`, `DROP TABLE IF EXISTS tx.renombrada`,
		`CREATE TABLE tx.ref (id integer NOT NULL PRIMARY KEY)`,
		`CREATE TABLE tx.base (id integer NOT NULL CONSTRAINT pk_base PRIMARY KEY, nombre varchar(50) NULL, extra integer NULL, ref_id integer NULL, sobra integer NULL)`,
		`CREATE UNIQUE INDEX ix_base_extra ON tx.base (extra)`,
		`ALTER TABLE tx.base ADD CONSTRAINT uq_base_nombre UNIQUE (nombre)`,
		`ALTER TABLE tx.base ADD CONSTRAINT fk_base_ref FOREIGN KEY (ref_id) REFERENCES tx.ref (id)`,
		`CREATE TABLE tx.sinpk (id integer NOT NULL, otro integer NULL)`,
	)
	defer b.Ejecutar(t, `DROP TABLE IF EXISTS tx.base`, `DROP TABLE IF EXISTS tx.sinpk`, `DROP TABLE IF EXISTS tx.ref`, `DROP TABLE IF EXISTS tx.nueva`, `DROP TABLE IF EXISTS tx.renombrada`)

	const e = "tx"
	casos := []emit.Op{
		{Tipo: emit.CrearTabla, Esquema: e, Tabla: "nueva", Definiciones: []emit.Columna{{Nombre: "id", Tipo: "integer"}}, Clave: []string{"id"}},
		{Tipo: emit.BorrarTabla, Esquema: e, Tabla: "sinpk"},
		{Tipo: emit.RenombrarTabla, Esquema: e, Tabla: "sinpk", Nuevo: "renombrada"},
		{Tipo: emit.AnadirColumna, Esquema: e, Tabla: "base", Columna: "c1", TipoDespues: "integer", Nula: true},
		{Tipo: emit.BorrarColumna, Esquema: e, Tabla: "base", Columna: "sobra"},
		{Tipo: emit.RenombrarColumna, Esquema: e, Tabla: "sinpk", Columna: "otro", Nuevo: "otro2"},
		{Tipo: emit.CambiarTipo, Esquema: e, Tabla: "base", Columna: "nombre", TipoAntes: "varchar(50)", TipoDespues: "varchar(80)", Nula: true},
		{Tipo: emit.CambiarNulidad, Esquema: e, Tabla: "sinpk", Columna: "otro", TipoDespues: "integer", Nula: false},
		{Tipo: emit.CrearIndice, Esquema: e, Tabla: "base", Nombre: "ix_base_nombre", Columnas: []string{"nombre"}},
		{Tipo: emit.BorrarIndice, Esquema: e, Tabla: "base", Nombre: "ix_base_extra"},
		{Tipo: emit.CrearUnica, Esquema: e, Tabla: "sinpk", Nombre: "uq_sinpk_otro", Columnas: []string{"otro"}},
		{Tipo: emit.BorrarUnica, Esquema: e, Tabla: "base", Nombre: "uq_base_nombre"},
		{Tipo: emit.CrearForanea, Esquema: e, Tabla: "sinpk", Nombre: "fk_sinpk_ref", Columnas: []string{"id"}, RefEsquema: e, RefTabla: "ref", RefColumnas: []string{"id"}},
		{Tipo: emit.BorrarForanea, Esquema: e, Tabla: "base", Nombre: "fk_base_ref"},
		{Tipo: emit.CrearClavePrim, Esquema: e, Tabla: "sinpk", Columnas: []string{"id"}},
		{Tipo: emit.BorrarClavePrim, Esquema: e, Tabla: "base", Nombre: "pk_base"},
	}
	for _, o := range casos {
		t.Run(o.Tipo, func(t *testing.T) {
			r, err := emit.Sentencias(isql.SQLServer, o)
			if err != nil || r.Manual != "" {
				t.Skipf("sin SQL directo: %v %s", err, r.Manual)
			}
			c, err := b.Admin().Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			antes := catalogoTx(ctx, t, c)
			if _, err := c.ExecContext(ctx, "BEGIN TRANSACTION"); err != nil {
				t.Fatal(err)
			}
			fallo := false
			for _, s := range r.Sentencias {
				if _, err := c.ExecContext(ctx, s); err != nil {
					t.Errorf("%s: dentro de la transacción el motor rechazó %q: %v", o.Tipo, s, err)
					fallo = true
				}
			}
			dentro := catalogoTx(ctx, t, c)
			if _, err := c.ExecContext(ctx, "IF @@TRANCOUNT > 0 ROLLBACK TRANSACTION"); err != nil {
				t.Fatal(err)
			}
			despues := catalogoTx(ctx, t, c)
			if fallo {
				return
			}
			if dentro == antes {
				t.Errorf("%s: el cambio no fue visible dentro de la transacción (la prueba no demuestra nada)", o.Tipo)
			}
			if despues != antes {
				t.Errorf("%s: el catálogo cambió tras ROLLBACK\nantes:\n%s\ndespués:\n%s", o.Tipo, antes, despues)
			}
		})
	}
}
