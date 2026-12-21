package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	pathusuario "diagramas/internal/platform/entorno"
)

// argumentoInstaladorPath es la orden interna que invoca el instalador NSIS
// para añadir o quitar la carpeta de la CLI del PATH del usuario (016 RF-132).
// No figura en la ayuda: la lógica no vive en cadenas de NSIS, que truncan a
// 1024 caracteres. No pasa por la política mínima: es del instalador.
const argumentoInstaladorPath = "--instalador-path"

// instaladorPathSiSePide atiende `diagramas-cli --instalador-path anadir|quitar`
// antes del despachador normal. Devuelve false si no es esa orden.
func instaladorPathSiSePide(args []string, stdout, stderr io.Writer) (int, bool) {
	if len(args) == 0 || args[0] != argumentoInstaladorPath {
		return 0, false
	}
	return instaladorPath(args[1:], stdout, stderr), true
}

// Códigos: 0 hecho (también si no había nada que hacer), 1 no se pudo
// escribir, 2 uso o carpeta no válidos.
func instaladorPath(args []string, stdout, stderr io.Writer) int {
	orden, resto := "", []string(nil)
	if len(args) > 0 {
		orden, resto = args[0], args[1:]
	}
	if orden != "anadir" && orden != "quitar" {
		fmt.Fprintln(stderr, "uso: --instalador-path anadir --carpeta <ruta> | quitar")
		return 2
	}
	fs := flag.NewFlagSet("instalador-path", flag.ContinueOnError)
	fs.SetOutput(stderr)
	carpeta := fs.String("carpeta", "", "carpeta de la CLI")
	pruebas := fs.String("clave-pruebas", "", "subclave de pruebas bajo HKCU\\Software\\DiagramasPruebas")
	if err := fs.Parse(resto); err != nil || fs.NArg() != 0 {
		return 2
	}
	destino := pathusuario.Real()
	if *pruebas != "" {
		d, err := pathusuario.Pruebas(*pruebas)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		destino = d
	}
	var (
		r   pathusuario.Resultado
		err error
	)
	if orden == "anadir" {
		r, err = destino.Anadir(*carpeta)
	} else {
		r, err = destino.Quitar()
	}
	switch {
	case errors.Is(err, pathusuario.ErrCarpeta):
		fmt.Fprintln(stderr, err)
		return 2
	case err != nil:
		fmt.Fprintln(stderr, "no se pudo actualizar el PATH del usuario:", err)
		return 1
	}
	if r.Cambio {
		fmt.Fprintln(stdout, "PATH del usuario actualizado:", orden, r.Entrada)
	} else {
		fmt.Fprintln(stdout, "PATH del usuario sin cambios")
	}
	return 0
}
