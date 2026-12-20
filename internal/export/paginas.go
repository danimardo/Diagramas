// Package export calcula la composición de las salidas desde la escena de
// 003: paginación con umbral de legibilidad y marcas de continuidad
// (RF-037 a RF-040), dimensiones y memoria de las imágenes (RF-041) y el
// plan previo a escribir. No depende de Wails ni del pintor: todo se calcula
// antes de dibujar, para informar del número de páginas y de los avisos.
package export

import (
	"math"
	"strconv"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// Códigos estables (contracts/servicios.md).
const (
	CodigoCombinacionInvalida = "EXP-COMBINACION-INVALIDA"
	CodigoTopeSuperado        = "EXP-TOPE-SUPERADO"
	// CodigoOpcionNoValida: un valor fuera de su intervalo (umbral, solape,
	// escala, tamaño u orientación). Parámetro campo.
	CodigoOpcionNoValida = "EXP-OPCION-NO-VALIDA"
	// CodigoTextoIlegible: aviso; el texto final queda por debajo del umbral.
	CodigoTextoIlegible = "EXP-TEXTO-ILEGIBLE"
)

// Medidas.
const (
	// MMPorUnidad: una unidad de escena es un píxel CSS (1/96 de pulgada).
	MMPorUnidad = 25.4 / 96
	mmPorPunto  = 25.4 / 72
	// MargenMM a cada lado de la página.
	MargenMM = 10.0
	// TextoEscenaPorOmision: tamaño del texto relevante en unidades de
	// escena (12 px, 9 pt a escala natural), el que usan los lenguajes.
	TextoEscenaPorOmision = 12.0
	SolapePorOmision      = 10.0
	UmbralPorOmision      = 10.0
	UmbralMinimo          = 7.0
	UmbralMaximo          = 14.0
	MaxPaginas            = 500
)

// Modo de composición.
type Modo string

// Modos (data-model.md). El automático es el de los consolidados: una
// página si el texto es legible y, si no, vista general y detalles (RF-039).
const (
	ModoAutomatico Modo = ""
	ModoAjuste     Modo = "ajuste"
	ModoAdaptativa Modo = "adaptativa"
	ModoMosaico    Modo = "mosaico"
)

// Tamano de página.
type Tamano string

// Tamaños admitidos.
const (
	A0         Tamano = "A0"
	A1         Tamano = "A1"
	A2         Tamano = "A2"
	A3         Tamano = "A3"
	A4         Tamano = "A4"
	Carta      Tamano = "carta"
	Automatico Tamano = "automatico"
)

var medidas = map[Tamano][2]float64{
	A0: {841, 1189}, A1: {594, 841}, A2: {420, 594}, A3: {297, 420}, A4: {210, 297}, Carta: {215.9, 279.4},
}

// Orientacion de página.
type Orientacion string

// Orientaciones.
const (
	OrientacionAutomatica Orientacion = ""
	Vertical              Orientacion = "vertical"
	Horizontal            Orientacion = "horizontal"
)

// OpcionesPagina (data-model.md). Escala nil es la natural o la de ajuste.
type OpcionesPagina struct {
	Tamano      Tamano
	Orientacion Orientacion
	Modo        Modo
	Escala      *float64
	Solape      float64 // mm
	UmbralTexto float64 // pt
	// TextoEscena: tamaño del texto relevante en unidades de escena; 0 es
	// TextoEscenaPorOmision.
	TextoEscena float64
}

// OpcionesPorOmision: A4, orientación automática, modo automático, solape de
// 10 mm y umbral de 10 pt.
func OpcionesPorOmision() OpcionesPagina {
	return OpcionesPagina{Tamano: A4, Solape: SolapePorOmision, UmbralTexto: UmbralPorOmision}
}

// Banderas de la CLI y del diálogo (RF-037).
type Banderas struct {
	Ajuste  bool
	Mosaico bool
	Escala  *float64
}

func combinacion(campos string) error {
	return validation.Nuevo(CodigoCombinacionInvalida, map[string]string{"campos": campos})
}

func opcionNoValida(campo string) error {
	return validation.Nuevo(CodigoOpcionNoValida, map[string]string{"campo": campo})
}

// Resolver convierte las banderas en opciones; --fit es incompatible con
// --tile y con --scale y se rechaza antes de escribir.
func Resolver(b Banderas) (OpcionesPagina, error) {
	op := OpcionesPorOmision()
	switch {
	case b.Ajuste && b.Mosaico:
		return op, combinacion("ajuste,mosaico")
	case b.Ajuste && b.Escala != nil:
		return op, combinacion("ajuste,escala")
	case b.Ajuste:
		op.Modo = ModoAjuste
	case b.Mosaico:
		op.Modo = ModoMosaico
	}
	op.Escala = b.Escala
	return op, op.Validar()
}

// Validar comprueba intervalos y combinaciones.
func (o OpcionesPagina) Validar() error {
	switch {
	case !(o.UmbralTexto >= UmbralMinimo && o.UmbralTexto <= UmbralMaximo):
		return opcionNoValida("umbralTexto")
	case !(o.Solape >= 0 && o.Solape <= 100):
		return opcionNoValida("solape")
	case o.Escala != nil && !(*o.Escala > 0 && *o.Escala <= 100):
		return opcionNoValida("escala")
	case o.Modo == ModoAjuste && o.Escala != nil:
		return combinacion("ajuste,escala")
	case o.TextoEscena < 0 || math.IsNaN(o.TextoEscena):
		return opcionNoValida("textoEscena")
	}
	if _, ok := medidas[o.Tamano]; !ok && o.Tamano != Automatico {
		return opcionNoValida("tamano")
	}
	switch o.Modo {
	case ModoAutomatico, ModoAjuste, ModoAdaptativa, ModoMosaico:
	default:
		return opcionNoValida("modo")
	}
	switch o.Orientacion {
	case OrientacionAutomatica, Vertical, Horizontal:
	default:
		return opcionNoValida("orientacion")
	}
	return nil
}

// Pagina del plan. Recorte está en unidades de escena; AnchoMM y AltoMM son
// las del papel.
type Pagina struct {
	Indice       int
	Fila         int
	Columna      int
	Recorte      diagrams.Rect
	AnchoMM      float64
	AltoMM       float64
	VistaGeneral bool
	Escala       float64
}

// Marca de continuidad: la relación sigue en la página Destino.
type Marca struct {
	Pagina   int
	Relacion diagrams.ID
	Punto    diagrams.Punto
	Destino  int
}

// Aviso del plan, sin contenido del usuario.
type Aviso struct {
	Codigo     string
	Parametros map[string]string
}

// PlanPaginas es la composición calculada antes de escribir.
type PlanPaginas struct {
	Paginas []Pagina
	Marcas  []Marca
	// Escala de las páginas de detalle (o de la única).
	Escala float64
	// TextoPt: tamaño final del texto relevante en las páginas de detalle.
	TextoPt float64
	Legible bool
	Avisos  []Aviso
}

func ptStr(v float64) string { return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64) }

// Paginar calcula la composición de una escena.
func Paginar(e diagrams.Escena, op OpcionesPagina) (PlanPaginas, error) {
	if err := op.Validar(); err != nil {
		return PlanPaginas{}, err
	}
	l := e.Limites
	if !(l.Ancho >= 0 && l.Alto >= 0) || math.IsInf(l.Ancho, 0) || math.IsInf(l.Alto, 0) {
		return PlanPaginas{}, opcionNoValida("limites")
	}
	l.Ancho, l.Alto = max(l.Ancho, 1), max(l.Alto, 1)
	texto := op.TextoEscena
	if texto == 0 {
		texto = TextoEscenaPorOmision
	}
	natural := texto * MMPorUnidad / mmPorPunto // pt a escala 1
	minimo := math.Min(op.UmbralTexto, natural)
	tamano := op.Tamano
	if tamano == "" {
		tamano = A4
	}

	switch {
	case op.Modo == ModoAdaptativa || tamano == Automatico && op.Modo != ModoMosaico:
		s := 1.0
		if op.Escala != nil {
			s = *op.Escala
		}
		p := Pagina{Recorte: l, AnchoMM: l.Ancho*MMPorUnidad*s + 2*MargenMM, AltoMM: l.Alto*MMPorUnidad*s + 2*MargenMM, Escala: s}
		return terminar(e, []Pagina{p}, s, natural, minimo, op.UmbralTexto), nil
	case tamano == Automatico:
		return PlanPaginas{}, combinacion("mosaico,automatico")
	}

	ancho, alto, sAjuste := orientar(tamano, op.Orientacion, l)
	switch op.Modo {
	case ModoAjuste:
		p := Pagina{Recorte: l, AnchoMM: ancho, AltoMM: alto, Escala: sAjuste}
		return terminar(e, []Pagina{p}, sAjuste, natural, minimo, op.UmbralTexto), nil
	case ModoMosaico:
		s := 1.0
		if op.Escala != nil {
			s = *op.Escala
		}
		ps, err := mosaico(l, ancho, alto, s, op.Solape)
		if err != nil {
			return PlanPaginas{}, err
		}
		return terminar(e, ps, s, natural, minimo, op.UmbralTexto), nil
	}
	// Automático: una página a la escala de ajuste sin ampliar; si el texto
	// no es legible, vista general y detalles al umbral (RF-039).
	s := math.Min(sAjuste, 1)
	if natural*s >= minimo-1e-9 {
		p := Pagina{Recorte: l, AnchoMM: ancho, AltoMM: alto, Escala: s}
		return terminar(e, []Pagina{p}, s, natural, minimo, op.UmbralTexto), nil
	}
	sDet := op.UmbralTexto / natural
	ps, err := mosaico(l, ancho, alto, sDet, op.Solape)
	if err != nil {
		return PlanPaginas{}, err
	}
	general := Pagina{Recorte: l, AnchoMM: ancho, AltoMM: alto, VistaGeneral: true, Escala: sAjuste}
	for i := range ps {
		ps[i].Indice++
	}
	plan := terminar(e, append([]Pagina{general}, ps...), sDet, natural, minimo, op.UmbralTexto)
	return plan, nil
}

// orientar devuelve el papel y la escala de ajuste; la orientación
// automática elige la que da más escala.
func orientar(t Tamano, o Orientacion, l diagrams.Rect) (float64, float64, float64) {
	m := medidas[t]
	ajuste := func(a, b float64) float64 {
		return math.Min((a-2*MargenMM)/(l.Ancho*MMPorUnidad), (b-2*MargenMM)/(l.Alto*MMPorUnidad))
	}
	v, h := ajuste(m[0], m[1]), ajuste(m[1], m[0])
	switch {
	case o == Vertical, o == OrientacionAutomatica && v >= h:
		return m[0], m[1], v
	default:
		return m[1], m[0], h
	}
}

func mosaico(l diagrams.Rect, ancho, alto, s, solapeMM float64) ([]Pagina, error) {
	utilX := (ancho - 2*MargenMM) / (MMPorUnidad * s)
	utilY := (alto - 2*MargenMM) / (MMPorUnidad * s)
	sol := solapeMM / (MMPorUnidad * s)
	if sol >= utilX || sol >= utilY {
		return nil, opcionNoValida("solape")
	}
	cols := pasos(l.Ancho, utilX, sol)
	filas := pasos(l.Alto, utilY, sol)
	if cols*filas > MaxPaginas || cols <= 0 || filas <= 0 {
		return nil, validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": "paginas", "maximo": strconv.Itoa(MaxPaginas)})
	}
	var ps []Pagina
	for f := range filas {
		for c := range cols {
			r := diagrams.Rect{X: l.X + float64(c)*(utilX-sol), Y: l.Y + float64(f)*(utilY-sol), Ancho: utilX, Alto: utilY}
			ps = append(ps, Pagina{Indice: len(ps), Fila: f, Columna: c, Recorte: r, AnchoMM: ancho, AltoMM: alto, Escala: s})
		}
	}
	return ps, nil
}

func pasos(total, util, sol float64) int {
	if total <= util {
		return 1
	}
	n := math.Ceil((total - sol) / (util - sol))
	if n > MaxPaginas || math.IsNaN(n) {
		return MaxPaginas + 1
	}
	return int(n)
}

func terminar(e diagrams.Escena, ps []Pagina, s, natural, minimo, umbral float64) PlanPaginas {
	plan := PlanPaginas{Paginas: ps, Escala: s, TextoPt: natural * s}
	plan.Legible = plan.TextoPt >= minimo-1e-9
	if !plan.Legible {
		plan.Avisos = append(plan.Avisos, Aviso{Codigo: CodigoTextoIlegible, Parametros: map[string]string{"pt": ptStr(plan.TextoPt), "umbral": ptStr(umbral)}})
	}
	var detalle []int
	for i, p := range ps {
		if !p.VistaGeneral {
			detalle = append(detalle, i)
		}
	}
	if len(detalle) > 1 {
		plan.Marcas = marcas(e, ps, detalle)
	}
	return plan
}

// marcas calcula las marcas de continuidad de las páginas de detalle. Cada
// cruce de un borde da una marca en la página que se deja y su recíproca en
// la de destino, en el punto de la conexión más cercano dentro de ella.
func marcas(e diagrams.Escena, ps []Pagina, detalle []int) []Marca {
	type clave struct {
		pag, dest int
		rel       diagrams.ID
	}
	vistas := map[clave]bool{}
	var out []Marca
	poner := func(m Marca) {
		k := clave{m.Pagina, m.Destino, m.Relacion}
		if !vistas[k] {
			vistas[k] = true
			out = append(out, m)
		}
	}
	for _, r := range e.Relaciones {
		for k := 0; k+1 < len(r.Puntos); k++ {
			a, b := r.Puntos[k], r.Puntos[k+1]
			lon := math.Hypot(b.X-a.X, b.Y-a.Y)
			if lon == 0 {
				continue
			}
			eps := math.Min(0.5/lon, 0.5)
			for _, i := range detalle {
				t0, t1, ok := recortar(ps[i].Recorte, a, b)
				if !ok {
					continue
				}
				cruces := []struct{ t, fuera float64 }{}
				if t1 < 1 {
					cruces = append(cruces, struct{ t, fuera float64 }{t1, math.Min(t1+eps, 1)})
				}
				if t0 > 0 {
					cruces = append(cruces, struct{ t, fuera float64 }{t0, math.Max(t0-eps, 0)})
				}
				for _, c := range cruces {
					o := punto(a, b, c.fuera)
					for _, j := range detalle {
						if j == i || !contiene(ps[j].Recorte, o) {
							continue
						}
						poner(Marca{Pagina: i, Relacion: r.ID, Punto: punto(a, b, c.t), Destino: j})
						u0, u1, ok := recortar(ps[j].Recorte, a, b)
						if ok {
							poner(Marca{Pagina: j, Relacion: r.ID, Punto: punto(a, b, math.Min(math.Max(c.t, u0), u1)), Destino: i})
						}
						break
					}
				}
			}
		}
	}
	return out
}

func punto(a, b diagrams.Punto, t float64) diagrams.Punto {
	return diagrams.Punto{X: a.X + (b.X-a.X)*t, Y: a.Y + (b.Y-a.Y)*t}
}

func contiene(r diagrams.Rect, p diagrams.Punto) bool {
	return p.X >= r.X && p.X <= r.X+r.Ancho && p.Y >= r.Y && p.Y <= r.Y+r.Alto
}

// recortar aplica Liang-Barsky: el intervalo [t0, t1] del segmento dentro
// del rectángulo.
func recortar(r diagrams.Rect, a, b diagrams.Punto) (float64, float64, bool) {
	dx, dy := b.X-a.X, b.Y-a.Y
	t0, t1 := 0.0, 1.0
	for _, c := range [4][2]float64{
		{-dx, a.X - r.X}, {dx, r.X + r.Ancho - a.X},
		{-dy, a.Y - r.Y}, {dy, r.Y + r.Alto - a.Y},
	} {
		p, q := c[0], c[1]
		if p == 0 {
			if q < 0 {
				return 0, 0, false
			}
			continue
		}
		t := q / p
		if p < 0 {
			t0 = math.Max(t0, t)
		} else {
			t1 = math.Min(t1, t)
		}
		if t0 > t1 {
			return 0, 0, false
		}
	}
	return t0, t1, true
}
