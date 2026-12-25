package dbml

import (
	"slices"

	"diagramas/internal/schema/relations"
)

// Esquema traduce el modelo al esquema genérico de internal/schema/relations
// para las sugerencias y la exploración. Solo lleva las relaciones de la
// fuente (físicas); las lógicas las añade quien las guarda, el proyecto.
func (m *Modelo) Esquema() relations.Esquema {
	e := relations.Esquema{Tablas: make([]relations.Tabla, 0, len(m.Tablas)), Relaciones: make([]relations.Relacion, 0, len(m.Relaciones))}
	for _, t := range m.Tablas {
		x := relations.Tabla{ID: string(t.ID), Esquema: t.Esquema, Nombre: t.Nombre, Columnas: make([]relations.Columna, 0, len(t.Columnas))}
		for _, c := range t.Columnas {
			k := relations.Columna{Nombre: c.Nombre, Tipo: c.Tipo, PK: c.PK, Unica: c.Unica}
			if c.NuloEscrito {
				nulo := c.Nulable
				k.Nulo = &nulo
			}
			if p := c.Predeterminado; p != nil {
				k.Predeterminado = &relations.Predeterminado{Valor: p.Valor, Tipo: p.Tipo}
			}
			x.Columnas = append(x.Columnas, k)
		}
		for _, i := range t.Indices {
			x.Indices = append(x.Indices, relations.Indice{Nombre: i.Nombre, Columnas: slices.Clone(i.Columnas), Unico: i.Unico, PK: i.PK})
		}
		e.Tablas = append(e.Tablas, x)
	}
	for _, r := range m.Relaciones {
		e.Relaciones = append(e.Relaciones, relations.Relacion{
			ID: string(r.ID), Tipo: relations.TipoRelacion(r.Tipo),
			Origen:  relations.Extremo{Tabla: string(r.Origen.Tabla), Columnas: slices.Clone(r.Origen.Columnas)},
			Destino: relations.Extremo{Tabla: string(r.Destino.Tabla), Columnas: slices.Clone(r.Destino.Columnas)},
		})
	}
	return e
}
