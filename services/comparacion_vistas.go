package services

import (
	"slices"
	"strings"

	"diagramas/internal/schema/diff"
)

// repartirTablas separa las tablas de dos vistas del mismo modelo: las que
// están en las dos se comparan; las que un filtro deja fuera de una no son
// altas ni bajas; y de las que el modelo ya no tiene no se sabe la causa.
func repartirTablas(modelo diff.Instantanea, a, b []string) (comunes map[string]bool, fuera, sinConfirmar []string) {
	existe := map[string]bool{}
	for _, e := range modelo.Elementos {
		if e.Padre == "" {
			existe[e.ID] = true
		}
	}
	comunes = map[string]bool{}
	for _, t := range slices.Compact(slices.Sorted(slices.Values(slices.Concat(a, b)))) {
		nombre := strings.TrimPrefix(t, "tabla:")
		switch {
		case !existe[t]:
			sinConfirmar = append(sinConfirmar, nombre)
		case slices.Contains(a, t) && slices.Contains(b, t):
			comunes[t] = true
		default:
			fuera = append(fuera, nombre)
		}
	}
	return comunes, fuera, sinConfirmar
}

// soloTablas deja las tablas indicadas y lo que cuelga de ellas.
func soloTablas(i diff.Instantanea, tablas map[string]bool) diff.Instantanea {
	var r diff.Instantanea
	for _, e := range i.Elementos {
		if tablas[e.ID] || tablas[e.Padre] {
			r.Elementos = append(r.Elementos, e)
		}
	}
	return r
}
