package export

import (
	"math"
	"strconv"

	"diagramas/internal/exporting/svg"
	"diagramas/internal/identidad"
)

// CodigoContraste: un color de la identidad se distingue mal del fondo.
// Parámetros campo, ratio y minimo. Es un aviso, no impide exportar.
const CodigoContraste = "EXP-CONTRASTE"

// Contrastes mínimos de WCAG: texto y títulos, 4,5:1; acento, 3:1.
const (
	contrasteTexto  = 4.5
	contrasteAcento = 3.0
)

// AplicarIdentidad devuelve una copia de la plantilla base (o una sin colores
// propios si no hay) con lo que la persona escribió (RF-036). Sin identidad
// devuelve la base.
func AplicarIdentidad(base *Plantilla, id *identidad.Identidad) *Plantilla {
	if id == nil || (*id == identidad.Identidad{Titulo: id.Titulo, Descripcion: id.Descripcion}) {
		return base
	}
	var p Plantilla
	if base != nil {
		p = *base
	} else {
		p = Plantilla{Tipografia: Tipografia{Titulos: "Inter", Texto: "Inter", Codigo: "JetBrains Mono"}, Pie: Banda{Centro: "{pagina} / {paginas}"}}
	}
	poner := func(destino *string, v string) {
		if v != "" {
			*destino = v
		}
	}
	poner(&p.Logotipo, id.Logotipo)
	poner(&p.Colores.Primario, id.ColorPrimario)
	poner(&p.Colores.Acento, id.ColorAcento)
	poner(&p.Colores.Texto, id.ColorTexto)
	poner(&p.Colores.Fondo, id.ColorFondo)
	poner(&p.Tipografia.Titulos, id.TipografiaTitulos)
	poner(&p.Tipografia.Texto, id.TipografiaTexto)
	poner(&p.Autor, id.Autor)
	if id.Encabezado != "" {
		p.Encabezado = Banda{Izquierda: id.Encabezado}
	}
	if id.Pie != "" {
		p.Pie = Banda{Izquierda: id.Pie, Derecha: "{pagina} / {paginas}"}
	}
	return &p
}

// contraste de WCAG entre dos colores opacos, de 1 a 21.
func contraste(a, b svg.Color) float64 {
	lum := func(c svg.Color) float64 {
		lin := func(v float64) float64 {
			x := math.Min(math.Max(v, 0), 1)
			if x <= 0.04045 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
	}
	x, y := lum(a), lum(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// AvisosContraste comprueba los colores con los que de verdad se pinta la
// plantilla sobre su fondo.
func AvisosContraste(p *Plantilla, tema *Tema) []Aviso {
	if p == nil {
		return nil
	}
	c := (&Generador{op: Opciones{Plantilla: p, Tema: tema}}).paleta()
	var av []Aviso
	for _, x := range []struct {
		campo  string
		color  svg.Color
		minimo float64
	}{{"colorTexto", c.texto, contrasteTexto}, {"colorPrimario", c.primario, contrasteTexto}, {"colorAcento", c.acento, contrasteAcento}} {
		if r := contraste(x.color, c.fondo); r < x.minimo {
			av = append(av, Aviso{Codigo: CodigoContraste, Parametros: map[string]string{"campo": x.campo,
				"ratio": strconv.FormatFloat(math.Floor(r*10)/10, 'f', 1, 64), "minimo": strconv.FormatFloat(x.minimo, 'f', 1, 64)}})
		}
	}
	return av
}
