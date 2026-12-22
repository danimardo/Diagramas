package dbml

import (
	"log/slog"

	"diagramas/internal/logging"
)

// EventoNoDisponible se registra al arrancar si el paquete JS de DBML no se
// generó (`wails3 task motores:js`): el lenguaje queda sin motor.
const EventoNoDisponible = "DBML-MOTOR-NO-DISPONIBLE"

func init() {
	// Un código duplicado es un error de programación, como en
	// internal/engines/js.
	if err := logging.Ampliar(map[string]logging.Entrada{
		EventoNoDisponible: {Nivel: slog.LevelError, Campos: []string{"motivo"}},
	}); err != nil {
		panic(err)
	}
}
