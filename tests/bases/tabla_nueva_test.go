//go:build bases

package bases

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	isql "diagramas/internal/interchange/sql"
	"diagramas/internal/migrations"
	"diagramas/internal/schema/diff"
)

// 015: el SQL que la aplicación genera para una tabla nueva con índice, única,
// clave foránea simple y compuesta y autorreferencia se ejecuta en una base
// desechable del propio arnés de cada motor (nunca en una conexión externa).

func elemento(id, tipo, padre, esq, nombre string, prop ...string) diff.Elemento {
	p := map[string]string{}
	for i := 0; i+1 < len(prop); i += 2 {
		p[prop[i]] = prop[i+1]
	}
	return diff.Elemento{ID: id, Tipo: tipo, Padre: padre, Esquema: esq, Nombre: nombre, Propiedades: p}
}

func tablaNuevaInstantanea(esq string) diff.Instantanea {
	T := func(n string) string { return "tabla:" + esq + "." + n }
	col := func(t, n, tipo string, pos int, nula bool) diff.Elemento {
		nl := "false"
		if nula {
			nl = "true"
		}
		return elemento(t+"."+n, "columna", t, esq, n, "tipo", tipo, "nula", nl, "posicion", string(rune('0'+pos)))
	}
	return diff.Instantanea{Elementos: []diff.Elemento{
		elemento(T("cliente"), "tabla", "", esq, "cliente"),
		col(T("cliente"), "id", "integer", 1, false),
		elemento("pk_cli", "clave", T("cliente"), esq, "pk_cliente", "columnas", "id"),
		elemento(T("par"), "tabla", "", esq, "par"),
		col(T("par"), "a", "integer", 1, false), col(T("par"), "b", "integer", 2, false),
		elemento("pk_par", "clave", T("par"), esq, "pk_par", "columnas", "a,b"),
		elemento(T("pedido"), "tabla", "", esq, "pedido"),
		col(T("pedido"), "id", "integer", 1, false), col(T("pedido"), "cliente_id", "integer", 2, true),
		col(T("pedido"), "pa", "integer", 3, true), col(T("pedido"), "pb", "integer", 4, true),
		col(T("pedido"), "padre_id", "integer", 5, true), col(T("pedido"), "mail", "varchar(50)", 6, true),
		elemento("pk_ped", "clave", T("pedido"), esq, "pk_pedido", "columnas", "id"),
		elemento("ix", "indice", T("pedido"), esq, "ix_pedido_mail", "columnas", "mail"),
		elemento("uq", "unica", T("pedido"), esq, "uq_pedido_mail", "columnas", "mail"),
		elemento("fk1", "foranea", T("pedido"), esq, "fk_pedido_cliente", "columnas", "cliente_id", "referencia", T("cliente")+"(id)"),
		elemento("fk2", "foranea", T("pedido"), esq, "fk_pedido_par", "columnas", "pa,pb", "referencia", T("par")+"(a,b)"),
		elemento("fk3", "foranea", T("pedido"), esq, "fk_pedido_padre", "columnas", "padre_id", "referencia", T("pedido")+"(id)"),
	}}
}

// sentenciasDe separa el SQL del archivo principal en sentencias.
func sentenciasDe(contenido string) []string {
	var limpio []string
	for _, l := range strings.Split(contenido, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(l), "--") {
			limpio = append(limpio, l)
		}
	}
	var r []string
	for _, s := range strings.Split(strings.Join(limpio, "\n"), ";") {
		if s = strings.TrimSpace(s); s != "" {
			r = append(r, s)
		}
	}
	return r
}

func generarTablaNueva(t *testing.T, d isql.Dialecto, esq string) migrations.Conjunto {
	t.Helper()
	despues := tablaNuevaInstantanea(esq)
	c := migrations.Construir(diff.Comparar(diff.Instantanea{}, despues, diff.Cobertura{}), migrations.Contexto{Origen: d, Destino: d, Despues: despues})
	g, err := migrations.Generar(migrations.Solicitud{Documento: "tn", Motor: d, Version: "x", Estrategia: migrations.EstrategiaNinguna, Modalidad: migrations.ModalidadUnico,
		Operaciones: c.Operaciones, Instantanea: time.Now(), Ahora: time.Now(), ConjuntoID: "tn"})
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func ejecutarTablaNueva(t *testing.T, d isql.Dialecto, db *sql.DB, esq string, manualEsperado []string) {
	t.Helper()
	g := generarTablaNueva(t, d, esq)
	revision := ""
	for _, a := range g.Archivos {
		switch a.Tipo {
		case migrations.ArchivoRevisionManual:
			revision = a.Contenido
		case migrations.ArchivoPrincipal:
			for _, s := range sentenciasDe(a.Contenido) {
				if _, err := db.ExecContext(context.Background(), s); err != nil {
					t.Fatalf("%s: el motor rechazó %q: %v", d, s, err)
				}
			}
		}
	}
	for _, id := range manualEsperado {
		if !strings.Contains(revision, id) {
			t.Errorf("%s: %s debía ir a revisión manual:\n%s", d, id, revision)
		}
	}
	if len(manualEsperado) == 0 && revision != "" {
		t.Errorf("%s: nada debía ir a revisión manual:\n%s", d, revision)
	}
	// Comprobación funcional: las claves foráneas existen y se aplican.
	if len(manualEsperado) == 0 {
		q := func(s string) error { _, err := db.ExecContext(context.Background(), s); return err }
		tq := func(n string) string {
			if esq == "" {
				return n
			}
			return esq + "." + n
		}
		if err := q("INSERT INTO " + tq("pedido") + " (id, padre_id) VALUES (1, 99)"); err == nil {
			t.Errorf("%s: la autorreferencia debía rechazar un padre inexistente", d)
		}
		if err := q("INSERT INTO " + tq("pedido") + " (id, cliente_id) VALUES (2, 99)"); err == nil {
			t.Errorf("%s: la clave foránea simple debía rechazar un cliente inexistente", d)
		}
		if err := q("INSERT INTO " + tq("pedido") + " (id, pa, pb) VALUES (3, 1, 1)"); err == nil {
			t.Errorf("%s: la clave foránea compuesta debía rechazar un par inexistente", d)
		}
		if err := q("INSERT INTO " + tq("pedido") + " (id, mail) VALUES (4, 'a')"); err != nil {
			t.Errorf("%s: %v", d, err)
		}
		if err := q("INSERT INTO " + tq("pedido") + " (id, mail) VALUES (5, 'a')"); err == nil {
			t.Errorf("%s: la única debía rechazar un correo repetido", d)
		}
	}
}

func TestTablaNuevaConPartesSQLite(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	// SQLite no admite ADD CONSTRAINT: la única y las tres claves foráneas van a revisión manual con motivo.
	ejecutarTablaNueva(t, isql.SQLite, db, "", []string{"crear-unica:uq", "crear-clave-foranea:fk1", "crear-clave-foranea:fk2", "crear-clave-foranea:fk3"})
}

func TestTablaNuevaConPartesPostgres(t *testing.T) {
	b := Postgres(t)
	b.Ejecutar(t, `DROP SCHEMA IF EXISTS tn CASCADE`, `CREATE SCHEMA tn`)
	ejecutarTablaNueva(t, isql.PostgreSQL, b.Admin(), "tn", nil)
}

func TestTablaNuevaConPartesMySQL(t *testing.T) {
	b := MySQL(t)
	b.Ejecutar(t, "DROP DATABASE IF EXISTS tn", "CREATE DATABASE tn")
	ejecutarTablaNueva(t, isql.MySQL, b.Admin(), "tn", nil)
}

func TestTablaNuevaConPartesMariaDB(t *testing.T) {
	b := MariaDB(t)
	b.Ejecutar(t, "DROP DATABASE IF EXISTS tn", "CREATE DATABASE tn")
	ejecutarTablaNueva(t, isql.MariaDB, b.Admin(), "tn", nil)
}

func TestTablaNuevaConPartesSQLServer(t *testing.T) {
	b := SQLServer(t)
	b.Ejecutar(t, `IF SCHEMA_ID('tn') IS NULL EXEC('CREATE SCHEMA tn')`, `DROP TABLE IF EXISTS tn.pedido`, `DROP TABLE IF EXISTS tn.par`, `DROP TABLE IF EXISTS tn.cliente`)
	ejecutarTablaNueva(t, isql.SQLServer, b.Admin(), "tn", nil)
}
