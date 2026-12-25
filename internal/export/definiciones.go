package export

import (
	"strings"

	"diagramas/internal/exporting/svg"
)

// Definiciones SQL completas de los objetos importados de un documento
// (014 RF-058). Solo se escriben con IncluirDefiniciones y no se truncan.

// Definicion es el texto de una vista, rutina o trigger.
type Definicion struct {
	Nombre string
	Texto  string
}

const textoDefiniciones = "Definiciones SQL"

const (
	tamDefinicion   = 7.5
	interDefinicion = 10.0
)

// laminasDefiniciones pagina las definiciones en A4 con letra de ancho fijo,
// conservando el sangrado; las líneas largas se parten.
func (g *Generador) laminasDefiniciones(defs []Definicion, pal paleta) []Lamina {
	if len(defs) == 0 {
		return nil
	}
	const margen = 56.0
	f, _, _ := ElegirFuente("JetBrains Mono", false, false)
	columnas := max(int((a4Ancho-2*margen)/f.Ancho("m", tamDefinicion)), 1)
	var ls []Lamina
	var e escritorPagina
	y := 0.0
	linea := func(s string, tam float64, negrita, mono bool, c svg.Color, alto float64) {
		if len(ls) == 0 || y+alto > a4Alto-margen {
			ls = append(ls, g.laminaA4(pal))
			e = escritorPagina{&ls[len(ls)-1]}
			y = margen + 20
		}
		e.texto(s, margen, y, tam, negrita, mono, c, svg.Inicio)
		y += alto
	}
	linea(textoDefiniciones, 14, true, false, pal.primario, 22)
	for _, d := range defs {
		linea(d.Nombre, 10, true, false, pal.primario, 16)
		texto := strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", "    ").Replace(d.Texto)
		for l := range strings.SplitSeq(texto, "\n") {
			r := []rune(l)
			for len(r) > columnas {
				linea(string(r[:columnas]), tamDefinicion, false, true, pal.texto, interDefinicion)
				r = r[columnas:]
			}
			linea(string(r), tamDefinicion, false, true, pal.texto, interDefinicion)
		}
		y += interDefinicion
	}
	return ls
}
