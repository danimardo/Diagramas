// Orden generar escribe un escenario de referencia en un archivo, para el
// arnés de medida (017 T011): go run ./tests/rendimiento/generador/generar <id> <archivo>.
package main

import (
	"fmt"
	"os"

	"diagramas/tests/rendimiento/generador"
)

func main() {
	if err := ejecutar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func ejecutar(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("uso: generar <escenario> <archivo>")
	}
	for _, e := range generador.Escenarios() {
		if e.ID == args[0] {
			texto, err := generador.Generar(e, e.Semilla)
			if err != nil {
				return err
			}
			return os.WriteFile(args[1], texto, 0o600)
		}
	}
	return fmt.Errorf("escenario desconocido: %s", args[0])
}
