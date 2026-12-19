// Package paquetes incrusta los paquetes JS de producción que ejecuta el
// anfitrión de 003 (internal/engines/js). Las fuentes viven en motores/js/ y
// `wails3 task motores:js` genera los IIFE en generados/, que no se versionan
// (decidido por delegación, specs/006-dbml/research.md R-006). El marcador
// generados/.gitkeep permite compilar sin haberlos generado; en ese caso Leer
// devuelve un error que indica la tarea que falta.
package paquetes

import (
	"embed"
	"errors"
	"io/fs"
	"regexp"
)

//go:embed all:generados
var generados embed.FS

// ErrNoGenerado indica que falta el paquete: hay que ejecutar
// `wails3 task motores:js` antes de compilar o probar.
var ErrNoGenerado = errors.New("paquete JS no generado: ejecute `wails3 task motores:js`")

var reNombre = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

// Leer devuelve el código del paquete con ese nombre (por ejemplo «dbml»).
func Leer(nombre string) (string, error) {
	if !reNombre.MatchString(nombre) {
		return "", ErrNoGenerado
	}
	datos, err := fs.ReadFile(generados, "generados/"+nombre+".js")
	if err != nil || len(datos) == 0 {
		return "", ErrNoGenerado
	}
	return string(datos), nil
}
