package reverse

import "slices"

// ColumnaBase es una columna de una vista de la base de datos.
type ColumnaBase struct {
	ID     string
	Nombre string
	Tipo   string
}

// VistaDeBase es una vista o vista materializada importada, para dibujarla en
// el diagrama (RF-057a). Nunca lleva su definición.
type VistaDeBase struct {
	ID            string
	Esquema       string
	Nombre        string
	Materializada bool
	Columnas      []ColumnaBase
	// DependeDe son las tablas y vistas importadas de las que depende.
	DependeDe []string
}

// VistasDeBase devuelve las vistas de la importación en su orden, con las
// dependencias que la importación ya calculó: no analiza ningún SQL.
func VistasDeBase(imp Importacion) []VistaDeBase {
	dibujables := map[string]bool{}
	for _, o := range imp.Objetos {
		if conColumnas(o.Categoria) {
			dibujables[o.ID] = true
		}
	}
	r := []VistaDeBase{}
	for _, o := range imp.Objetos {
		if o.Categoria != CategoriaVista && o.Categoria != CategoriaVistaMaterializada {
			continue
		}
		v := VistaDeBase{ID: o.ID, Esquema: o.Esquema, Nombre: o.Nombre, Materializada: o.Categoria == CategoriaVistaMaterializada,
			Columnas: []ColumnaBase{}, DependeDe: []string{}}
		for _, c := range o.Columnas {
			v.Columnas = append(v.Columnas, ColumnaBase{ID: IDColumna(o.Esquema, o.Nombre, c.Nombre), Nombre: c.Nombre, Tipo: c.Tipo})
		}
		for _, d := range imp.Dependencias {
			if d.Origen == o.ID && d.Destino != o.ID && dibujables[d.Destino] {
				v.DependeDe = append(v.DependeDe, d.Destino)
			}
		}
		slices.Sort(v.DependeDe)
		v.DependeDe = slices.Compact(v.DependeDe)
		r = append(r, v)
	}
	return r
}
