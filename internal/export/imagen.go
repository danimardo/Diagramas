package export

import (
	"math"
	"strconv"
	"strings"

	"diagramas/internal/diagrams"
	"diagramas/internal/exporting/svg"
	"diagramas/internal/validation"
)

// Memoria de la rasterización (RF-041, VAL-003). El piloto T001 midió un
// pico de unas 2,2 veces el mapa RGBA (research.md R-007).
const (
	CodigoMemoria       = "EXP-MEMORIA"
	EscalaImagenInicial = 2.0
	factorMemoria       = 2.2
	AvisoMemoriaBytes   = 300 << 20
	MaxMemoriaBytes     = 1 << 30
	MaxLadoImagen       = 65535
)

// OpcionesImagen: solo una de Escala, Ancho, Alto o DPI; cero es «sin
// indicar». Sin ninguna se usa la escala 2x.
type OpcionesImagen struct {
	Escala float64
	Ancho  int
	Alto   int
	DPI    float64
}

// Dimensiones de la imagen y avisos previos.
type Dimensiones struct {
	Ancho, Alto int
	Escala      float64 // píxeles por unidad de escena
	MemoriaB    int64
	Avisos      []Aviso
}

// Validar comprueba lo que la persona indicó: valores positivos y una sola
// forma de fijar el tamaño. Cero es «sin indicar».
func (op OpcionesImagen) Validar() error {
	indicadas := 0
	for _, v := range []float64{op.Escala, float64(op.Ancho), float64(op.Alto), op.DPI} {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			return opcionNoValida("escala")
		}
		if v != 0 {
			indicadas++
		}
	}
	if indicadas > 1 {
		return combinacion("escala,ancho,alto,dpi")
	}
	return nil
}

// ValidarCalidad admite de 1 a 100 (JPEG, RF-041).
func ValidarCalidad(q int) error {
	if q < 1 || q > 100 {
		return validation.Nuevo(CodigoOpcionNoValida, map[string]string{"campo": "quality"})
	}
	return nil
}

// FondoPorNombre resuelve --background y el fondo del diálogo: transparente o
// #rrggbb.
func FondoPorNombre(v string) (*svg.Color, error) {
	switch strings.ToLower(v) {
	case "transparent", "transparente", "none":
		return &svg.Color{}, nil
	}
	c, ok := ColorHex(v)
	if !ok {
		return nil, validation.Nuevo(CodigoOpcionNoValida, map[string]string{"campo": "background"})
	}
	return &c, nil
}

// DimensionesImagen calcula el tamaño en píxeles conservando las
// proporciones, estima la memoria y avisa o rechaza antes de dibujar.
func DimensionesImagen(l diagrams.Rect, op OpcionesImagen) (Dimensiones, error) {
	if err := op.Validar(); err != nil {
		return Dimensiones{}, err
	}
	an, al := max(l.Ancho, 1), max(l.Alto, 1)
	s := EscalaImagenInicial
	switch {
	case op.Escala != 0:
		s = op.Escala
	case op.Ancho != 0:
		s = float64(op.Ancho) / an
	case op.Alto != 0:
		s = float64(op.Alto) / al
	case op.DPI != 0:
		s = op.DPI / 96
	}
	if !(s > 0) || math.IsInf(s, 0) {
		return Dimensiones{}, opcionNoValida("escala")
	}
	d := Dimensiones{Ancho: int(math.Round(an * s)), Alto: int(math.Round(al * s)), Escala: s}
	if op.Ancho != 0 {
		d.Ancho = op.Ancho
	}
	if op.Alto != 0 {
		d.Alto = op.Alto
	}
	d.Ancho, d.Alto = max(d.Ancho, 1), max(d.Alto, 1)
	if d.Ancho > MaxLadoImagen || d.Alto > MaxLadoImagen {
		return d, validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": "lado", "maximo": strconv.Itoa(MaxLadoImagen)})
	}
	d.MemoriaB = int64(factorMemoria * 4 * float64(d.Ancho) * float64(d.Alto))
	switch {
	case d.MemoriaB > MaxMemoriaBytes:
		return d, validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": "memoria", "maximo": strconv.Itoa(MaxMemoriaBytes >> 20)})
	case d.MemoriaB > AvisoMemoriaBytes:
		d.Avisos = append(d.Avisos, Aviso{Codigo: CodigoMemoria, Parametros: map[string]string{"mb": strconv.FormatInt(d.MemoriaB>>20, 10)}})
	}
	return d, nil
}
