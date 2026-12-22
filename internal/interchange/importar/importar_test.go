package importar_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/importar"
	sqlpkg "diagramas/internal/interchange/sql"
	"diagramas/internal/validation"
)

func corpus(t *testing.T, partes ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "..", "tests", "corpus", "intercambio"}, partes...)...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func ids(p *importar.Propuesta, tipo string) []string {
	var r []string
	for _, o := range p.Objetos {
		if o.Tipo == tipo {
			r = append(r, o.ID)
		}
	}
	return r
}

func TestSQLiteSinEfectosHastaConfirmar(t *testing.T) {
	datos := corpus(t, "sql", "sqlite.sql")
	p, err := importar.Analizar("modelo.sql", datos, "")
	if err != nil {
		t.Fatal(err)
	}
	if p.Origen != importar.OrigenSQL || p.Dialecto != sqlpkg.SQLite {
		t.Fatalf("origen %q, dialecto %q", p.Origen, p.Dialecto)
	}
	tablas := ids(p, importar.TipoTabla)
	if len(tablas) < 2 {
		t.Fatalf("tablas %v", tablas)
	}
	// Confirmar con todo seleccionado produce DBML que vuelve a dar el
	// mismo esquema por el analizador de SQLite de ida y vuelta no aplica:
	// se comprueba el texto.
	texto, avisos, err := importar.Confirmar(p, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tb := range p.Esquema.Tablas {
		if !strings.Contains(texto, "Table "+importar.IdentificadorDBML(tb.Nombre)) {
			t.Errorf("falta la tabla %s en\n%s", tb.Nombre, texto)
		}
	}
	if len(p.Esquema.ClavesForaneas) > 0 && !strings.Contains(texto, "Ref") {
		t.Errorf("sin relaciones:\n%s", texto)
	}
	_ = avisos
	// Una sola tabla: las relaciones con tablas no elegidas se omiten.
	texto, _, err = importar.Confirmar(p, tablas[:1])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(texto, "Table ") != 1 || strings.Contains(texto, "Ref") {
		t.Errorf("selección de una tabla:\n%s", texto)
	}
	// Selección desconocida o vacía.
	if _, _, err := importar.Confirmar(p, []string{"tabla:no.existe"}); !validation.Es(err, importar.CodigoSeleccionNoValida) {
		t.Errorf("id desconocido: %v", err)
	}
	if _, _, err := importar.Confirmar(p, []string{}); !validation.Es(err, importar.CodigoSeleccionVacia) {
		t.Errorf("selección vacía: %v", err)
	}
}

func TestDialectoAmbiguoYNoAdmitido(t *testing.T) {
	_, err := importar.Analizar("a.sql", []byte("CREATE TABLE a (id int);"), "")
	if !validation.Es(err, importar.CodigoDialectoAmbiguo) {
		t.Fatalf("err = %v", err)
	}
	if e, _ := errors.AsType[*validation.Error](err); !strings.Contains(e.Parametros["candidatos"], "sqlite") {
		t.Errorf("candidatos = %q", e.Parametros["candidatos"])
	}
	// El análisis por sentencia de PostgreSQL llega con el motor JS (T018).
	if _, err := importar.Analizar("a.sql", corpus(t, "sql", "postgres.sql"), "postgres"); !validation.Es(err, importar.CodigoAnalizadorPendiente) {
		t.Errorf("postgres: %v", err)
	}
	if _, err := importar.Analizar("a.sql", []byte("x"), "oracle"); !validation.Es(err, sqlpkg.CodigoDialectoNoAdmitido) {
		t.Errorf("oracle: %v", err)
	}
	if _, err := importar.Analizar("a.sql", []byte("CREATE TABLE \xff"), "sqlite"); !validation.Es(err, importar.CodigoCodificacion) {
		t.Errorf("codificación: %v", err)
	}
	if _, err := importar.Analizar("a.txt", []byte("x"), ""); !validation.Es(err, importar.CodigoFormatoNoAdmitido) {
		t.Errorf("formato: %v", err)
	}
}

func TestDrawioTablasYGraficos(t *testing.T) {
	for _, n := range []string{"sin-comprimir.drawio", "comprimido.drawio"} {
		p, err := importar.Analizar(n, corpus(t, "drawio", n), "")
		if err != nil {
			t.Fatal(n, err)
		}
		if p.Origen != importar.OrigenDrawio || len(ids(p, importar.TipoTabla)) == 0 {
			t.Fatalf("%s: %+v", n, p.Objetos)
		}
		for _, o := range p.Objetos {
			if o.Tipo == importar.TipoGrafico && (o.Seleccionado || !slices.Contains(o.Perdidas, importar.PerdidaSinDocumento)) {
				t.Errorf("%s: gráfico %+v", n, o)
			}
		}
		texto, _, err := importar.Confirmar(p, nil)
		if err != nil || !strings.Contains(texto, "Ref") {
			t.Errorf("%s: %v\n%s", n, err, texto)
		}
	}
	// Hostil: el error de Draw.io llega tal cual.
	if _, err := importar.Analizar("b.drawio", corpus(t, "drawio", "hostil-entidades.drawio"), ""); !validation.Es(err, "IMP-XML-NO-VALIDO") {
		t.Errorf("hostil: %v", err)
	}
}

func esquemaCompleto() ddl.Esquema {
	return ddl.Esquema{
		Tablas: []ddl.Tabla{
			{Esquema: "ventas", Nombre: "pedido línea", ClavePrimaria: []string{"id"}, Columnas: []ddl.Columna{
				{Nombre: "id", Tipo: "integer", Incremento: true, NoNula: true},
				{Nombre: "estado", Tipo: "text", Enumeracion: []string{"abierto", "cerrado"}},
				{Nombre: "total", Tipo: "double precision", Predeterminado: &ddl.Predeterminado{Valor: "0", Tipo: "number"}},
				{Nombre: "nota", Tipo: "varchar(20)", Predeterminado: &ddl.Predeterminado{Valor: "it's", Tipo: "string"}, Unica: true},
				{Nombre: "alta", Tipo: "timestamp", Predeterminado: &ddl.Predeterminado{Valor: "CURRENT_TIMESTAMP", Tipo: "expression"}},
				{Nombre: "cliente_id", Tipo: "int"},
			}, Indices: []ddl.Indice{{Nombre: "ix_nota", Columnas: []string{"nota", "alta"}, Unico: true}}},
			{Nombre: "cliente", ClavePrimaria: []string{"id"}, Columnas: []ddl.Columna{{Nombre: "id", Tipo: "int"}}},
		},
		ClavesForaneas: []ddl.ClaveForanea{{Nombre: "fk_cliente", Tabla: ddl.Ref{Esquema: "ventas", Nombre: "pedido línea"}, Columnas: []string{"cliente_id"}, Referencia: ddl.Ref{Nombre: "cliente"}, ColumnasRef: []string{"id"}}},
	}
}

func TestEscribirDBML(t *testing.T) {
	e := esquemaCompleto()
	texto, avisos := importar.EscribirDBML(e)
	for _, quiere := range []string{
		`Table ventas."pedido línea" {`,
		`id integer [pk, increment, not null]`,
		`Enum ventas."pedido línea_estado" {`,
		`estado ventas."pedido línea_estado"`,
		`total "double precision" [default: 0]`,
		`nota "varchar(20)" [unique, default: 'it\'s']`,
		"alta timestamp [default: `CURRENT_TIMESTAMP`]",
		`(nota, alta) [unique, name: 'ix_nota']`,
		`Ref fk_cliente: ventas."pedido línea".cliente_id > cliente.id`,
	} {
		if !strings.Contains(texto, quiere) {
			t.Errorf("falta %q en\n%s", quiere, texto)
		}
	}
	if len(avisos) != 0 {
		t.Errorf("avisos %v", avisos)
	}
	// Determinista.
	if otro, _ := importar.EscribirDBML(e); otro != texto {
		t.Error("salida no determinista")
	}
	// Expresión con comilla invertida: no se puede escribir.
	e.Tablas[0].Columnas[4].Predeterminado.Valor = "a`b"
	if _, avisos := importar.EscribirDBML(e); len(avisos) != 1 || avisos[0].Codigo != ddl.CodigoSinEquivalente {
		t.Errorf("avisos %v", avisos)
	}
}
