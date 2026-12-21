package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"diagramas/internal/platform/desinstalacion"
	"diagramas/internal/validation"
)

// argumentoDesinstalar lo pasa el desinstalador NSIS (016 T033, RF-079).
const argumentoDesinstalar = "--desinstalar"

// desinstalarSiSePide atiende `Diagramas.exe --desinstalar …` antes de crear
// la aplicación: no abre ventana ni servicios. Devuelve el código de salida
// y si la orden era esa.
func desinstalarSiSePide(args []string) (int, bool) {
	if len(args) == 0 || args[0] != argumentoDesinstalar {
		return 0, false
	}
	ent, err := nuevoEntorno()
	if err != nil {
		fmt.Fprintln(os.Stderr, "no se pudieron resolver las carpetas del usuario")
		return 1, true
	}
	return desinstalar(args[1:], ent, os.Stdout, os.Stderr), true
}

// desinstalar interpreta las opciones que elige el desinstalador:
//
//	--borrar=<categoria>[,…]        categorías de datos locales a borrar
//	--borrar-todo                   todas las categorías
//	--exportar-borradores=<carpeta> copia los borradores antes de borrarlos
//	--sin-exportar-borradores       borra los borradores sin exportarlos
//	--confirmar                     sin él no se borra nada (código 2)
//
// Las carpetas de datos salen de la plataforma, no de los argumentos. Nunca
// borra proyectos, originales, exportaciones ni la política.
func desinstalar(args []string, ent entorno, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("desinstalar", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	borrar := fs.String("borrar", "", "")
	todo := fs.Bool("borrar-todo", false, "")
	exportar := fs.String("exportar-borradores", "", "")
	sin := fs.Bool("sin-exportar-borradores", false, "")
	confirmar := fs.Bool("confirmar", false, "")
	if err := fs.Parse(args); err != nil || fs.NArg() > 0 {
		fmt.Fprintln(stderr, "uso: --desinstalar [--borrar=cat,…|--borrar-todo] [--exportar-borradores=carpeta|--sin-exportar-borradores] --confirmar")
		return 2
	}
	var cats []desinstalacion.Categoria
	if *todo {
		cats = desinstalacion.Todas
	}
	for c := range strings.SplitSeq(*borrar, ",") {
		if c = strings.TrimSpace(c); c != "" {
			cats = append(cats, desinstalacion.Categoria(c))
		}
	}
	if len(cats) == 0 {
		fmt.Fprintln(stderr, "no se pidió borrar nada")
		return 2
	}
	var olvidar func(string) error
	if ent.credenciales != nil {
		olvidar = ent.credenciales.Olvidar
	}
	inf, err := desinstalacion.Ejecutar(context.Background(),
		desinstalacion.Entorno{Datos: ent.rutas.Datos, Registros: ent.rutas.Registros, Olvidar: olvidar},
		desinstalacion.Peticion{Borrar: cats, ExportarBorradores: *exportar, SinExportar: *sin, Confirmado: *confirmar})
	if inf.Borrado == nil {
		inf.Borrado = []desinstalacion.Categoria{}
	}
	_ = json.NewEncoder(stdout).Encode(inf)
	switch {
	case err == nil:
		return 0
	case validation.Es(err, desinstalacion.CodigoNoConfirmado), validation.Es(err, desinstalacion.CodigoCategoria),
		validation.Es(err, desinstalacion.CodigoBorradoresSinExportar), validation.Es(err, desinstalacion.CodigoDestinoExportacion):
		if v, ok := validationCodigo(err); ok {
			fmt.Fprintln(stderr, v)
		}
		return 2
	}
	if v, ok := validationCodigo(err); ok {
		fmt.Fprintln(stderr, v)
	}
	return 1
}

func validationCodigo(err error) (string, bool) {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo, true
	}
	return "", false
}
