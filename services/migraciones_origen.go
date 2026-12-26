package services

import (
	"context"
	"os"
	"path/filepath"
	"slices"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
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
				Etiqueta: "conexión", Instante: di.ahora().UTC(), Fuente: &f}, nil
		case "importacion":
			di, err := ingenieriaDe(d)
			if err != nil {
				return OrigenLeido{}, err
			}
			reg, ok := di.registroDe(ctx, o.DocumentoID)
			if !ok || reg.ProyectoID != proyectoID {
				return OrigenLeido{}, validation.Nuevo(CodigoCmpSinImportacion, nil)
			}
			imp := reg.Importacion
			m, _ := motorDe(imp.Motor)
			return OrigenLeido{Instantanea: reverse.Instantanea(imp.Objetos), Cobertura: diff.Cobertura{NoLeidas: imp.NoLeidas}, Motor: m,
				Etiqueta: "importación", Instante: imp.Instante.UTC(), ConexionID: reg.ConexionID, Importacion: &imp}, nil
		case "documento", "vista":
			inst, err := instantaneaDocumento(ctx, d, proyectoID, o)
			if err != nil {
				return OrigenLeido{}, err
			}
			var tablas []string
			if o.Tipo == "vista" {
				inst, tablas, err = filtrarVista(d, proyectoID, o, inst)
				if err != nil {
					return OrigenLeido{}, err
				}
			}
			return OrigenLeido{Instantanea: inst, Motor: motor, Etiqueta: o.DocumentoID, TablasVista: tablas, Modelo: true}, nil
		}
		return OrigenLeido{}, validation.Nuevo(CodigoCmpOrigenNoAdmitido, map[string]string{"tipo": o.Tipo})
	}
}

// instantaneaDocumento lee la revisión vigente de un documento abierto o, si
// está cerrado, su archivo del proyecto. Un modelo que no compila se rechaza:
// como esquema vacío propondría eliminar todas las tablas.
func instantaneaDocumento(ctx context.Context, d *Dependencias, proyectoID string, o OrigenDTO) (diff.Instantanea, error) {
	n := nucleo(d)
	if n == nil || d.ModeloDBML == nil {
		return diff.Instantanea{}, validation.Nuevo(CodigoCmpNoDisponible, nil)
	}
	texto, p, err := textoComparable(ctx, n, proyectoID, o)
	if err != nil {
		return diff.Instantanea{}, err
	}
	m, _, err := d.ModeloDBML.Analizar(ctx, texto)
	if err != nil {
		return diff.Instantanea{}, err
	}
	if m == nil {
		return diff.Instantanea{}, validation.Nuevo(CodigoCmpModeloConErrores, nil)
	}
	s := NuevoModelo(d)
	if err = s.cargarRelacionesDe(p, o.DocumentoID); err != nil {
		return diff.Instantanea{}, err
	}
	e := m.Esquema()
	e.Relaciones = append(e.Relaciones, s.logicas[o.DocumentoID]...)
	return InstantaneaDeEsquema(e), nil
}

func textoComparable(ctx context.Context, n *Nucleo, proyectoID string, o OrigenDTO) (string, *proyectoAbierto, error) {
	almacen := n.docs
	inst, err := almacen.Instantanea(o.DocumentoID)
	p := n.proyectoDe(o.DocumentoID)
	if validation.Es(err, documents.CodigoNoEncontrado) && o.Revision == nil {
		if p, err = n.proyecto(proyectoID); err != nil {
			return "", nil, err
		}
		doc, ruta, errRuta := n.rutaEnProyecto(ctx, p, o.DocumentoID)
		if errRuta != nil {
			return "", nil, errRuta
		}
		// Un almacén propio evita que el documento figure como abierto.
		almacen = documents.NuevoAlmacen(documents.Opciones{})
		inst, err = almacen.AbrirComo(doc.ID, ruta, doc.Tipo)
	}
	if err != nil {
		return "", nil, err
	}
	if inst.Tipo != string(diagrams.LenguajeDBML) {
		return "", nil, validation.Nuevo(CodigoCmpOrigenNoAdmitido, map[string]string{"tipo": inst.Tipo})
	}
	texto, vigente := almacen.Texto(o.DocumentoID)
	if o.Revision != nil && *o.Revision != vigente {
		return "", nil, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
	}
	return texto, p, nil
}

// filtrarVista deja solo las tablas de una vista guardada y lo que cuelga de
// ellas; las relaciones se conservan si ambos extremos están en la vista.
func filtrarVista(d *Dependencias, proyectoID string, o OrigenDTO, inst diff.Instantanea) (diff.Instantanea, []string, error) {
	p, err := nucleo(d).proyecto(proyectoID)
	if err != nil {
		return diff.Instantanea{}, nil, err
	}
	if !reIDArchivo.MatchString(o.VistaID) {
		return diff.Instantanea{}, nil, validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "vista"})
	}
	datos, err := os.ReadFile(filepath.Join(p.raiz, "vistas", o.VistaID+".json"))
	if err != nil {
		return diff.Instantanea{}, nil, validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "vista"})
	}
	v, err := models.LeerVista(datos)
	if err != nil {
		return diff.Instantanea{}, nil, err
	}
	if v.Documento != o.DocumentoID {
		return diff.Instantanea{}, nil, validation.Nuevo(CodigoCmpNoEncontrada, map[string]string{"campo": "vista"})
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
	return r, v.Tablas, nil
}
