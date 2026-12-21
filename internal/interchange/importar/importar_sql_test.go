package importar_test

import (
	"os"
	"slices"
	"testing"

	"diagramas/internal/engines/js"
	"diagramas/internal/interchange/importar"
	"diagramas/internal/interchange/sql/dbmlcore"
	"diagramas/internal/languages/dbml"
)

func motores(t *testing.T) importar.Motores {
	t.Helper()
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Fatal(err)
	}
	anf := js.Nuevo(js.Opciones{Node: node})
	t.Cleanup(func() { _ = anf.Cerrar() })
	m, err := dbmlcore.Nuevo(anf)
	if err != nil {
		t.Fatal(err)
	}
	an, err := dbml.NuevoAnalizador(anf)
	if err != nil {
		t.Fatal(err)
	}
	return importar.Motores{SQL: m, DBML: an}
}

// T018 y T021: PostgreSQL, SQL Server y MySQL se analizan por sentencia; lo
// no interpretado y lo inválido se informa con su línea y nada se ejecuta.
func TestAnalizarSQLConDBMLCore(t *testing.T) {
	mo := motores(t)
	for _, archivo := range []string{"postgres.sql", "mssql.sql", "mysql.sql"} {
		t.Run(archivo, func(t *testing.T) {
			p, err := importar.AnalizarCon(t.Context(), archivo, corpus(t, "sql", archivo), "", mo)
			if err != nil {
				t.Fatal(err)
			}
			var tablas, relaciones int
			for _, o := range p.Objetos {
				switch o.Tipo {
				case importar.TipoTabla:
					tablas++
				case importar.TipoRelacion:
					relaciones++
				}
			}
			if tablas != 2 || relaciones != 1 {
				t.Fatalf("tablas %d, relaciones %d: %+v", tablas, relaciones, p.Objetos)
			}
			if archivo == "postgres.sql" {
				if len(p.NoInterpretadas) < 3 { // esquema y dos funciones
					t.Fatalf("no interpretadas: %+v", p.NoInterpretadas)
				}
				if !slices.ContainsFunc(p.Avisos, func(i importar.Incidencia) bool { return i.Codigo == "SQL-DATOS-DESCARTADOS" }) && len(p.Avisos) == 0 {
					t.Fatalf("faltan avisos de datos descartados: %+v", p.Avisos)
				}
			}
			if len(p.Errores) == 0 {
				t.Fatalf("la sentencia inválida debe aparecer como error: %+v", p)
			}
			texto, _, err := importar.Confirmar(p, nil)
			if err != nil || texto == "" {
				t.Fatalf("confirmar: %v", err)
			}
		})
	}
}

func TestMariaDBSeAnalizaComoMySQL(t *testing.T) {
	mo := motores(t)
	p, err := importar.AnalizarCon(t.Context(), "m.sql", corpus(t, "sql", "mariadb.sql"), "mariadb", mo)
	if err != nil {
		t.Fatal(err)
	}
	if p.Dialecto != "mariadb" {
		t.Fatalf("dialecto %q", p.Dialecto)
	}
}
