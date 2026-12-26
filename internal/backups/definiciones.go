package backups

import (
	"context"

	"diagramas/internal/ids"
	"diagramas/internal/validation"
)

// claveDefiniciones es la elección de RF-082 en preferencia_proyecto. Sin
// fila, las copias no llevan las definiciones SQL completas. Es local: no
// viaja con el proyecto.
const claveDefiniciones = "copias.definiciones"

// IncluirDefiniciones dice si las copias del proyecto llevan las definiciones
// SQL completas que conserva.
func (c *Copias) IncluirDefiniciones(ctx context.Context, proyectoID string) (bool, error) {
	_, incluir, err := c.preferencia(ctx, proyectoID, claveDefiniciones)
	return incluir, err
}

// FijarDefiniciones guarda la elección para las copias manuales y automáticas.
func (c *Copias) FijarDefiniciones(ctx context.Context, proyectoID string, incluir bool) error {
	if !ids.Valido(proyectoID) {
		return validation.Nuevo(CodigoCopiaDesconocida, nil)
	}
	valor := ""
	if incluir {
		valor = "si"
	}
	return c.fijarPreferencia(ctx, proyectoID, claveDefiniciones, valor)
}
