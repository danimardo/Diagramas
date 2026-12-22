package editing

import (
	"context"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// Edición parcial y escena obsoleta (RF-052, RF-ACL-075, R-003). Con errores
// en la fuente, cada editor decide qué fragmentos son aislables y válidos
// (DBML aísla tablas; 007 y 008 no editan una fuente con errores). Con la
// escena de una revisión anterior, el servicio solo admite operaciones cuyo
// elemento existe una sola vez entre los fragmentos de la revisión vigente.

// vinculable aplica RF-ACL-075: con la escena de una revisión anterior solo
// se admite una operación cuyo elemento existe una sola vez entre los
// fragmentos válidos de la revisión vigente.
func (*Servicio) vinculable(ctx context.Context, e Editor, f languages.Fuente, id diagrams.ID) error {
	if id == "" {
		return validation.Nuevo(CodigoEscenaObsoleta, nil)
	}
	frags, err := e.Fragmentos(ctx, f)
	if err != nil {
		return err
	}
	n := 0
	for _, x := range frags {
		if x.ElementoID == id {
			n++
		}
	}
	if n != 1 {
		return validation.Nuevo(CodigoEscenaObsoleta, nil)
	}
	return nil
}

// solapaError indica si [desde, hasta) se solapa con el rango de algún
// diagnóstico de error. Un error sin rango afecta a toda la fuente.
func solapaError(ds []diagrams.Diagnostico, desde, hasta int) bool {
	for _, d := range ds {
		if d.Gravedad != diagrams.Error {
			continue
		}
		if d.Rango == nil {
			return true
		}
		if d.Rango.Desde < hasta && desde < d.Rango.Hasta || d.Rango.Desde == d.Rango.Hasta && desde <= d.Rango.Desde && d.Rango.Desde < hasta {
			return true
		}
	}
	return false
}
