//go:build production

package main

import (
	"fmt"
	"os"

	"diagramas/internal/claves"
)

// Un binario compilado con -tags production no arranca con claves de prueba
// (016 T001 y T027): ni por su identificador ni por ser las deterministas de
// internal/claves, ni con la misma clave para la política y el actualizador. La
// CLI solo lleva la clave de política.
func init() {
	if err := claves.ComprobarProduccion(clavesPolitica, ""); err != nil {
		fmt.Fprintln(os.Stderr, "diagramas-cli: claves de firma rechazadas para producción:", err)
		os.Exit(70)
	}
}
