package editing

import (
	"context"

	"diagramas/internal/diagrams"
)

// ClaseOcurrencia clasifica una ocurrencia del renombrado (R-004).
type ClaseOcurrencia string

// Clases de ocurrencia.
const (
	Inequivoca ClaseOcurrencia = "inequivoca"
	Ambigua    ClaseOcurrencia = "ambigua"
	TextoLibre ClaseOcurrencia = "texto-libre"
)

// Ocurrencia del nombre en un documento (data-model.md). Las ambiguas no se
// pueden seleccionar; solo las inequívocas se seleccionan por defecto.
type Ocurrencia struct {
	DocumentoID  string
	Rango        diagrams.Rango
	Clase        ClaseOcurrencia
	Seleccionada bool
	Motivo       string
	Contexto     string
}

// Renombrar propone un renombrado con sus ocurrencias clasificadas.
func (s *Servicio) Renombrar(_ context.Context, _ string, _ diagrams.ID, _ string, _ bool) (Propuesta, error) {
	return Propuesta{}, noAdmitida("renombrado-no-disponible")
}
