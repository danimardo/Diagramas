//go:build production && !server

package main

import (
	"fmt"
	"os"

	"diagramas/internal/claves"
)

// Un binario compilado con -tags production no arranca con claves de prueba
// (016 T001 y T027): ni por su identificador ni por ser las deterministas de
// internal/claves, ni con la misma clave para la política y el actualizador.
// Comprueba antes que nada, antes de crear ninguna ventana.
func init() {
	if err := claves.ComprobarProduccion(clavesPolitica, claveActualizador); err != nil {
		fmt.Fprintln(os.Stderr, "Diagramas: claves de firma rechazadas para producción:", err)
		os.Exit(70)
	}
}
