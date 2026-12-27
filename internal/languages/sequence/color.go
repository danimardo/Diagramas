package sequence

// 007 RF-112a · Color e icono de los participantes. Es el único sitio donde se
// deciden: la pantalla y la exportación solo leen la escena.

import (
	"strconv"

	"diagramas/internal/diagrams"
)

// tonos, en el orden en que aparecen los participantes: añadir uno al final no
// cambia los anteriores.
var tonos = []int{4, 0, 6, 2, 1, 7, 5, 3}

// iconoClase solo existe para las clases que la fuente declara.
var iconoClase = map[TipoParticipante]string{
	ParticipanteActor: "user-round", ParticipanteBaseDeDatos: "database", ParticipanteCola: "inbox",
	ParticipanteEntidad: "box", ParticipanteLimite: "shield", ParticipanteControl: "refresh-cw", ParticipanteColecciones: "layers",
}

const colorBloque = "cat-2"

func colorear(s *Secuencia, elementos []diagrams.Elemento) {
	color := map[diagrams.ID]string{}
	icono := map[diagrams.ID]string{}
	for i, p := range s.Participantes {
		color[p.ID()], icono[p.ID()] = "cat-"+strconv.Itoa(tonos[i%len(tonos)]), iconoClase[p.Tipo]
	}
	// La línea de vida hereda de su participante y la activación, de la línea.
	for i := range elementos {
		el := &elementos[i]
		switch {
		case color[el.ID] != "":
			el.Color, el.Icono = color[el.ID], icono[el.ID]
		case el.Tipo == "linea-de-vida":
			el.Color = color[el.Padre]
			color[el.ID] = el.Color
		case diagrams.FondoSuave(el.Tipo):
			el.Color = colorBloque
		}
	}
	for i := range elementos {
		if el := &elementos[i]; el.Tipo == "activacion" {
			el.Color = color[el.Padre]
		}
	}
}
