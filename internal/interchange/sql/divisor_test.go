package sql_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/validation"
)

func corpus(t *testing.T, nombre string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "corpus", "intercambio", "sql", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

type esperada struct {
	linea  int
	clase  sql.Clase
	objeto string
}

func comprobar(t *testing.T, res sql.Division, quiere []esperada) {
	t.Helper()
	if len(res.Sentencias) != len(quiere) {
		var b strings.Builder
		for _, s := range res.Sentencias {
			b.WriteString(strconv.Itoa(s.Linea) + " " + string(s.Clase) + " " + s.Verbo + " " + s.Objeto + "\n")
		}
		t.Fatalf("sentencias = %d, quiere %d:\n%s", len(res.Sentencias), len(quiere), b.String())
	}
	for i, q := range quiere {
		s := res.Sentencias[i]
		if s.Linea != q.linea || s.Clase != q.clase || (q.objeto != "" && s.Objeto != q.objeto) {
			t.Errorf("sentencia %d = línea %d %s %s %s, quiere línea %d %s %s", i, s.Linea, s.Clase, s.Verbo, s.Objeto, q.linea, q.clase, q.objeto)
		}
	}
}

func avisos(res sql.Division, codigo string) []int {
	var ls []int
	for _, a := range res.Avisos {
		if a.Codigo == codigo {
			ls = append(ls, a.Linea)
		}
	}
	return ls
}

func TestDividirPostgres(t *testing.T) {
	res, err := sql.Dividir(corpus(t, "postgres.sql"), sql.Opciones{Dialecto: sql.PostgreSQL})
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, res, []esperada{
		{2, sql.ClaseDDL, "SCHEMA"},
		{4, sql.ClaseDDL, "TABLE"},
		{12, sql.ClaseDDL, "TABLE"},
		{19, sql.ClaseDDL, "TABLE"},
		{22, sql.ClaseDDL, "INDEX"},
		{24, sql.ClaseDDL, "FUNCTION"},
		{31, sql.ClaseDDL, "FUNCTION"},
		{33, sql.ClaseDatos, ""},
		{34, sql.ClaseDatos, ""},
		{35, sql.ClaseDatos, ""},
		{37, sql.ClaseDDL, "TABLE"},
	})
	if got := avisos(res, sql.CodigoDescartada); len(got) != 3 || got[0] != 33 || got[2] != 35 {
		t.Errorf("avisos de descarte = %v, quiere 33, 34 y 35", got)
	}
	if f := res.Sentencias[5].Texto; !strings.Contains(f, "RETURN NEW;") || !strings.HasSuffix(f, "LANGUAGE plpgsql") {
		t.Errorf("el bloque $$ no queda entero: %q", f)
	}
	if s := res.Sentencias[1]; s.Desde < 0 || s.Hasta <= s.Desde || !strings.HasPrefix(s.Texto, "CREATE TABLE ventas.clientes") {
		t.Errorf("rango o texto de la sentencia 2: %+v", s)
	}
}

func TestDividirSQLServerConGO(t *testing.T) {
	res, err := sql.Dividir(corpus(t, "mssql.sql"), sql.Opciones{Dialecto: sql.SQLServer})
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, res, []esperada{
		{2, sql.ClaseDDL, "TABLE"},
		{10, sql.ClaseDDL, "TABLE"},
		{16, sql.ClaseDDL, "TABLE"},
		{20, sql.ClaseDatos, ""},
		{23, sql.ClaseDDL, "TABLE"},
	})
}

func TestDividirSQLServerProcedimientoHastaGO(t *testing.T) {
	src := "CREATE PROCEDURE p AS\nBEGIN\n  SELECT 1;\n  SELECT 2;\nEND\nGO\nCREATE TABLE t (id int);\n"
	res, err := sql.Dividir(src, sql.Opciones{Dialecto: sql.SQLServer})
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, res, []esperada{{1, sql.ClaseDDL, "PROCEDURE"}, {7, sql.ClaseDDL, "TABLE"}})
}

func TestDividirMySQL(t *testing.T) {
	res, err := sql.Dividir(corpus(t, "mysql.sql"), sql.Opciones{Dialecto: sql.MySQL})
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, res, []esperada{
		{2, sql.ClaseDDL, "TABLE"},
		{9, sql.ClaseDDL, "TABLE"},
		{15, sql.ClaseDDL, "TABLE"},
		{18, sql.ClaseDatos, ""},
		{20, sql.ClaseDDL, "TABLE"},
	})
}

func TestDividirMariaDBDelimitadorYAvisos(t *testing.T) {
	res, err := sql.Dividir(corpus(t, "mariadb.sql"), sql.Opciones{Dialecto: sql.MariaDB})
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, res, []esperada{
		{2, sql.ClaseDDL, "TABLE"},
		{8, sql.ClaseDDL, "SEQUENCE"},
		{11, sql.ClaseDDL, "PROCEDURE"},
		{17, sql.ClaseDatos, ""},
	})
	if got := avisos(res, sql.CodigoConstruccionPropia); len(got) != 2 || got[0] != 2 || got[1] != 8 {
		t.Errorf("avisos de construcción propia = %v, quiere OR REPLACE (2) y SEQUENCE (8)", got)
	}
	if got := avisos(res, sql.CodigoDirectivaCliente); len(got) != 2 || got[0] != 10 || got[1] != 15 {
		t.Errorf("avisos de DELIMITER = %v, quiere 10 y 15", got)
	}
}

func TestDividirSQLiteDisparador(t *testing.T) {
	res, err := sql.Dividir(corpus(t, "sqlite.sql"), sql.Opciones{Dialecto: sql.SQLite})
	if err != nil {
		t.Fatal(err)
	}
	comprobar(t, res, []esperada{
		{2, sql.ClaseDDL, "TABLE"},
		{8, sql.ClaseDDL, "TABLE"},
		{15, sql.ClaseDDL, "TABLE"},
		{21, sql.ClaseDDL, "INDEX"},
		{23, sql.ClaseDDL, "TABLE"},
		{25, sql.ClaseDDL, "TRIGGER"},
		{29, sql.ClaseDatos, ""},
		{31, sql.ClaseDDL, "TABLE"},
	})
}

func TestDividirErrorEnSuLineaConservaLoAnterior(t *testing.T) {
	casos := map[string]struct {
		src    string
		codigo string
		linea  int
	}{
		"cadena":     {"CREATE TABLE a (id int);\n\nCREATE TABLE b (n text DEFAULT 'sin cerrar);\n", sql.CodigoCadenaSinCerrar, 3},
		"comentario": {"CREATE TABLE a (id int);\n/* sin\ncerrar\n", sql.CodigoComentarioSinCerrar, 2},
		"dolar":      {"CREATE TABLE a (id int);\nCREATE FUNCTION f() AS $x$ SELECT 1;\n", sql.CodigoDolarSinCerrar, 2},
		"corchete":   {"CREATE TABLE [a (id int);\n", sql.CodigoCadenaSinCerrar, 1},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			d := sql.PostgreSQL
			if nombre == "corchete" {
				d = sql.SQLServer
			}
			res, err := sql.Dividir(c.src, sql.Opciones{Dialecto: d})
			if err != nil {
				t.Fatal(err)
			}
			if len(res.Errores) != 1 || res.Errores[0].Codigo != c.codigo || res.Errores[0].Linea != c.linea {
				t.Fatalf("errores = %+v, quiere %s en la línea %d", res.Errores, c.codigo, c.linea)
			}
			if nombre != "corchete" && (len(res.Sentencias) != 1 || res.Sentencias[0].Objeto != "TABLE") {
				t.Errorf("la sentencia previa no se conserva: %+v", res.Sentencias)
			}
		})
	}
}

func TestDividirTopes(t *testing.T) {
	_, err := sql.Dividir(strings.Repeat("x", 101), sql.Opciones{MaxBytes: 100})
	if !validation.Es(err, sql.CodigoTopeSuperado) {
		t.Fatalf("tope de bytes: err = %v", err)
	}
	_, err = sql.Dividir(strings.Repeat("SELECT 1;", 11), sql.Opciones{MaxSentencias: 10})
	if !validation.Es(err, sql.CodigoTopeSuperado) {
		t.Fatalf("tope de sentencias: err = %v", err)
	}
	res, err := sql.Dividir(strings.Repeat("SELECT 1;", 10), sql.Opciones{MaxSentencias: 10})
	if err != nil || len(res.Sentencias) != 10 {
		t.Fatalf("en el tope: %v %d", err, len(res.Sentencias))
	}
}

func TestDividirVacioYSoloComentarios(t *testing.T) {
	for _, src := range []string{"", "  \n", "-- solo\n/* comentarios */\n"} {
		res, err := sql.Dividir(src, sql.Opciones{})
		if err != nil || len(res.Sentencias) != 0 || len(res.Errores) != 0 {
			t.Errorf("%q: %+v %v", src, res, err)
		}
	}
}

func TestDetectarDialecto(t *testing.T) {
	for archivo, quiere := range map[string]sql.Dialecto{
		"postgres.sql": sql.PostgreSQL,
		"mssql.sql":    sql.SQLServer,
		"mysql.sql":    sql.MySQL,
		"mariadb.sql":  sql.MariaDB,
		"sqlite.sql":   sql.SQLite,
	} {
		d, cand := sql.Detectar(corpus(t, archivo))
		if d != quiere {
			t.Errorf("%s: detectado %q (candidatos %v), quiere %q", archivo, d, cand, quiere)
		}
	}
	d, cand := sql.Detectar("CREATE TABLE t (id int);")
	if d != "" || len(cand) != 5 {
		t.Errorf("sin marcas: %q %v, quiere ambiguo con los cinco candidatos", d, cand)
	}
	// Decidido por delegación: sin marcas propias de MariaDB, la familia
	// MySQL se detecta como MySQL (MariaDB se analiza igual, D-011-3).
	if fam, _ := sql.Detectar("CREATE TABLE `t` (id int AUTO_INCREMENT);"); fam != sql.MySQL {
		t.Errorf("familia MySQL: %q, quiere mysql", fam)
	}
	d, cand = sql.Detectar("CREATE TABLE [t] (id SERIAL);")
	if d != "" || len(cand) != 2 || cand[0] != sql.PostgreSQL || cand[1] != sql.SQLServer {
		t.Errorf("marcas empatadas: %q %v, quiere ambiguo entre postgres y mssql", d, cand)
	}
}

func TestDialectoDesconocido(t *testing.T) {
	_, err := sql.Dividir("SELECT 1;", sql.Opciones{Dialecto: "oracle"})
	if !validation.Es(err, sql.CodigoDialectoNoAdmitido) {
		t.Fatalf("err = %v", err)
	}
}

// El paquete solo trata texto: no importa ningún controlador ni database/sql
// (regla constitucional: nunca ejecutar SQL sobre conexiones externas).
func TestNoEjecutaNada(t *testing.T) {
	fs := token.NewFileSet()
	entradas, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		nombre := e.Name()
		if !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fs, nombre, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			ruta, _ := strconv.Unquote(imp.Path.Value)
			if ruta == "database/sql" || strings.Contains(ruta, "sqlite") || strings.Contains(ruta, "mysql") || strings.Contains(ruta, "pgx") || strings.Contains(ruta, "mssql") || ruta == "os/exec" || ruta == "net" {
				t.Errorf("%s importa %s", nombre, ruta)
			}
		}
	}
}

func FuzzDividir(f *testing.F) {
	for _, n := range []string{"postgres.sql", "mssql.sql", "mysql.sql", "mariadb.sql", "sqlite.sql"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "corpus", "intercambio", "sql", n))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(b), uint8(0))
	}
	f.Add("$a$ $b$ ;; '' \"\" [x]] `y` -- z\n/* /* */ */ # w", uint8(1))
	dialectos := []sql.Dialecto{"", sql.PostgreSQL, sql.SQLServer, sql.MySQL, sql.MariaDB, sql.SQLite}
	f.Fuzz(func(t *testing.T, src string, d uint8) {
		res, err := sql.Dividir(src, sql.Opciones{Dialecto: dialectos[int(d)%len(dialectos)]})
		if err != nil {
			if !validation.Es(err, sql.CodigoTopeSuperado) {
				t.Fatalf("error inesperado: %v", err)
			}
			return
		}
		fin := 0
		for _, s := range res.Sentencias {
			if s.Desde < fin || s.Hasta < s.Desde || s.Hasta > len(src) || s.Linea < 1 {
				t.Fatalf("rango no válido %+v (fin anterior %d, len %d)", s, fin, len(src))
			}
			if strings.TrimSpace(s.Texto) == "" {
				t.Fatalf("sentencia vacía %+v", s)
			}
			fin = s.Hasta
		}
	})
}
