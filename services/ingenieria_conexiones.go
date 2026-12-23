package services

import (
	"context"

	"diagramas/internal/reverse"
	"diagramas/internal/scheduling"
)

type claveOrigenLectura struct{}

// ConOrigenLectura marca el origen de una lectura: las programadas y las
// de reintento exigen autorización vigente en producción y credenciales ya
// disponibles, y nunca abren un diálogo (RF-CRED-06).
func ConOrigenLectura(ctx context.Context, o scheduling.Origen) context.Context {
	return context.WithValue(ctx, claveOrigenLectura{}, o)
}

func origenLectura(ctx context.Context) scheduling.Origen {
	if o, ok := ctx.Value(claveOrigenLectura{}).(scheduling.Origen); ok {
		return o
	}
	return scheduling.OrigenManual
}

// LeerFuenteConexiones lee el catálogo de una conexión de 013 y lo
// convierte en la fuente de 014. La lectura la hace el planificador de 013,
// con las consultas fijas de solo lectura del conector; nunca SQL de
// migración.
func LeerFuenteConexiones(d *Dependencias) func(ctx context.Context, proyectoID, conexionID string) (reverse.Fuente, error) {
	return func(ctx context.Context, proyectoID, conexionID string) (reverse.Fuente, error) {
		cat, err := leerCatalogo(ctx, d, proyectoID, conexionID, origenLectura(ctx))
		if err != nil {
			return reverse.Fuente{}, err
		}
		return reverse.DesdeCatalogo(cat, reverse.Ampliacion{}), nil
	}
}
