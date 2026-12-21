package services

import (
	"context"
	"os"
	"path/filepath"
	"slices"

	"diagramas/internal/models"
	"diagramas/internal/reverse"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

// OrigenesMigraciones lee los orígenes de una comparación con los servicios
// reales: el modelo de un documento (006), una vista guardada y el catálogo
// de una conexión (013, solo lectura). Una importación original se lee con
// tipo «importacion» desde el almacén de 014.
func OrigenesMigraciones(d *Dependencias) func(ctx context.Context, proyectoID string, o OrigenDTO) (OrigenLeido, error) {
	return func(ctx context.Context, proyectoID string, o OrigenDTO) (OrigenLeido, error) {
		motor, _ := motorDe(o.Motor)
		switch o.Tipo {
		case "conexion":
			di, err := ingenieriaDe(d)
			if err != nil {
				return OrigenLeido{}, err
			}
			f, err := di.Leer(ctx, proyectoID, o.ConexionID)
			if err != nil {
				return OrigenLeido{}, err
			}
			m, _ := motorDe(f.Motor)
			return OrigenLeido{Instantanea: reverse.Instantanea(f.Objetos), Cobertura: diff.Cobertura{NoLeidas: f.NoLeidas}, Motor: m,
				Etiqueta: "conexión", Instante: di.ahora().UTC()}, nil
		case "documento", "vista":
			inst, err := instantaneaDocumento(ctx, d, o)
			if err != nil {
				return OrigenLeido{}, err
			}
			if o.Tipo == "vista" {
				inst, err = filtrarVista(d, proyectoID, o, inst)
				if err != nil {
					return OrigenLeido{}, err
				}
			}
			return OrigenLeido{Instantanea: inst, Motor: motor, Etiqueta: o.DocumentoID}, nil
		}
		return OrigenLeido{}, validation.Nuevo(CodigoCmpOrigenNoAdmitido, map[string]string{"tipo": o.Tipo})
	}
}

func instantaneaDocumento(_ context.Context, d *Dependencias, o OrigenDTO) (diff.Instantanea, error) {
	n := nucleo(d)
	if n == nil {
		return diff.Instantanea{}, validation.Nuevo(CodigoCmpNoDisponible, nil)
	}
	_, vigente := n.docs.Texto(o.DocumentoID)
	rev := vigente
	if o.Revision != nil {
		rev = *o.Revision
	}
	e, err := NuevoModelo(d).esquema(o.DocumentoID, &rev) //nolint:contextcheck // el análisis del modelo usa su propio plazo
	if err != nil {
		return diff.Instantanea{}, err
	}
	return InstantaneaDeEsquema(e), nil
}

// filtrarVista deja solo las tablas de una vista guardada y lo que cuelga de
// ellas; las relaciones se conservan si ambos extremos están en la vista.
func filtrarVista(d *Dependencias, proyectoID string, o OrigenDTO, inst diff.Instantanea) (diff.Instantanea, error) {
	p, err := nucleo(d).proyecto(proyectoID)
	if err != nil {
		return diff.Instantanea{}, err
	}
	datos, err := os.ReadFile(filepath.Join(p.raiz, "vistas", o.VistaID+".json"))
	if err != nil {
		return diff.Instantanea{}, validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "vista"})
	}
	v, err := models.LeerVista(datos)
	if err != nil {
		return diff.Instantanea{}, err
	}
	var r diff.Instantanea
	for _, e := range inst.Elementos {
		t := e.ID
		if e.Padre != "" {
			t = e.Padre
		}
		if slices.Contains(v.Tablas, t) {
			r.Elementos = append(r.Elementos, e)
		}
	}
	return r, nil
}
