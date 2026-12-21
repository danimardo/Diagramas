package ddl

import (
	"slices"
	"strconv"

	"diagramas/internal/languages/dbml"
)

// DesdeModelo traduce el modelo de 006 al esquema neutro. Solo las
// relaciones físicas N:1 y 1:1 pasan a claves foráneas; las lógicas y
// sugeridas se filtran aquí, en Go, antes de cualquier emisor (T031, RF-055 y
// RF-117), y una N:M física se avisa porque no tiene clave foránea directa.
func DesdeModelo(m *dbml.Modelo) (Esquema, []Aviso) {
	var e Esquema
	var avisos []Aviso
	if m == nil {
		return e, nil
	}
	enums := map[string][]string{}
	for _, en := range m.Enumeraciones {
		vals := make([]string, 0, len(en.Valores))
		for _, v := range en.Valores {
			vals = append(vals, v.Nombre)
		}
		enums[string(en.ID)] = vals
	}
	refs := map[string]Ref{}
	for _, t := range m.Tablas {
		x := Tabla{Esquema: t.Esquema, Nombre: t.Nombre}
		for _, c := range t.Columnas {
			k := Columna{Nombre: c.Nombre, Tipo: c.Tipo, NoNula: !c.Nulable, Unica: c.Unica, Incremento: c.Incremento}
			if c.Predeterminado != nil {
				k.Predeterminado = &Predeterminado{Valor: c.Predeterminado.Valor, Tipo: c.Predeterminado.Tipo}
			}
			if c.Enumeracion != "" {
				k.Enumeracion = slices.Clone(enums[string(c.Enumeracion)])
			}
			if c.PK {
				x.ClavePrimaria = append(x.ClavePrimaria, c.Nombre)
			}
			x.Columnas = append(x.Columnas, k)
		}
		for _, ix := range t.Indices {
			if ix.PK {
				if len(x.ClavePrimaria) == 0 {
					x.ClavePrimaria = slices.Clone(ix.Columnas)
				}
				continue
			}
			x.Indices = append(x.Indices, Indice{Nombre: ix.Nombre, Columnas: slices.Clone(ix.Columnas), Unico: ix.Unico})
		}
		// Una clave compuesta implica columnas no nulas.
		for i := range x.Columnas {
			if slices.Contains(x.ClavePrimaria, x.Columnas[i].Nombre) {
				x.Columnas[i].NoNula = true
			}
		}
		refs[string(t.ID)] = x.Ref()
		e.Tablas = append(e.Tablas, x)
	}
	omitidas := 0
	for _, r := range m.Relaciones {
		if r.Tipo != dbml.Fisica {
			omitidas++
			continue
		}
		o, ok1 := refs[string(r.Origen.Tabla)]
		d, ok2 := refs[string(r.Destino.Tabla)]
		if !ok1 || !ok2 {
			continue
		}
		if r.Cardinalidad == "N:M" {
			avisos = append(avisos, NuevoAviso(CodigoSinEquivalente, "muchos-a-muchos", string(r.ID)))
			continue
		}
		e.ClavesForaneas = append(e.ClavesForaneas, ClaveForanea{
			Nombre: r.Nombre, Tabla: o, Columnas: slices.Clone(r.Origen.Columnas),
			Referencia: d, ColumnasRef: slices.Clone(r.Destino.Columnas),
		})
	}
	if omitidas > 0 {
		a := NuevoAviso(CodigoRelacionOmitida, "relacion-logica", "")
		a.Parametros["cantidad"] = strconv.Itoa(omitidas)
		avisos = append(avisos, a)
	}
	return e, avisos
}
