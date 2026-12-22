package services

import (
	"log/slog"
	"strings"

	"diagramas/internal/logging"
)

// Eventos de registro de 016 (prefijos POL-, ACT- y DIA-). Solo campos sin
// contenido del usuario: origen, modo, motivo, estado y versiones.
const (
	EventoPolAceptada     = "POL-ACEPTADA"
	EventoPolRechazada    = "POL-RECHAZADA"
	EventoActEstado       = "ACT-ESTADO"
	EventoActRestauracion = "ACT-RESTAURACION"
	EventoDiaPaquete      = "DIA-PAQUETE-GENERADO"
	EventoArrProcesoEnUso = "ARR-PROCESO-EN-USO-NO-REGISTRADO"
)

func init() {
	// Un código duplicado es un error de programación, como en 003 y 008.
	if err := logging.Ampliar(map[string]logging.Entrada{
		EventoPolAceptada:     {Nivel: slog.LevelInfo, Campos: []string{"origen", "modo"}},
		EventoPolRechazada:    {Nivel: slog.LevelWarn, Campos: []string{"origen", "motivo"}},
		EventoActEstado:       {Nivel: slog.LevelInfo, Campos: []string{"estado", "version", "motivo"}},
		EventoActRestauracion: {Nivel: slog.LevelWarn, Campos: []string{"fallida", "restaurada"}},
		EventoDiaPaquete:      {Nivel: slog.LevelInfo, Campos: []string{"archivos"}},
		EventoArrProcesoEnUso: {Nivel: slog.LevelWarn, Campos: []string{"motivo"}},
	}); err != nil {
		panic(err)
	}
}

// codigoRegistro reduce un código de error a ASCII para el registro (POL-TAMAÑO
// lleva Ñ).
func codigoRegistro(c string) string {
	if c == "" {
		return "desconocido"
	}
	return strings.ReplaceAll(c, "Ñ", "N")
}
