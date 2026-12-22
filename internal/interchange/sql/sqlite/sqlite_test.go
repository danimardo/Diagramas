package sqlite_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/sql"
	"diagramas/internal/interchange/sql/sqlite"
	"diagramas/internal/validation"
)

func analizar(t *testing.T, src string) sqlite.Resultado {
	t.Helper()
	div, err := sql.Dividir(src, sql.Opciones{Dialecto: sql.SQLite})
	if err != nil {
		t.Fatal(err)
	}
	return sqlite.Analizar(div.Sentencias)
}

func TestAnalizarCorpus(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "tests", "corpus", "intercambio", "sql", "sqlite.sql"))
	if err != nil {
		t.Fatal(err)
	}
	res := analizar(t, string(b))
	var nombres []string
	for _, tb := range res.Esquema.Tablas {
		nombres = append(nombres, tb.Nombre)
	}
	if !slices.Equal(nombres, []string{"clientes", "lineas pedido", "pedidos"}) {
		t.Fatalf("tablas = %q", nombres)
	}
	cli, lin, ped := res.Esquema.Tablas[0], res.Esquema.Tablas[1], res.Esquema.Tablas[2]
	if !slices.Equal(cli.ClavePrimaria, []string{"id"}) || !cli.Columnas[0].Incremento || !cli.Columnas[1].Unica || !cli.Columnas[1].NoNula {
		t.Errorf("clientes = %+v", cli)
	}
	if d := cli.Columnas[2].Predeterminado; d == nil || d.Valor != "sin; nombre" || d.Tipo != "string" {
		t.Errorf("predeterminado = %+v", d)
	}
	if !slices.Equal(lin.ClavePrimaria, []string{"pedido_id", "producto_id"}) {
		t.Errorf("clave compuesta = %v", lin.ClavePrimaria)
	}
	if len(ped.Indices) != 1 || ped.Indices[0].Nombre != "pedidos_cliente_idx" || !ped.Indices[0].Unico {
		t.Errorf("índices de pedidos = %+v", ped.Indices)
	}
	quiere := []ddl.ClaveForanea{
		{Tabla: ddl.Ref{Nombre: "lineas pedido"}, Columnas: []string{"pedido_id"}, Referencia: ddl.Ref{Nombre: "pedidos"}, ColumnasRef: []string{"id"}},
		{Tabla: ddl.Ref{Nombre: "pedidos"}, Columnas: []string{"cliente_id"}, Referencia: ddl.Ref{Nombre: "clientes"}, ColumnasRef: []string{"id"}},
	}
	if len(res.Esquema.ClavesForaneas) != 2 {
		t.Fatalf("claves foráneas = %+v", res.Esquema.ClavesForaneas)
	}
	for i, q := range quiere {
		g := res.Esquema.ClavesForaneas[i]
		if g.Tabla != q.Tabla || g.Referencia != q.Referencia || !slices.Equal(g.Columnas, q.Columnas) || !slices.Equal(g.ColumnasRef, q.ColumnasRef) {
			t.Errorf("clave %d = %+v, quiere %+v", i, g, q)
		}
	}
	var lineas []int
	for _, n := range res.NoInterpretadas {
		lineas = append(lineas, n.Linea)
	}
	// ALTER TABLE y CREATE TRIGGER quedan fuera del alcance (D-011-3); el
	// INSERT ya lo descartó el divisor.
	if !slices.Equal(lineas, []int{23, 25}) {
		t.Errorf("no interpretadas en %v, quiere 23 y 25", lineas)
	}
	if len(res.Errores) != 1 || res.Errores[0].Linea != 31 || res.Errores[0].Codigo != sqlite.CodigoSintaxis {
		t.Errorf("errores = %+v, quiere SQLITE-SINTAXIS en la línea 31", res.Errores)
	}
}

func TestAnalizarErrorEnLineaInterna(t *testing.T) {
	res := analizar(t, "\n\nCREATE TABLE t (\n  a INTEGER,\n  b INTEGER DEFAULT,\n  c TEXT\n);\nCREATE TABLE u (id INTEGER);\n")
	if len(res.Errores) != 1 || res.Errores[0].Linea != 5 {
		t.Fatalf("errores = %+v, quiere la línea 5", res.Errores)
	}
	// Recuperación: la sentencia siguiente se analiza.
	if len(res.Esquema.Tablas) != 1 || res.Esquema.Tablas[0].Nombre != "u" {
		t.Errorf("tablas = %+v", res.Esquema.Tablas)
	}
}

func TestAnalizarFueraDeAlcance(t *testing.T) {
	for _, src := range []string{
		"CREATE TABLE t AS SELECT 1;",
		"CREATE VIEW v AS SELECT 1;",
		"CREATE INDEX i ON t (lower(a));",
		"PRAGMA foreign_keys = ON;",
		"CREATE VIRTUAL TABLE f USING fts5(a);",
	} {
		res := analizar(t, src)
		if len(res.NoInterpretadas) != 1 || len(res.Esquema.Tablas) != 0 || len(res.Errores) != 0 {
			t.Errorf("%q: %+v", src, res)
		}
	}
}

func TestAnalizarIndiceDeTablaDesconocida(t *testing.T) {
	res := analizar(t, "CREATE INDEX i ON nada (a);")
	if len(res.Errores) != 1 || res.Errores[0].Codigo != sqlite.CodigoReferenciaDesconocida {
		t.Errorf("errores = %+v", res.Errores)
	}
}

func esquemaBase() ddl.Esquema {
	return ddl.Esquema{Tablas: []ddl.Tabla{
		{Nombre: "a\"b", ClavePrimaria: []string{"id"}, Columnas: []ddl.Columna{
			{Nombre: "id", Tipo: "integer", NoNula: true, Incremento: true},
			{Nombre: "n", Tipo: "varchar(10)", Predeterminado: &ddl.Predeterminado{Valor: "x'y", Tipo: "string"}},
			{Nombre: "b", Tipo: "boolean", Predeterminado: &ddl.Predeterminado{Valor: "true", Tipo: "boolean"}},
			{Nombre: "e", Tipo: "estado", Enumeracion: []string{"nuevo", "pagado"}},
			{Nombre: "malo", Tipo: "int); DROP TABLE t; --"},
			{Nombre: "f", Tipo: "real", Predeterminado: &ddl.Predeterminado{Valor: "1e3", Tipo: "number"}},
			{Nombre: "x", Tipo: "text", Predeterminado: &ddl.Predeterminado{Valor: "CURRENT_TIMESTAMP", Tipo: "expression"}},
		}},
	}}
}

func TestEmitirSQLite(t *testing.T) {
	txt, avisos, err := sqlite.Emisor{}.Emitir(esquemaBase(), ddl.Cabecera{Documento: "d", Dialecto: sql.SQLite})
	if err != nil {
		t.Fatal(err)
	}
	for _, frag := range []string{
		`CREATE TABLE "a""b" (`,
		`"id" INTEGER PRIMARY KEY AUTOINCREMENT`,
		`"n" varchar(10) DEFAULT 'x''y'`,
		`"b" boolean DEFAULT TRUE`,
		`"e" TEXT CHECK ("e" IN ('nuevo', 'pagado'))`,
		`"f" real DEFAULT 1e3`,
		`"x" text DEFAULT (CURRENT_TIMESTAMP)`,
	} {
		if !strings.Contains(txt, frag) {
			t.Errorf("falta %q en:\n%s", frag, txt)
		}
	}
	if strings.Contains(txt, "DROP TABLE") {
		t.Fatalf("el tipo hostil llegó al DDL:\n%s", txt)
	}
	if !slices.ContainsFunc(avisos, func(a ddl.Aviso) bool {
		return a.Codigo == ddl.CodigoSinEquivalente && a.Parametros["construccion"] == "tipo"
	}) {
		t.Errorf("falta el aviso del tipo no válido: %+v", avisos)
	}
	// Recuperación: el DDL generado se vuelve a analizar sin errores.
	res := analizar(t, txt)
	if len(res.Errores) != 0 || len(res.Esquema.Tablas) != 1 || res.Esquema.Tablas[0].Nombre != "a\"b" {
		t.Errorf("reanálisis: %+v", res)
	}
}

func TestEmitirEsquemasYColisiones(t *testing.T) {
	e := ddl.Esquema{Tablas: []ddl.Tabla{
		{Esquema: "ventas", Nombre: "t", Columnas: []ddl.Columna{{Nombre: "id", Tipo: "int"}}},
	}}
	_, avisos, err := sqlite.Emisor{}.Emitir(e, ddl.Cabecera{})
	if err != nil || !slices.ContainsFunc(avisos, func(a ddl.Aviso) bool { return a.Parametros["construccion"] == "esquema" }) {
		t.Errorf("esquema: %v %+v", err, avisos)
	}
	e.Tablas = append(e.Tablas, ddl.Tabla{Esquema: "compras", Nombre: "t", Columnas: []ddl.Columna{{Nombre: "id", Tipo: "int"}}})
	if _, _, err := (sqlite.Emisor{}).Emitir(e, ddl.Cabecera{}); !validation.Es(err, ddl.CodigoColision) {
		t.Errorf("colisión: err = %v", err)
	}
}

func TestEmitirIdentificadorNoValido(t *testing.T) {
	e := ddl.Esquema{Tablas: []ddl.Tabla{{Nombre: "a\x00", Columnas: []ddl.Columna{{Nombre: "id", Tipo: "int"}}}}}
	if _, _, err := (sqlite.Emisor{}).Emitir(e, ddl.Cabecera{}); !validation.Es(err, ddl.CodigoIdentificadorNoValido) {
		t.Errorf("err = %v", err)
	}
}
