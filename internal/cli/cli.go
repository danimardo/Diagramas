// Package cli es el núcleo de diagramas-cli (012): despachador de órdenes,
// opciones, raíces de lectura, nombres, colisiones e incrementales. No importa
// Wails ni la capa de servicios del escritorio; lo prueba la prueba de
// dependencias de cmd/diagramas-cli (T001, T021).
package cli

import (
	"context"
	"fmt"
	"io"
	"time"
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
	// Politica de versión mínima de 016; nil permite el uso local.
	Politica Politica
	// AbrirPolitica abre la política solo cuando una orden la necesita, de
	// modo que ayuda y versión funcionan aunque la carpeta de datos falle.
	AbrirPolitica func() (Politica, error)
	// Exportador es el puerto hacia el motor de 011.
	Exportador Exportador
	// ProgramData es la carpeta ProgramData del sistema, de donde se lee
	// cli.json (RF-023); vacía no lee configuración administrada. Seguridad
	// comprueba su propietario y permisos (T018).
	ProgramData string
	Seguridad   Seguridad
	// AjustesDe aporta las fuentes de configuración distintas de la línea de
	// órdenes (perfil, complemento, proyecto y ajustes locales); nil usa solo
	// la línea de órdenes y los valores predeterminados.
	AjustesDe func(Documento) Fuentes
	// Motores compone los motores de lenguaje (DBML y escenas); nil impide
	// los formatos y conversiones que los necesitan.
	Motores Motores
	// Ahora es el reloj; nil usa time.Now.
	Ahora func() time.Time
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
	if inv.Orden == "policy" || inv.Orden == "diagnostico" || operacionDe(inv) != "" {
		if env.Politica == nil && env.AbrirPolitica != nil {
			p, err := env.AbrirPolitica()
			switch {
			case err == nil:
				env.Politica = p
			case inv.Orden != "diagnostico":
				fallo(env, fmt.Errorf("no se pudo abrir la política de versión mínima: %w", err))
				return CodigoFallo
			}
		}
	}
	// RF-120: con la versión inferior a la mínima solo se atienden ayuda,
	// versión y diagnóstico; el resto devuelve 4 antes de leer entradas.
	if err := comprobarPolitica(env, inv); err != nil {
		fallo(env, err)
		return CodigoPoliticaMin
	}
	switch inv.Orden {
	case "policy":
		return ejecutarPolitica(ctx, env, inv)
	case "diagnostico":
		return ejecutarDiagnostico(env, inv)
	case "export":
		return ejecutarExport(ctx, env, inv)
	case "convert":
		return ejecutarConvert(ctx, env, inv)
	}
	_, _ = fmt.Fprintf(env.Stderr, "diagramas-cli: %s aún no está disponible\n", inv.Orden)
	return CodigoFallo
}
