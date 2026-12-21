//go:build medida && !server

package main

import (
	"os"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// ajustarMedida abre el puerto de depuración de WebView2 en la compilación de
// medida (017 T011), para que el arnés de tests/rendimiento cronometre la
// interfaz real. El paquete normal no contiene este código: verify:paquete lo
// comprueba buscando el nombre de la variable.
func ajustarMedida(op *application.Options) {
	p, err := strconv.ParseUint(os.Getenv("DIAGRAMAS_MEDIDA_PUERTO"), 10, 16)
	if err != nil || p == 0 {
		return
	}
	op.Windows.AdditionalBrowserArgs = append(op.Windows.AdditionalBrowserArgs, "--remote-debugging-port="+strconv.FormatUint(p, 10))
}
