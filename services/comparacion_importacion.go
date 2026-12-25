package services

import (
	"context"
	"maps"

	"diagramas/internal/reverse"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

// Comparación a tres bandas desde una importación de 014 (RF-060): la base es
// la importación original, lo local es el modelo y lo remoto el catálogo
// actual de la misma conexión.
//
// El modelo DBML no expresa todo lo que se importó (vistas, rutinas, índices,
// nulos o predeterminados), así que no se compara directamente con la
// importación: se compara con lo que esa importación decía ya leída como
// modelo, y solo esas diferencias se llevan sobre la base.

// comparable comprueba que la petición es la de RF-060.
func comparableConImportacion(x CompararDTO) error {
	if x.Origen.Tipo != "documento" || x.Destino.Tipo != "conexion" || x.Origen.DocumentoID != x.Base.DocumentoID {
		return validation.Nuevo(CodigoCmpOrigenNoAdmitido, map[string]string{"tipo": x.Base.Tipo})
	}
	return nil
}

// ladosDeImportacion devuelve el lado local y el remoto comparables con la
// base, y la cobertura de la lectura.
func (s *ComparacionService) ladosDeImportacion(ctx context.Context, base, local, remoto OrigenLeido) (l, r diff.Instantanea, cob diff.Cobertura, err error) {
	imp := *base.Importacion
	m, _, err := s.d.ModeloDBML.Analizar(ctx, reverse.EmitirDBML(imp, nil))
	if err != nil {
		return l, r, cob, err
	}
	if m == nil {
		return l, r, cob, validation.Nuevo(CodigoCmpModeloConErrores, nil)
	}
	l = sobreBase(base.Instantanea, InstantaneaDeEsquema(m.Esquema()), local.Instantanea)
	// El catálogo se mira con el perfil de la importación, como en 014: lo que
	// se excluyó al importar no es un alta.
	f := *remoto.Fuente
	f.Normalizar()
	sel, err := reverse.Proponer(f, imp.Perfil)
	if validation.Es(err, reverse.CodigoSeleccionVacia) {
		sel, err = reverse.Propuesta{Perfil: imp.Perfil}, nil
	}
	if err != nil {
		return l, r, cob, err
	}
	r = reverse.Instantanea(reverse.Importar(f, sel, reverse.OpcionesImportacion{}).Objetos)
	cob = diff.Cobertura{NoLeidas: reverse.Cobertura(imp, f)}
	return l, r, cob, nil
}

// sobreBase lleva a base lo que cambia entre antes y despues, que son el
// mismo modelo visto en dos momentos. Lo que ninguno de los dos expresa se
// conserva como en base.
func sobreBase(base, antes, despues diff.Instantanea) diff.Instantanea {
	// Las claves foráneas se reconocen por lo que unen: el modelo no conserva
	// el nombre del catálogo como identificador.
	clave := func(e diff.Elemento) string {
		if e.Tipo == "foranea" {
			return "foranea|" + e.Padre + "|" + e.Propiedades["columnas"] + "|" + e.Propiedades["referencia"]
		}
		return e.ID
	}
	indice := func(i diff.Instantanea) map[string]diff.Elemento {
		r := map[string]diff.Elemento{}
		for _, e := range i.Elementos {
			r[clave(e)] = e
		}
		return r
	}
	a, d := indice(antes), indice(despues)
	var r diff.Instantanea
	hechos := map[string]bool{}
	for _, e := range base.Elementos {
		k := clave(e)
		hechos[k] = true
		previo, estaba := a[k]
		nuevo, esta := d[k]
		if estaba && !esta {
			continue
		}
		if estaba && esta && !maps.Equal(previo.Propiedades, nuevo.Propiedades) {
			p := maps.Clone(e.Propiedades)
			// Dejar de escribir «not null» o un predeterminado es ambiguo en
			// DBML: se conserva lo de la base.
			for nombre, v := range nuevo.Propiedades {
				if antes, ok := previo.Propiedades[nombre]; !ok || antes != v {
					p[nombre] = v
				}
			}
			e.Propiedades = p
		}
		r.Elementos = append(r.Elementos, e)
	}
	for _, e := range despues.Elementos {
		k := clave(e)
		previo, estaba := a[k]
		if hechos[k] || (estaba && maps.Equal(previo.Propiedades, e.Propiedades)) {
			continue
		}
		if e.Tipo == "columna" {
			p := map[string]string{"nula": "true", "predeterminado": ""}
			maps.Copy(p, e.Propiedades)
			e.Propiedades = p
		}
		r.Elementos = append(r.Elementos, e)
	}
	return r
}
