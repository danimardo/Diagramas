// Binario de prueba sin Wails para la equivalencia de 003 (T016, RF-103).
//
// Este programa hace en la prueba el papel de la CLI de 012: solo usa
// internal/ (la composición de internal/composicion, que comparte con la CLI:
// planificador, anfitrión JS y los motores de DBML, secuencias, Mermaid y
// BPMN), sin services ni Wails, y produce la escena de cada archivo del corpus por el mismo camino
// que RenderizadoService (rendering.Planificador → diagrams.Motor). Escribe
// en stdout una lista JSON de forma.Resultado. No forma parte del producto.
//
// Uso: sinwails ARCHIVO...
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"diagramas/internal/composicion"
	"diagramas/internal/engines/js"
	"diagramas/tests/equivalencia/forma"
)

func main() {
	if err := ejecutar(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sinwails:", err)
		os.Exit(1)
	}
}

func ejecutar(archivos []string, salida io.Writer) error {
	if len(archivos) == 0 {
		return errors.New("uso: sinwails ARCHIVO [ARCHIVO]")
	}
	// Los mismos motores que registra main.go, compuestos sin Wails.
	motores, err := composicion.Abrir(composicion.Opciones{JS: js.Opciones{BuscarEnPATH: true}})
	if err != nil {
		return err
	}
	defer motores.Cerrar()

	resultados := make([]forma.Resultado, 0, len(archivos))
	for i, ruta := range archivos {
		l, ok := forma.Lenguaje(ruta)
		if !ok {
			return fmt.Errorf("%s: lenguaje sin motor", ruta)
		}
		fuente, err := os.ReadFile(ruta) //nolint:gosec // rutas del corpus que pasa la prueba
		if err != nil {
			return err
		}
		r, err := motores.EscenaDe(context.Background(), fmt.Sprintf("doc-%d", i), forma.Revision, l, forma.Sintaxis(ruta), forma.Texto(ruta, fuente))
		if err != nil {
			return fmt.Errorf("%s: %w", ruta, err)
		}
		f, err := forma.Formar(ruta, r)
		if err != nil {
			return fmt.Errorf("%s: %w", ruta, err)
		}
		resultados = append(resultados, f)
	}
	enc := json.NewEncoder(salida)
	enc.SetEscapeHTML(false)
	return enc.Encode(resultados)
}
