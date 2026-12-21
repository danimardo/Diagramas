// Comando diagramas-claves: genera las claves de firma del producto y firma la
// política (016 T001 y T027). Lo ejecuta el promotor en su equipo, nunca un
// agente ni la integración continua. Imprime solo claves públicas.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"diagramas/internal/claves"
)

func main() { os.Exit(ejecutar(os.Args[1:], os.Stdout, os.Stderr)) }

const uso = `uso:
  diagramas-claves generar --carpeta <carpeta fuera de Git> [--id-politica <id>]
      Crea dos pares Ed25519 separados (política y actualizador). Muestra solo las
      claves públicas y dónde ponerlas. Se niega a escribir dentro de un
      repositorio Git o sobre claves existentes.
  diagramas-claves firmar-politica --clave <politica.key> --politica <diagramas-policy.json>
      Escribe diagramas-policy.json.sig con la clave privada de la política.
  diagramas-claves comprobar-produccion [--politica <id:base64[,id:base64]>] [--actualizador <base64>]
      Falla si alguna clave es de prueba, está mal formada o se repite entre roles.`

func ejecutar(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, uso)
		return 2
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	switch args[0] {
	case "generar":
		carpeta := fs.String("carpeta", "", "")
		id := fs.String("id-politica", "", "")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *carpeta == "" {
			fmt.Fprintln(stderr, uso)
			return 2
		}
		r, err := claves.Generar(claves.Opciones{Carpeta: *carpeta, IDPolitica: *id})
		if err != nil {
			fmt.Fprintln(stderr, "No se generó ninguna clave:", err)
			return 1
		}
		claves.Informar(stdout, r)
		return 0
	case "firmar-politica":
		clave := fs.String("clave", "", "")
		politica := fs.String("politica", "", "")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 || *clave == "" || *politica == "" {
			fmt.Fprintln(stderr, uso)
			return 2
		}
		sig, err := claves.FirmarPolitica(*clave, *politica)
		if err != nil {
			fmt.Fprintln(stderr, "No se firmó la política:", err)
			return 1
		}
		fmt.Fprintln(stdout, "Firma escrita en", sig)
		return 0
	case "comprobar-produccion":
		pol := fs.String("politica", "", "")
		act := fs.String("actualizador", "", "")
		if fs.Parse(args[1:]) != nil || fs.NArg() != 0 {
			fmt.Fprintln(stderr, uso)
			return 2
		}
		if err := claves.ComprobarProduccion(*pol, *act); err != nil {
			fmt.Fprintln(stderr, "Claves rechazadas para producción:", err)
			return 1
		}
		fmt.Fprintln(stdout, "Claves aceptables para producción.")
		return 0
	}
	fmt.Fprintln(stderr, uso)
	return 2
}
