package mermaid

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/text"
)

// variableSinNode salta a propósito las pruebas que necesitan Node, como en
// internal/engines/js. Sin ella, la ausencia de Node es un fallo.
const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

var compartido struct {
	once sync.Once
	anf  *js.Anfitrion
	an   *Analizador
	err  error
}

func TestMain(m *testing.M) {
	codigo := m.Run()
	if compartido.anf != nil {
		_ = compartido.anf.Cerrar()
	}
	os.Exit(codigo)
}

// analizadorDePrueba comparte un anfitrión con el paquete Mermaid cargado
// entre las pruebas del paquete.
func analizadorDePrueba(t *testing.T) *Analizador {
	t.Helper()
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	compartido.once.Do(func() {
		node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
		if err != nil {
			compartido.err = fmt.Errorf("node no disponible (%w): defina %s, añádalo al PATH o defina %s=1", err, js.VariableNode, variableSinNode)
			return
		}
		compartido.anf = js.Nuevo(js.Opciones{Node: node})
		compartido.an, compartido.err = NuevoAnalizador(compartido.anf)
	})
	if compartido.err != nil {
		t.Fatalf("analizador: %v (¿falta `wails3 task motores:js`?)", compartido.err)
	}
	return compartido.an
}

func corpus(t *testing.T, partes ...string) string {
	t.Helper()
	datos, err := os.ReadFile(filepath.Join(append([]string{"..", "..", "..", "tests", "corpus", "mermaid"}, partes...)...))
	if err != nil {
		t.Fatal(err)
	}
	return string(datos)
}

// linea devuelve la línea (base 1) en la que empieza un rango UTF-16.
func linea(t *testing.T, fuente string, r *diagrams.Rango) int {
	t.Helper()
	if r == nil {
		t.Fatal("diagnóstico sin rango")
	}
	b, err := text.BytesDesdeUTF16(fuente, r.Desde)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Count(fuente[:b], "\n") + 1
}

func buscarCodigo(ds []diagrams.Diagnostico, codigo string) *diagrams.Diagnostico {
	for i := range ds {
		if ds[i].Codigo == codigo {
			return &ds[i]
		}
	}
	return nil
}

func codigos(ds []diagrams.Diagnostico) []string {
	out := make([]string, len(ds))
	for i, d := range ds {
		out[i] = d.Codigo
	}
	return out
}
