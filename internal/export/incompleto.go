package export

import (
	"math"

	"diagramas/internal/exporting/svg"
)

// Marca visible de un gráfico parcial (011 RF-053): el archivo lo dice aunque
// se separe del informe de la exportación.

const textoIncompleto = "Incompleto"

const (
	franjaIncompleto = 24.0
	anchoMarca       = 92.0
)

// Colores fijos: la marca se lee igual con cualquier tema o plantilla.
var (
	fondoMarca = hx("#92400e")
	textoMarca = hx("#ffffff")
)

func marca(x, y, ancho, alto, tam float64) []svg.Figura {
	f := fondoMarca
	return []svg.Figura{
		{Relleno: &f, Trazado: Rectangulo(x, y, ancho, alto)},
		textoFigura(textoIncompleto, x+ancho/2, y+alto/2+tam*0.35, tam, true, false, textoMarca, svg.Medio),
	}
}

// marcarImagen añade una franja propia sobre el dibujo, sin taparlo.
func marcarImagen(l Lamina) Lamina {
	l.Figuras = append(Colocar(l.Figuras, svg.Matriz{1, 0, 0, 1, 0, franjaIncompleto}), marca(4, 4, anchoMarca, franjaIncompleto-6, 12)...)
	l.Ancho = math.Max(l.Ancho, anchoMarca+8)
	l.Alto += franjaIncompleto
	return l
}

// marcarPagina pone la marca en el margen superior de una página, por encima
// de la línea del encabezado.
func marcarPagina(l *Lamina) {
	l.Sobre = append(l.Sobre, marca((l.Ancho-64)/2, 2, 64, 11, 8)...)
}
