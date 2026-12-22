package bpmn

import (
	"fmt"
	"os"
	"sync"
	"testing"

	"diagramas/internal/engines/js"
)

// variableSinNode salta a propósito las pruebas que necesitan Node, como en
// internal/engines/js y en DBML. Sin ella, la ausencia de Node es un fallo.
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

// analizadorDePrueba comparte un anfitrión con el paquete BPMN cargado.
func analizadorDePrueba(tb testing.TB) *Analizador {
	tb.Helper()
	if os.Getenv(variableSinNode) == "1" {
		tb.Skip("saltada a propósito: " + variableSinNode + "=1")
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
		tb.Fatalf("analizador: %v (¿falta `wails3 task motores:js`?)", compartido.err)
	}
	return compartido.an
}
