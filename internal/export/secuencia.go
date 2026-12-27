package export

import (
	"math"
	"slices"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting/svg"
)

// Reglas de dibujo de una secuencia, iguales que las del lienzo
// (frontend/src/features/lienzo/secuencia.ts): orden de capas, contenedores sin
// relleno, rótulos de los fragmentos y puntas de los mensajes.

const (
	capaMensajes = 3
	largoPunta   = 9.0
	medioPunta   = 4.5
)

func esSecuencia(e diagrams.Escena) bool {
	return slices.ContainsFunc(e.Elementos, func(x diagrams.Elemento) bool { return x.Tipo == "linea-de-vida" })
}

func esContenedor(tipo string) bool {
	return tipo == "caja" || (strings.HasPrefix(tipo, "fragmento-") && tipo != "fragmento-ref")
}

func capaDe(tipo string) int {
	switch {
	case tipo == "caja":
		return 0
	case esContenedor(tipo), tipo == "rama", tipo == "linea-de-vida":
		return 1
	case tipo == "activacion":
		return 2
	}
	return capaMensajes + 1
}

// partesDeFragmento son la palabra y la condición de un bloque con pestaña.
func partesDeFragmento(tipo, etiqueta string) (string, string, bool) {
	op, ok := strings.CutPrefix(tipo, "fragmento-")
	if !ok || op == "resaltado" || op == "ref" {
		return "", "", false
	}
	if etiqueta != "" {
		etiqueta = "[" + etiqueta + "]"
	}
	return op, etiqueta, true
}

func rotuloDe(tipo, etiqueta string) string {
	if tipo == "rama" && etiqueta != "" {
		return "[" + etiqueta + "]"
	}
	op, ok := strings.CutPrefix(tipo, "fragmento-")
	switch {
	case !ok || op == "resaltado":
		return etiqueta
	case etiqueta == "":
		return op
	}
	return op + " [" + etiqueta + "]"
}

func punta(desde, hasta diagrams.Punto, rellena bool, color svg.Color) []svg.Figura {
	d := math.Hypot(hasta.X-desde.X, hasta.Y-desde.Y)
	if d == 0 {
		return nil
	}
	ux, uy := (hasta.X-desde.X)/d, (hasta.Y-desde.Y)/d
	bx, by := hasta.X-ux*largoPunta, hasta.Y-uy*largoPunta
	f := svg.Figura{Trazo: &color, Grosor: 1.25, Extremo: "butt", Union: "miter", Trazado: []svg.Segmento{
		{Orden: svg.Mover, Puntos: [3]svg.Punto{{X: bx - uy*medioPunta, Y: by + ux*medioPunta}}},
		{Orden: svg.Linea, Puntos: [3]svg.Punto{{X: hasta.X, Y: hasta.Y}}},
		{Orden: svg.Linea, Puntos: [3]svg.Punto{{X: bx + uy*medioPunta, Y: by - ux*medioPunta}}},
	}}
	if rellena {
		f.Relleno = &color
		f.Trazado = append(f.Trazado, svg.Segmento{Orden: svg.Cerrar})
	}
	return []svg.Figura{f}
}

// puntasDe devuelve las puntas de un mensaje; estilo es «trazo-punta».
func puntasDe(estilo string, p []diagrams.Punto, color svg.Color) []svg.Figura {
	_, tipo, _ := strings.Cut(estilo, "-")
	fin := p[len(p)-1]
	switch tipo {
	case "ninguna":
		return nil
	case "cruz":
		var out []svg.Figura
		for _, s := range []float64{1, -1} {
			out = append(out, svg.Figura{Trazo: &color, Grosor: 1.25, Extremo: "butt", Union: "miter", Trazado: []svg.Segmento{
				{Orden: svg.Mover, Puntos: [3]svg.Punto{{X: fin.X - medioPunta, Y: fin.Y - s*medioPunta}}},
				{Orden: svg.Linea, Puntos: [3]svg.Punto{{X: fin.X + medioPunta, Y: fin.Y + s*medioPunta}}},
			}})
		}
		return out
	}
	out := punta(p[len(p)-2], fin, tipo != "abierta", color)
	if tipo == "doble" {
		out = append(out, punta(p[1], p[0], true, color)...)
	}
	return out
}
