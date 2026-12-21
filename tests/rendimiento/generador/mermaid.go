package generador

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// mermaid genera un diagrama de flujo con los nodos declarados primero y
// después las aristas dirigidas, sin repetir ni cerrarse sobre un nodo.
func mermaid(t Tamanos, rng *rand.Rand) ([]byte, error) {
	if t.Nodos < 2 || t.Aristas < 0 || t.Aristas > t.Nodos*(t.Nodos-1) {
		return nil, invalido("mermaid con %d nodos y %d aristas", t.Nodos, t.Aristas)
	}
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	for i := range t.Nodos {
		fmt.Fprintf(&b, "  n%04d[Nodo %d]\n", i, i)
	}
	for _, p := range paresDistintos(rng, t.Nodos, t.Aristas) {
		fmt.Fprintf(&b, "  n%04d --> n%04d\n", p[0], p[1])
	}
	return []byte(b.String()), nil
}
