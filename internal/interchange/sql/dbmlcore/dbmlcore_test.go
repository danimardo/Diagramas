package dbmlcore_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"diagramas/internal/engines/js"
	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/sql"
	"diagramas/internal/interchange/sql/dbmlcore"
	"diagramas/internal/languages/dbml"
)

const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

type banco struct {
	m  *dbmlcore.Motor
	an *dbml.Analizador
}

var (
	unaVez  sync.Once
	global  banco
	globalE error
	globalA *js.Anfitrion
)

func TestMain(m *testing.M) {
	code := m.Run()
	if globalA != nil {
		_ = globalA.Cerrar()
	}
	os.Exit(code)
}

// nuevo comparte un único anfitrión Node entre las pruebas: cargar el
// paquete de @dbml/core cuesta más de un segundo.
func nuevo(t *testing.T) banco {
	t.Helper()
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	unaVez.Do(func() {
		node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
		if err != nil {
			globalE = err
			return
		}
		globalA = js.Nuevo(js.Opciones{Node: node})
		m, err := dbmlcore.Nuevo(globalA)
		if err != nil {
			globalE = err
			return
		}
		an, err := dbml.NuevoAnalizador(globalA)
		if err != nil {
			globalE = err
			return
		}
		global = banco{m, an}
	})
	if globalE != nil {
		t.Fatal(globalE)
	}
	return global
}

func corpus(t *testing.T, n string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "tests", "corpus", "intercambio", "sql", n))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func importar(t *testing.T, b banco, d sql.Dialecto, texto string) (dbmlcore.Resultado, *dbml.Modelo) {
	t.Helper()
	div, err := sql.Dividir(texto, sql.Opciones{Dialecto: d})
	if err != nil {
		t.Fatal(err)
	}
	r, err := b.m.Importar(t.Context(), d, div.Sentencias)
	if err != nil {
		t.Fatal(err)
	}
	m, ds, err := b.an.Analizar(t.Context(), r.DBML)
	if err != nil || m == nil {
		t.Fatalf("el DBML no compila: %v %+v\n%s", err, ds, r.DBML)
	}
	return r, m
}

// T018, T030: tablas de cada dialecto; el ALTER aislado aporta la clave
// foránea; los bloques $$ y las sentencias de datos no llegan a @dbml/core.
func TestImportarCorpusPorDialecto(t *testing.T) {
	b := nuevo(t)
	casos := []struct {
		archivo string
		d       sql.Dialecto
		tablas  []string
	}{
		{"postgres.sql", sql.PostgreSQL, []string{"clientes", "pedidos"}},
		{"mssql.sql", sql.SQLServer, []string{"clientes", "pedidos"}},
		{"mysql.sql", sql.MySQL, []string{"clientes", "pedidos"}},
		{"mariadb.sql", sql.MariaDB, nil},
	}
	for _, c := range casos {
		t.Run(c.archivo, func(t *testing.T) {
			r, m := importar(t, b, c.d, corpus(t, c.archivo))
			var got []string
			for _, tb := range m.Tablas {
				got = append(got, tb.Nombre)
			}
			slices.Sort(got)
			if c.tablas != nil && !slices.Equal(got, c.tablas) {
				t.Fatalf("tablas %v, quiere %v\n%s", got, c.tablas, r.DBML)
			}
			if c.tablas != nil {
				if len(m.Relaciones) != 1 {
					t.Fatalf("relaciones %d, quiere 1 (el ALTER)\n%s", len(m.Relaciones), r.DBML)
				}
				e, _ := ddl.DesdeModelo(m)
				if len(e.ClavesForaneas) != 1 {
					t.Fatalf("claves foráneas %d", len(e.ClavesForaneas))
				}
			}
			if strings.Contains(strings.ToUpper(r.DBML), "INSERT") {
				t.Fatal("los datos no deben pasar")
			}
		})
	}
}

func TestSentenciaInvalidaSeInformaConSuLinea(t *testing.T) {
	b := nuevo(t)
	texto := "CREATE TABLE a (id int PRIMARY KEY);\nCREATE TABLE b (id int,, x);\nCREATE TABLE c (id int PRIMARY KEY);\nALTER TABLE c ADD CONSTRAINT f FOREIGN KEY (id) REFERENCES a(id);\nALTER TABLE ??? ZZZ;\n"
	r, m := importar(t, b, sql.PostgreSQL, texto)
	if len(m.Tablas) != 2 || len(m.Relaciones) != 1 {
		t.Fatalf("tablas %d relaciones %d\n%s", len(m.Tablas), len(m.Relaciones), r.DBML)
	}
	var lineas []int
	for _, e := range r.Errores {
		lineas = append(lineas, e.Linea)
	}
	if !slices.Equal(lineas, []int{2, 5}) {
		t.Fatalf("líneas con error %v, quiere [2 5]", lineas)
	}
}

func esquema() ddl.Esquema {
	return ddl.Esquema{
		Tablas: []ddl.Tabla{
			{Nombre: "clientes", ClavePrimaria: []string{"id"}, Columnas: []ddl.Columna{
				{Nombre: "id", Tipo: "integer", NoNula: true, Incremento: true},
				{Nombre: "correo", Tipo: "varchar(255)", NoNula: true, Unica: true},
				{Nombre: "estado", Tipo: "text", Enumeracion: []string{"alta", "baja"}},
			}, Indices: []ddl.Indice{{Nombre: "ix_correo", Columnas: []string{"correo"}, Unico: true}}},
			{Nombre: "pedidos", ClavePrimaria: []string{"id"}, Columnas: []ddl.Columna{
				{Nombre: "id", Tipo: "integer", NoNula: true},
				{Nombre: "cliente_id", Tipo: "integer", NoNula: true},
				{Nombre: "total", Tipo: "numeric(10,2)", Predeterminado: &ddl.Predeterminado{Valor: "0", Tipo: "number"}},
			}},
		},
		ClavesForaneas: []ddl.ClaveForanea{{Nombre: "fk_pedidos_cliente", Tabla: ddl.Ref{Nombre: "pedidos"}, Columnas: []string{"cliente_id"},
			Referencia: ddl.Ref{Nombre: "clientes"}, ColumnasRef: []string{"id"}}},
	}
}

var dialectos = []sql.Dialecto{sql.PostgreSQL, sql.SQLServer, sql.MySQL, sql.MariaDB}

func emisores(m *dbmlcore.Motor) map[sql.Dialecto]ddl.Emisor {
	out := map[sql.Dialecto]ddl.Emisor{}
	for _, d := range dialectos {
		out[d] = m.Emisor(d)
	}
	return out
}

// CA-117: el DDL se reimporta con las mismas claves.
func TestExportarYReimportarConservaClaves(t *testing.T) {
	b := nuevo(t)
	for _, d := range dialectos {
		t.Run(string(d), func(t *testing.T) {
			texto, _, err := ddl.Exportar(esquema(), d, ddl.Cabecera{Documento: "tienda", Version: "0"}, emisores(b.m))
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(texto, "--") {
				t.Fatalf("falta la cabecera:\n%s", texto)
			}
			_, m := importar(t, b, d, texto)
			e, _ := ddl.DesdeModelo(m)
			if len(e.Tablas) != 2 || len(e.ClavesForaneas) != 1 {
				t.Fatalf("tablas %d, FK %d\n%s", len(e.Tablas), len(e.ClavesForaneas), texto)
			}
			for _, tb := range e.Tablas {
				if !slices.Equal(tb.ClavePrimaria, []string{"id"}) {
					t.Fatalf("%s: clave %v\n%s", tb.Nombre, tb.ClavePrimaria, texto)
				}
			}
			if f := e.ClavesForaneas[0]; f.Tabla.Nombre != "pedidos" || f.Referencia.Nombre != "clientes" || !slices.Equal(f.Columnas, []string{"cliente_id"}) {
				t.Fatalf("FK %+v", f)
			}
			// La relación lógica no aparece (se filtra en Go, T031).
			if strings.Contains(strings.ToLower(texto), "logica") {
				t.Fatal("relación lógica en el DDL")
			}
		})
	}
}

func cuenta(t *testing.T, d sql.Dialecto, texto string) (n int, verbos []string) {
	t.Helper()
	div, err := sql.Dividir(texto, sql.Opciones{Dialecto: d})
	if err != nil || len(div.Errores) > 0 {
		t.Fatalf("la salida no se divide: %v %+v\n%s", err, div.Errores, texto)
	}
	for _, s := range div.Sentencias {
		verbos = append(verbos, s.Verbo)
	}
	return len(div.Sentencias), verbos
}

// T028: identificadores hostiles. Los que pueden cerrar las comillas o
// partir la línea se rechazan; los demás se escriben como un único
// identificador y la salida solo contiene CREATE y ALTER.
func TestIdentificadoresHostilesPorDialecto(t *testing.T) {
	b := nuevo(t)
	rechazados := map[sql.Dialecto][]string{
		sql.PostgreSQL: {`a"b`, "a\nb", "a\x00b", `x"; DROP TABLE y; --`, strings.Repeat("n", 64)},
		sql.SQLServer:  {"a]b", "a]]b", "a\r\nb", "x]; DROP TABLE y; --", strings.Repeat("n", 129)},
		sql.MySQL:      {"a`b", "a\nb", "x`; DROP TABLE y; --", strings.Repeat("n", 65)},
	}
	rechazados[sql.MariaDB] = rechazados[sql.MySQL]
	aceptados := []string{"x; DROP TABLE y; --", "a--b", "a/*b*/", "con espacios", "ñandú", "a'b", "a$$b"}
	for _, d := range dialectos {
		for _, n := range rechazados[d] {
			e := esquema()
			e.Tablas[1].Nombre = n
			e.ClavesForaneas[0].Tabla.Nombre = n
			if _, _, err := ddl.Exportar(e, d, ddl.Cabecera{Documento: "x"}, emisores(b.m)); err == nil {
				t.Errorf("%s: %q debe rechazarse", d, n)
			}
		}
		for _, n := range aceptados {
			e := esquema()
			e.Tablas[1].Nombre = n
			e.ClavesForaneas[0].Tabla.Nombre = n
			texto, _, err := ddl.Exportar(e, d, ddl.Cabecera{Documento: n + "\nDROP TABLE z;"}, emisores(b.m))
			if err != nil {
				t.Errorf("%s: %q: %v", d, n, err)
				continue
			}
			_, verbos := cuenta(t, d, texto)
			for _, v := range verbos {
				if v != "CREATE" && v != "ALTER" {
					t.Errorf("%s: %q produjo la sentencia %s:\n%s", d, n, v, texto)
				}
			}
			for l := range strings.SplitSeq(strings.SplitN(texto, "\n\n", 2)[0], "\n") {
				if !strings.HasPrefix(l, "--") {
					t.Errorf("%s: la cabecera tiene una línea sin comentar: %q", d, l)
				}
			}
		}
	}
}

func TestTiposYValoresHostilesSeRechazan(t *testing.T) {
	b := nuevo(t)
	casos := map[string]func(*ddl.Esquema){
		"tipo":        func(e *ddl.Esquema) { e.Tablas[0].Columnas[1].Tipo = "int); DROP TABLE y; --" },
		"enumeracion": func(e *ddl.Esquema) { e.Tablas[0].Columnas[2].Enumeracion = []string{"a'); DROP TABLE y; --"} },
		"predet-cadena": func(e *ddl.Esquema) {
			e.Tablas[1].Columnas[2].Predeterminado = &ddl.Predeterminado{Valor: "x'); DROP TABLE y; --", Tipo: "string"}
		},
		"predet-expr": func(e *ddl.Esquema) {
			e.Tablas[1].Columnas[2].Predeterminado = &ddl.Predeterminado{Valor: "1); DROP TABLE y; --", Tipo: "expression"}
		},
	}
	cierre := map[sql.Dialecto]string{sql.PostgreSQL: `"`, sql.SQLServer: "]", sql.MySQL: "`", sql.MariaDB: "`"}
	for _, d := range dialectos {
		e := esquema()
		e.Tablas[0].Indices[0].Nombre = "i" + cierre[d] + "; DROP TABLE y; --"
		if _, _, err := ddl.Exportar(e, d, ddl.Cabecera{Documento: "x"}, emisores(b.m)); err == nil {
			t.Errorf("índice %s: debe rechazarse", d)
		}
	}
	for nombre, mut := range casos {
		for _, d := range dialectos {
			e := esquema()
			mut(&e)
			if _, _, err := ddl.Exportar(e, d, ddl.Cabecera{Documento: "x"}, emisores(b.m)); err == nil {
				t.Errorf("%s %s: debe rechazarse", nombre, d)
			}
		}
	}
}

func TestDialectoSinEmisorSigueNoAdmitido(t *testing.T) {
	b := nuevo(t)
	if _, _, err := ddl.Exportar(esquema(), sql.SQLite, ddl.Cabecera{}, emisores(b.m)); err == nil {
		t.Fatal("SQLite no lo emite @dbml/core")
	}
}

// @dbml/core escribe sin comillas el nombre del tipo enumerado
// («tabla_columna»): un nombre que no sea un identificador simple se
// rechaza antes de generarlo.
func TestEnumeracionExigeNombreSimple(t *testing.T) {
	b := nuevo(t)
	for _, d := range dialectos {
		e := esquema()
		e.Tablas[0].Nombre = "con espacios"
		e.ClavesForaneas[0].Referencia.Nombre = "con espacios"
		if _, _, err := ddl.Exportar(e, d, ddl.Cabecera{}, emisores(b.m)); err == nil {
			t.Errorf("%s: la enumeración de una tabla con espacios debe rechazarse", d)
		}
	}
}
