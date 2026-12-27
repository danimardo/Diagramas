package bpmn

// 008 RF-113a · Color de eventos, compuertas y tareas, y un tono por carril.
// Los símbolos no cambian. Es el único sitio donde se decide: la pantalla y la
// exportación solo leen la escena.

import (
	"strconv"

	"diagramas/internal/diagrams"
)

// tonosBanda, en el orden de declaración de los carriles.
var tonosBanda = []int{0, 7, 4, 6, 1, 2, 5, 3}

func colorear(elementos []diagrams.Elemento) {
	conCarriles := map[diagrams.ID]bool{}
	porID := map[diagrams.ID]*diagrams.Elemento{}
	for i := range elementos {
		el := &elementos[i]
		porID[el.ID] = el
		if el.Tipo == "carril" {
			conCarriles[el.Padre] = true
		}
	}
	n := 0
	for i := range elementos {
		el := &elementos[i]
		switch el.Tipo {
		case "carril", "participante", "proceso":
			// Un contenedor con carriles deja el tono a estos.
			if conCarriles[el.ID] {
				continue
			}
			el.Color = "cat-" + strconv.Itoa(tonosBanda[n%len(tonosBanda)])
			n++
		}
	}
	// banda es el tono del contenedor más cercano que lo tenga.
	banda := func(el *diagrams.Elemento) string {
		for p, i := porID[el.Padre], 0; p != nil && i < 32; p, i = porID[p.Padre], i+1 {
			switch p.Tipo {
			case "carril", "participante", "proceso":
				if p.Color != "" {
					return p.Color
				}
			}
		}
		return "cat-0"
	}
	for i := range elementos {
		el := &elementos[i]
		if el.Tipo == "carril" || el.Tipo == "participante" || el.Tipo == "proceso" {
			continue
		}
		switch Familia(Tipo(el.Tipo)) {
		case "evento":
			switch Tipo(el.Tipo) {
			case TipoEventoInicio:
				el.Color = "cat-1"
			case TipoEventoFin:
				el.Color = "cat-3"
			default:
				el.Color = "cat-4"
			}
		case "compuerta":
			el.Color = "cat-2"
		case "tarea", "actividad", "subproceso":
			el.Color = banda(el)
		}
	}
}
