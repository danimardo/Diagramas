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
	ctx, parar := signal.NotifyContext(context.Background(), os.Interrupt)
	codigo := cli.Ejecutar(ctx, os.Args[1:], cli.Entorno{Stdout: os.Stdout, Stderr: os.Stderr, Version: version})
	parar()
	os.Exit(codigo)
}
