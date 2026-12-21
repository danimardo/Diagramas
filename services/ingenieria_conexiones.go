package services

import (
	"context"

	"diagramas/internal/connections"
	"diagramas/internal/connectors"
	"diagramas/internal/reverse"
	"diagramas/internal/scheduling"
	"diagramas/internal/validation"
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
// convierte en la fuente de 014. Solo ejecuta las consultas fijas de solo
// lectura del conector; nunca SQL de migración.
func LeerFuenteConexiones(d *Dependencias) func(ctx context.Context, proyectoID, conexionID string) (reverse.Fuente, error) {
	elegible := ElegibleConexiones(d)
	return func(ctx context.Context, proyectoID, conexionID string) (reverse.Fuente, error) {
		dc, err := conexionesDe(d)
		if err != nil {
			return reverse.Fuente{}, err
		}
		origen := origenLectura(ctx)
		if err = elegible(scheduling.Solicitud{ConexionID: conexionID, ProyectoID: proyectoID, Origen: origen}); err != nil {
			return reverse.Fuente{}, err
		}
		c, ok := dc.Biblioteca.Conexion(conexionID)
		if !ok {
			return reverse.Fuente{}, validation.Nuevo(connections.CodigoNoEncontrada, nil)
		}
		con, ok := dc.conector(c.Motor)
		if !ok {
			return reverse.Fuente{}, validation.Nuevo(connections.CodigoNoValida, map[string]string{"campo": "motor"})
		}
		po := connections.OrigenManual
		if origen != scheduling.OrigenManual {
			po = connections.OrigenAutomatico
		}
		secreto, err := dc.Credenciales.Obtener(c, po)
		if err != nil {
			return reverse.Fuente{}, frontera(err)
		}
		defer secreto.Borrar()
		t := c.Tiempos.Efectivos()
		ctx, cancelar := context.WithTimeout(ctx, t.Conectar+t.Catalogo)
		defer cancelar()
		cat, fallo := con.LeerCatalogo(ctx, conexionConector(c), secreto, connectors.Filtro{})
		if fallo != nil {
			return reverse.Fuente{}, falloFrontera(fallo)
		}
		return reverse.DesdeCatalogo(cat, reverse.Ampliacion{}), nil
	}
}
