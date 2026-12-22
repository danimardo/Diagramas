// Comando diagramas-cli: conversión y exportación sin interfaz (012). No
// importa Wails: solo internal/cli y lo que esta compone.
package main

import (
	"context"
	"os"
	"os/signal"

	"diagramas/internal/cli"
)

// version del producto; la sustituye la construcción con -ldflags.
var version = "0.1.0"

func main() {
	if codigo, atendida := instaladorPathSiSePide(os.Args[1:], os.Stdout, os.Stderr); atendida {
		os.Exit(codigo)
	}
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt)
	env, cerrar := entorno()
	codigo := cli.Ejecutar(ctx, os.Args[1:], env)
	cerrar()
	parar()
	os.Exit(codigo)
}
