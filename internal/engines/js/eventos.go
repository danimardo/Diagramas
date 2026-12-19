package js

import (
	"log/slog"

	"diagramas/internal/logging"
)

// Eventos de registro del anfitrión, con el prefijo MJS (motor JS). El
// texto de stderr solo va al registro de diagnóstico, acotado.
const (
	eventoProcesoIniciado  = "MJS-PROCESO-INICIADO"
	eventoProcesoTerminado = "MJS-PROCESO-TERMINADO"
)

func init() {
	// Un código duplicado es un error de programación: se detecta al
	// arrancar y en cualquier prueba que importe el paquete.
	if err := logging.Ampliar(map[string]logging.Entrada{
		eventoProcesoIniciado:  {Nivel: slog.LevelInfo, Campos: []string{"version"}},
		eventoProcesoTerminado: {Nivel: slog.LevelWarn, Campos: []string{"motivo", "stderr"}},
	}); err != nil {
		panic(err)
	}
}
