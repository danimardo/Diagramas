// Package cli es el núcleo de diagramas-cli (012): despachador de órdenes,
// opciones, raíces de lectura, nombres, colisiones e incrementales. No importa
// Wails ni la capa de servicios del escritorio; lo prueba la prueba de
// dependencias de cmd/diagramas-cli (T001, T021).
package cli

import (
	"context"
	"fmt"
	"io"
)

// Códigos de salida públicos (RF-118, D-012-2).
const (
	CodigoCorrecto    = 0
	CodigoFallo       = 1
	CodigoParametros  = 2
	CodigoDecision    = 3
	CodigoPoliticaMin = 4
)

// Entorno reúne lo que el binario inyecta: salidas y versión.
type Entorno struct {
	Stdout  io.Writer
	Stderr  io.Writer
	Version string
}

// Ejecutar interpreta args (sin el nombre del programa) y devuelve el código
// de salida. La salida estándar queda reservada a los resultados; el
// diagnóstico va a la salida de errores (LOG-003).
func Ejecutar(ctx context.Context, args []string, env Entorno) int {
	inv, err := Analizar(args)
	if err != nil {
		_, _ = fmt.Fprintln(env.Stderr, "diagramas-cli:", err)
		return CodigoDeError(err)
	}
	switch inv.Orden {
	case "help":
		orden := ""
		if len(inv.Entradas) > 0 {
			orden = inv.Entradas[0]
		}
		texto := Ayuda(orden)
		if texto == "" {
			_, _ = fmt.Fprintf(env.Stderr, "diagramas-cli: no hay ayuda para %q\n", orden)
			return CodigoParametros
		}
		_, _ = io.WriteString(env.Stdout, texto)
		return CodigoCorrecto
	case "version":
		_, _ = fmt.Fprintln(env.Stdout, "diagramas-cli", env.Version)
		return CodigoCorrecto
	}
	_ = ctx
	_, _ = fmt.Fprintf(env.Stderr, "diagramas-cli: %s aún no está disponible\n", inv.Orden)
	return CodigoFallo
}
