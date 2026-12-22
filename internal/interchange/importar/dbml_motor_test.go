package importar_test

import (
	"context"
	"os"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/interchange/importar"
	"diagramas/internal/languages/dbml"
)

const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

// El DBML generado lo acepta @dbml/core (motor de 006) y conserva tablas y
// relaciones.
func TestDBMLGeneradoLoAceptaElAnalizador(t *testing.T) {
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Fatal(err)
	}
	anf := js.Nuevo(js.Opciones{Node: node})
	t.Cleanup(func() { _ = anf.Cerrar() })
	an, err := dbml.NuevoAnalizador(anf)
	if err != nil {
		t.Fatal(err)
	}
	fuentes := map[string][]byte{
		"sqlite.sql":           corpus(t, "sql", "sqlite.sql"),
		"sin-comprimir.drawio": corpus(t, "drawio", "sin-comprimir.drawio"),
	}
	for nombre, datos := range fuentes {
		p, err := importar.Analizar(nombre, datos, "")
		if err != nil {
			t.Fatal(nombre, err)
		}
		texto, _, err := importar.Confirmar(p, nil)
		if err != nil {
			t.Fatal(nombre, err)
		}
		m, ds, err := an.Analizar(context.Background(), texto)
		if err != nil {
			t.Fatal(nombre, err)
		}
		for _, d := range ds {
			if d.Gravedad == diagrams.Error {
				t.Errorf("%s: %s %v\n%s", nombre, d.Codigo, d.Parametros, texto)
			}
		}
		if m == nil || len(m.Tablas) != len(p.Esquema.Tablas) || len(m.Relaciones) != len(p.Esquema.ClavesForaneas) {
			t.Errorf("%s: modelo %+v\n%s", nombre, m, texto)
		}
	}
	// El esquema de la prueba de escritura, con enumeración, índices y
	// predeterminados.
	texto, _ := importar.EscribirDBML(esquemaCompleto())
	if _, ds, err := an.Analizar(context.Background(), texto); err != nil || len(ds) > 0 {
		t.Errorf("esquema completo: %v %+v\n%s", err, ds, texto)
	}
}
