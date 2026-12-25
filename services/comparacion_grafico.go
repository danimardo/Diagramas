package services

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/schema/diff"
)

// La estructura comparada de cada lado, para el gráfico en paralelo (RF-062i)
// y para reabrir una comparación guardada sin sus fuentes (RF-062j).

// ParteGraficaDTO es una columna, clave, índice o relación de un objeto.
type ParteGraficaDTO struct {
	ID      string `json:"id"`
	Tipo    string `json:"tipo"`
	Nombre  string `json:"nombre"`
	Detalle string `json:"detalle,omitempty"`
	// Referencia es el objeto al que apunta una clave foránea.
	Referencia string `json:"referencia,omitempty"`
	// Atributos son las propiedades comparadas (tipo, nulo, predeterminado…),
	// para que una comparación guardada las conserve.
	Atributos map[string]string `json:"atributos,omitempty"`
}

// ObjetoGraficoDTO es una tabla (u otro objeto) con sus partes.
type ObjetoGraficoDTO struct {
	ID     string            `json:"id"`
	Tipo   string            `json:"tipo"`
	Nombre string            `json:"nombre"`
	Partes []ParteGraficaDTO `json:"partes"`
	// Atributos, como la definición de una vista.
	Atributos map[string]string `json:"atributos,omitempty"`
}

// EstructuraDTO son los dos lados: antes es el estado actual y después el
// modelo (a tres bandas, la base de datos y el modelo).
type EstructuraDTO struct {
	Antes   []ObjetoGraficoDTO `json:"antes"`
	Despues []ObjetoGraficoDTO `json:"despues"`
}

func graficoDe(i diff.Instantanea) []ObjetoGraficoDTO {
	p := partesDe(i)
	r := []ObjetoGraficoDTO{}
	posicion := func(e diff.Elemento) int {
		if e.Tipo != "columna" {
			return 1 << 30 // las restricciones, detrás de las columnas
		}
		n, _ := strconv.Atoi(e.Propiedades[diff.PropiedadPosicion])
		return n
	}
	for _, o := range p.objetos {
		x := ObjetoGraficoDTO{ID: o.ID, Tipo: o.Tipo, Nombre: nombreCalificado(o), Partes: []ParteGraficaDTO{}, Atributos: atributos(o)}
		hijos := slices.Clone(p.hijos[o.ID])
		slices.SortStableFunc(hijos, func(a, b diff.Elemento) int { return cmp.Compare(posicion(a), posicion(b)) })
		for _, h := range hijos {
			q := ParteGraficaDTO{ID: h.ID, Tipo: h.Tipo, Nombre: h.Nombre, Atributos: atributos(h)}
			switch h.Tipo {
			case "columna":
				q.Detalle = h.Propiedades["tipo"]
			case "foranea":
				ref, cols, _ := strings.Cut(h.Propiedades["referencia"], "(")
				q.Referencia = ref
				q.Detalle = h.Propiedades["columnas"] + " → " + strings.TrimSuffix(cols, ")")
			default:
				q.Detalle = h.Propiedades["columnas"]
			}
			x.Partes = append(x.Partes, q)
		}
		r = append(r, x)
	}
	slices.SortStableFunc(r, func(a, b ObjetoGraficoDTO) int { return cmp.Compare(a.Nombre, b.Nombre) })
	return r
}

func atributos(e diff.Elemento) map[string]string {
	p := maps.Clone(e.Propiedades)
	delete(p, diff.PropiedadPosicion)
	if len(p) == 0 {
		return nil
	}
	return p
}

func nombreCalificado(e diff.Elemento) string {
	if e.Esquema == "" || e.Esquema == "public" {
		return e.Nombre
	}
	return e.Esquema + "." + e.Nombre
}
