package export

import (
	"embed"
	"encoding/binary"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"

	"diagramas/internal/validation"
)

// Tipografías incrustadas (DS-003): Inter 400 y 600 y JetBrains Mono 400,
// latinas, con licencia OFL (decisión del promotor, 21-12-2026: pintor
// propio sobre golang.org/x/image). Se guardan en TrueType: x/image no
// decodifica WOFF2.
//
//go:embed fuentes/*.ttf
var tipografiasFS embed.FS

// CodigoFuenteNoIncrustable: el permiso de incrustación (OS/2 fsType) de la
// fuente no autoriza su incrustación.
const CodigoFuenteNoIncrustable = "EXP-FUENTE-NO-INCRUSTABLE"

// AvisoGlifoAusente: algún carácter no tiene glifo en la fuente incrustada.
const AvisoGlifoAusente = "EXP-GLIFO-AUSENTE"

// Fuente incrustada.
type Fuente struct {
	// Familia y Peso tal como se declaran en CSS y SVG.
	Familia string
	Peso    int
	// Nombre PostScript sin espacios.
	Nombre string
	Datos  []byte

	font     *sfnt.Font
	upem     float64
	avances  []float64 // en unidades de fuente, por glifo
	ascenso  float64
	descenso float64
	bbox     [4]float64
	mu       sync.Mutex
	runas    map[rune]sfnt.GlyphIndex
	glifos   map[sfnt.GlyphIndex]sfnt.Segments
}

var (
	fuentesOnce sync.Once
	fuentesLis  []*Fuente
	fuentesErr  error
)

func cargarFuentes() ([]*Fuente, error) {
	fuentesOnce.Do(func() {
		defs := []struct {
			archivo, familia, nombre string
			peso                     int
		}{
			{"inter-latin-400-normal.ttf", "Inter", "Inter-Regular", 400},
			{"inter-latin-600-normal.ttf", "Inter", "Inter-SemiBold", 600},
			{"jetbrains-mono-latin-400-normal.ttf", "JetBrains Mono", "JetBrainsMono-Regular", 400},
		}
		for _, d := range defs {
			datos, err := tipografiasFS.ReadFile("fuentes/" + d.archivo)
			if err != nil {
				fuentesErr = err
				return
			}
			if err = PermiteIncrustar(datos); err != nil {
				fuentesErr = err
				return
			}
			f, err := sfnt.Parse(datos)
			if err != nil {
				fuentesErr = err
				return
			}
			u := float64(f.UnitsPerEm())
			ft := &Fuente{Familia: d.familia, Peso: d.peso, Nombre: d.nombre, Datos: datos, font: f, upem: u,
				runas: map[rune]sfnt.GlyphIndex{}, glifos: map[sfnt.GlyphIndex]sfnt.Segments{}}
			ppem := fixed.Int26_6(f.UnitsPerEm()) << 6
			ft.avances = make([]float64, f.NumGlyphs())
			for g := range ft.avances {
				a, err := f.GlyphAdvance(nil, sfnt.GlyphIndex(g), ppem, font.HintingNone)
				if err != nil {
					fuentesErr = err
					return
				}
				ft.avances[g] = float64(a) / 64
			}
			if m, err := f.Metrics(nil, ppem, font.HintingNone); err == nil {
				ft.ascenso, ft.descenso = float64(m.Ascent)/64, float64(m.Descent)/64
			}
			if b, err := f.Bounds(nil, ppem, font.HintingNone); err == nil {
				ft.bbox = [4]float64{float64(b.Min.X) / 64, -float64(b.Max.Y) / 64, float64(b.Max.X) / 64, -float64(b.Min.Y) / 64}
			}
			fuentesLis = append(fuentesLis, ft)
		}
	})
	return fuentesLis, fuentesErr
}

// PermiteIncrustar lee OS/2.fsType: el bit 1 (0x0002) prohíbe incrustar.
// Se incrusta la fuente completa, de modo que también se respeta la
// restricción de subconjuntos (0x0100) sin necesidad de subconjuntarla.
func PermiteIncrustar(datos []byte) error {
	if len(datos) < 12 {
		return validation.Nuevo(CodigoFuenteNoIncrustable, nil)
	}
	n := int(binary.BigEndian.Uint16(datos[4:6]))
	for k := range n {
		o := 12 + 16*k
		if o+16 > len(datos) {
			break
		}
		if string(datos[o:o+4]) != "OS/2" {
			continue
		}
		off := int(binary.BigEndian.Uint32(datos[o+8 : o+12]))
		if off+10 > len(datos) {
			break
		}
		if binary.BigEndian.Uint16(datos[off+8:off+10])&0x0002 != 0 {
			return validation.Nuevo(CodigoFuenteNoIncrustable, nil)
		}
		return nil
	}
	return validation.Nuevo(CodigoFuenteNoIncrustable, nil)
}

// Fuentes devuelve las tres fuentes incrustadas.
func Fuentes() ([]*Fuente, error) { return cargarFuentes() }

// ElegirFuente resuelve una familia CSS y un peso a una fuente incrustada.
// Solo hay una monoespaciada (400); el resto usa Inter. El segundo valor es
// falso cuando la elección es una aproximación (cursiva o negrita de la
// monoespaciada).
func ElegirFuente(familia string, negrita, cursiva bool) (*Fuente, bool, error) {
	fs, err := cargarFuentes()
	if err != nil {
		return nil, false, err
	}
	f := strings.ToLower(familia)
	exacta := !cursiva
	for _, m := range []string{"mono", "jetbrains", "courier", "consolas", "menlo", "code"} {
		if strings.Contains(f, m) {
			return fs[2], exacta && !negrita, nil
		}
	}
	if negrita {
		return fs[1], exacta, nil
	}
	return fs[0], exacta, nil
}

// Glifo de un carácter.
type Glifo struct {
	ID    uint16
	Runa  rune
	Ancho float64 // en unidades de fuente
}

func (f *Fuente) glifo(r rune) (sfnt.GlyphIndex, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if g, ok := f.runas[r]; ok {
		return g, g != 0
	}
	g, err := f.font.GlyphIndex(nil, r)
	if err != nil {
		g = 0
	}
	f.runas[r] = g
	return g, g != 0
}

// Glifos convierte una cadena en glifos. Los caracteres de control se
// sustituyen por un espacio y los que la fuente no cubre dan el glifo 0
// (.notdef); el segundo valor cuenta estos últimos.
func (f *Fuente) Glifos(s string) ([]Glifo, int) {
	var out []Glifo
	falta := 0
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			r = ' '
		}
		g, ok := f.glifo(r)
		if !ok {
			falta++
		}
		out = append(out, Glifo{ID: uint16(g), Runa: r, Ancho: f.avances[g]})
	}
	return out, falta
}

// Ancho de una cadena en unidades del texto con el tamaño dado.
func (f *Fuente) Ancho(s string, tamano float64) float64 {
	gs, _ := f.Glifos(s)
	var a float64
	for _, g := range gs {
		a += g.Ancho
	}
	return a * tamano / f.upem
}

// contorno devuelve los segmentos del glifo en unidades de fuente (eje Y
// hacia abajo).
func (f *Fuente) contorno(g uint16) sfnt.Segments {
	f.mu.Lock()
	defer f.mu.Unlock()
	if s, ok := f.glifos[sfnt.GlyphIndex(g)]; ok {
		return s
	}
	s, err := f.font.LoadGlyph(nil, sfnt.GlyphIndex(g), fixed.Int26_6(f.font.UnitsPerEm())<<6, nil)
	if err != nil {
		s = nil
	}
	f.glifos[sfnt.GlyphIndex(g)] = s
	return s
}

// desplazamientoBase devuelve cuánto hay que bajar la línea de base
// respecto de la «y» del texto según dominant-baseline.
func (f *Fuente) desplazamientoBase(base string, tamano float64) float64 {
	switch base {
	case "central":
		return (f.ascenso - f.descenso) / 2 / f.upem * tamano
	case "middle":
		return 0.35 * tamano
	case "hanging", "text-before-edge":
		return f.ascenso / f.upem * tamano
	case "text-after-edge":
		return -f.descenso / f.upem * tamano
	}
	return 0
}
