// Package generador produce los modelos de referencia de rendimiento de 017
// (RNF-071, CA-072 y D-017-1). Es determinista: la misma semilla y los mismos
// tamaños dan siempre el mismo texto, byte a byte, sin reloj ni estado
// compartido. Solo lo usan las pruebas y el arnés de medida; no entra en el
// producto.
package generador

import (
	"errors"
	"fmt"
	"math/rand/v2"
)

// ErrEscenario indica un escenario con lenguaje desconocido o tamaños que no
// se pueden generar.
var ErrEscenario = errors.New("escenario no válido")

// Tamanos de un escenario (EscenarioReferencia.tamaños de data-model.md).
// Cada lenguaje usa solo sus campos.
type Tamanos struct {
	Tablas, Columnas, Relaciones        int // DBML
	Participantes, Mensajes, Fragmentos int // secuencias
	Carriles, Elementos, Flujos         int // BPMN
	Nodos, Aristas                      int // Mermaid
}

// Escenario es un modelo de referencia. Lenguaje es dbml, secuencias, bpmn o
// mermaid. Las secuencias se generan con la sintaxis de Mermaid.
type Escenario struct {
	ID       string
	Lenguaje string
	Semilla  uint64
	Tamanos
}

// Escenarios devuelve los escenarios de referencia: el de RNF-071, el de
// estrés de CA-072 (una columna por tabla: 25.000 elementos, el tope de 003, PLN-002) y los equivalentes de
// D-017-1 para secuencias, BPMN y Mermaid.
func Escenarios() []Escenario {
	return []Escenario{
		{ID: "dbml", Lenguaje: "dbml", Semilla: 1701, Tablas: 1000, Columnas: 10000, Relaciones: 3000},
		{ID: "dbml-estres", Lenguaje: "dbml", Semilla: 1702, Tablas: 5000, Columnas: 5000, Relaciones: 15000},
		{ID: "secuencias", Lenguaje: "secuencias", Semilla: 1703, Participantes: 100, Mensajes: 2000, Fragmentos: 200},
		{ID: "bpmn", Lenguaje: "bpmn", Semilla: 1704, Carriles: 20, Elementos: 1000, Flujos: 1500},
		{ID: "mermaid", Lenguaje: "mermaid", Semilla: 1705, Nodos: 1000, Aristas: 3000},
	}
}

// Generar produce el texto del escenario con la semilla dada.
func Generar(e Escenario, semilla uint64) ([]byte, error) {
	// Generador pseudoaleatorio determinista: no es un uso criptográfico.
	rng := rand.New(rand.NewPCG(semilla, semilla^0x9e3779b97f4a7c15)) //nolint:gosec // G404: la reproducibilidad es el objetivo
	switch e.Lenguaje {
	case "dbml":
		return dbml(e.Tamanos, rng)
	case "secuencias":
		return secuencias(e.Tamanos, rng)
	case "bpmn":
		return bpmn(e.Tamanos, rng)
	case "mermaid":
		return mermaid(e.Tamanos, rng)
	}
	return nil, fmt.Errorf("%w: lenguaje %q", ErrEscenario, e.Lenguaje)
}

func invalido(formato string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrEscenario, fmt.Sprintf(formato, args...))
}

// paresDistintos devuelve n pares ordenados (a, b) con a distinto de b,
// sin repetir, entre 0 y total-1, en el orden en que se eligen.
func paresDistintos(rng *rand.Rand, total, n int) [][2]int {
	vistos := make(map[[2]int]bool, n)
	r := make([][2]int, 0, n)
	maximo := total * (total - 1)
	if n*2 > maximo {
		// Casi completo: se enumera todo y se baraja para evitar un bucle largo.
		todos := make([][2]int, 0, maximo)
		for a := range total {
			for b := range total {
				if a != b {
					todos = append(todos, [2]int{a, b})
				}
			}
		}
		rng.Shuffle(len(todos), func(i, j int) { todos[i], todos[j] = todos[j], todos[i] })
		return todos[:n]
	}
	for len(r) < n {
		p := [2]int{rng.IntN(total), rng.IntN(total)}
		if p[0] == p[1] || vistos[p] {
			continue
		}
		vistos[p] = true
		r = append(r, p)
	}
	return r
}
