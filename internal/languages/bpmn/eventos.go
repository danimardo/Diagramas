package bpmn

import (
	"log/slog"

	"diagramas/internal/logging"
)

// EventoNoDisponible se registra al arrancar si el paquete JS de BPMN no se
// generó (`wails3 task motores:js`): el lenguaje queda sin motor.
const EventoNoDisponible = "BPMN-MOTOR-NO-DISPONIBLE"

func init() {
	// Un código duplicado es un error de programación, como en DBML.
	if err := logging.Ampliar(map[string]logging.Entrada{
		EventoNoDisponible: {Nivel: slog.LevelError, Campos: []string{"motivo"}},
	}); err != nil {
		panic(err)
	}
}
