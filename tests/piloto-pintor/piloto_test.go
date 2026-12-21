// Piloto del pintor (011 T001, D-011-1). Desechable: se retira en T025.
// Dibuja escenas del corpus a PDF, PNG y SVG con tdewolff/canvas, con Inter
// y JetBrains Mono incrustadas, y mide memoria y duración a la escala de
// D-003-1. Corre solo con DIAGRAMAS_PILOTO=1 y deja los archivos en
// resultados/ (fuera de Git).
package piloto_test

import (
	"bytes"
	"context"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/pdf"
	"github.com/tdewolff/canvas/renderers/rasterizer"
	"github.com/tdewolff/canvas/renderers/svg"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/languages/sequence"
	"diagramas/internal/languages/sequence/plantuml"
)

const mmPorUnidad = 25.4 / 96 // una unidad de escena es un píxel CSS

type fuentes struct{ inter, mono *canvas.FontFamily }

func cargarFuentes(t *testing.T) fuentes {
	t.Helper()
	dir := filepath.Join("..", "..", "internal", "export", "fuentes")
	leer := func(n string) []byte {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	inter := canvas.NewFontFamily("Inter")
	if err := inter.LoadFont(leer("inter-latin-400-normal.woff2"), 0, canvas.FontRegular); err != nil {
		t.Fatalf("Inter: %v", err)
	}
	if err := inter.LoadFont(leer("inter-latin-600-normal.woff2"), 0, canvas.FontSemiBold); err != nil {
		t.Fatalf("Inter semibold: %v", err)
	}
	mono := canvas.NewFontFamily("JetBrains Mono")
	if err := mono.LoadFont(leer("jetbrains-mono-latin-400-normal.woff2"), 0, canvas.FontRegular); err != nil {
		t.Fatalf("JetBrains Mono: %v", err)
	}
	return fuentes{inter, mono}
}

var (
	tinta  = color.RGBA{0x1f, 0x29, 0x37, 0xff}
	borde  = color.RGBA{0x64, 0x74, 0x8b, 0xff}
	relleno = color.RGBA{0xf8, 0xfa, 0xfc, 0xff}
	cabecera = color.RGBA{0xe2, 0xe8, 0xf0, 0xff}
	teja   = color.RGBA{0xc2, 0x5b, 0x3f, 0xff}
)

// pintar dibuja la escena en un lienzo de canvas con el eje Y hacia abajo.
func pintar(e diagrams.Escena, f fuentes) *canvas.Canvas {
	l := e.Limites
	c := canvas.New((l.Ancho+16)*mmPorUnidad, (l.Alto+16)*mmPorUnidad)
	ctx := canvas.NewContext(c)
	ctx.SetCoordSystem(canvas.CartesianIV)
	ctx.SetView(canvas.Identity.Scale(mmPorUnidad, mmPorUnidad).Translate(8-l.X, 8-l.Y))
	for _, el := range e.Elementos {
		g := el.Geometria
		if g.Ancho > 0 && g.Alto > 0 {
			fondo := relleno
			if el.Tipo == "tabla" || strings.HasPrefix(el.Tipo, "participante") {
				fondo = cabecera
			}
			ctx.SetFillColor(fondo)
			ctx.SetStrokeColor(borde)
			ctx.SetStrokeWidth(1)
			ctx.DrawPath(g.X, g.Y, canvas.Rectangle(g.Ancho, g.Alto))
		} else if g.Ancho > 0 || g.Alto > 0 {
			ctx.SetFillColor(canvas.Transparent)
			ctx.SetStrokeColor(borde)
			ctx.SetStrokeWidth(1)
			ctx.DrawPath(g.X, g.Y, canvas.Line(g.Ancho, g.Alto))
		}
		if el.Etiqueta == "" {
			continue
		}
		familia, estilo := f.inter, canvas.FontRegular
		if el.Tipo == "columna" {
			familia = f.mono
		}
		if el.Tipo == "tabla" {
			estilo = canvas.FontSemiBold
		}
		// 12 unidades de escena (9 pt en el papel).
		cara := familia.Face(12/0.352778, tinta, estilo) // la vista ya escala a mm
		txt := canvas.NewTextLine(cara, el.Etiqueta, canvas.Left)
		ctx.DrawText(g.X+8, g.Y+min(g.Alto, 24)/2+4, txt)
	}
	for _, r := range e.Relaciones {
		if len(r.Puntos) < 2 {
			continue
		}
		p := &canvas.Path{}
		p.MoveTo(r.Puntos[0].X, r.Puntos[0].Y)
		for _, q := range r.Puntos[1:] {
			p.LineTo(q.X, q.Y)
		}
		ctx.SetFillColor(canvas.Transparent)
		ctx.SetStrokeColor(teja)
		ctx.SetStrokeWidth(1.25)
		ctx.DrawPath(0, 0, p)
	}
	return c
}

type medida struct {
	formato  string
	bytes    int
	duracion time.Duration
	picoMB   float64
}

// medir ejecuta fn y muestrea HeapAlloc cada 2 ms para estimar el pico.
func medir(fn func() int) (int, time.Duration, float64) {
	runtime.GC()
	var base runtime.MemStats
	runtime.ReadMemStats(&base)
	var pico uint64
	fin := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		tk := time.NewTicker(2 * time.Millisecond)
		defer tk.Stop()
		for {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			pico = max(pico, m.HeapAlloc)
			select {
			case <-fin:
				return
			case <-tk.C:
			}
		}
	})
	t0 := time.Now()
	n := fn()
	d := time.Since(t0)
	close(fin)
	wg.Wait()
	return n, d, float64(pico-min(pico, base.HeapAlloc)) / (1 << 20)
}

func escribir(t *testing.T, nombre string, e diagrams.Escena, f fuentes, dpmm float64) []medida {
	t.Helper()
	dir := "resultados"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	var out []medida
	formatos := []struct {
		ext string
		fn  func(*canvas.Canvas, *bytes.Buffer) error
	}{
		{"pdf", func(c *canvas.Canvas, b *bytes.Buffer) error {
			o := pdf.DefaultOptions
			o.Date = time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
			w := pdf.New(b, c.W, c.H, &o)
			c.RenderTo(w)
			return w.Close()
		}},
		{"svg", func(c *canvas.Canvas, b *bytes.Buffer) error {
			o := svg.DefaultOptions
			o.SubsetFonts = true
			w := svg.New(b, c.W, c.H, &o)
			c.RenderTo(w)
			return w.Close()
		}},
		{"png", func(c *canvas.Canvas, b *bytes.Buffer) error {
			img := rasterizer.Draw(c, canvas.DPMM(dpmm), canvas.DefaultColorSpace)
			return encodePNG(b, img)
		}},
	}
	for _, fm := range formatos {
		var b bytes.Buffer
		var err error
		n, d, mb := medir(func() int {
			c := pintar(e, f)
			err = fm.fn(c, &b)
			return b.Len()
		})
		if err != nil {
			t.Fatalf("%s.%s: %v", nombre, fm.ext, err)
		}
		if err := os.WriteFile(filepath.Join(dir, nombre+"."+fm.ext), b.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
		out = append(out, medida{fm.ext, n, d, mb})
	}
	return out
}

func escenaDBML(t *testing.T, an *dbml.Analizador, fuente string) diagrams.Escena {
	t.Helper()
	m, diags, err := an.Analizar(t.Context(), fuente)
	if err != nil || m == nil {
		t.Fatalf("dbml: %v %v", err, diags)
	}
	return dbml.Escena(m, diagrams.DetalleCompleto)
}

func analizador(t *testing.T) *dbml.Analizador {
	t.Helper()
	node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Skipf("sin Node: %v", err)
	}
	anf := js.Nuevo(js.Opciones{Node: node})
	t.Cleanup(func() { _ = anf.Cerrar() })
	an, err := dbml.NuevoAnalizador(anf)
	if err != nil {
		t.Fatal(err)
	}
	return an
}

func fuenteEscala(tablas int) string {
	var b strings.Builder
	for i := range tablas {
		fmt.Fprintf(&b, "Table t%d {\n  id integer [pk]\n", i)
		for c := 1; c < 10; c++ {
			fmt.Fprintf(&b, "  c%d varchar\n", c)
		}
		b.WriteString("}\n")
	}
	for r := range 3 * tablas {
		fmt.Fprintf(&b, "Ref: t%d.c%d > t%d.id\n", (r*7)%tablas, r%9+1, (r*13+1+r/tablas*17)%tablas)
	}
	return b.String()
}

func TestPiloto(t *testing.T) {
	if os.Getenv("DIAGRAMAS_PILOTO") != "1" {
		t.Skip("piloto: defina DIAGRAMAS_PILOTO=1")
	}
	f := cargarFuentes(t)
	an := analizador(t)
	corpus := filepath.Join("..", "corpus")
	var informe strings.Builder
	anotar := func(nombre string, e diagrams.Escena, ms []medida) {
		fmt.Fprintf(&informe, "%s (%d elementos, %d relaciones, %.0f×%.0f u)\n", nombre, len(e.Elementos), len(e.Relaciones), e.Limites.Ancho, e.Limites.Alto)
		for _, m := range ms {
			fmt.Fprintf(&informe, "  %s: %d bytes, %v, pico Go +%.1f MB\n", m.formato, m.bytes, m.duracion.Round(time.Millisecond), m.picoMB)
		}
	}
	for _, n := range []string{"tienda.dbml", "relaciones.dbml", "nombres-especiales.dbml"} {
		src, err := os.ReadFile(filepath.Join(corpus, "dbml", n))
		if err != nil {
			t.Fatal(err)
		}
		e := escenaDBML(t, an, string(src))
		anotar(n, e, escribir(t, strings.TrimSuffix(n, ".dbml"), e, f, 2*96/25.4))
	}
	for _, n := range []string{"comentarios.puml", "activaciones.puml"} {
		src, err := os.ReadFile(filepath.Join(corpus, "secuencias", n))
		if err != nil {
			t.Fatal(err)
		}
		r := plantuml.Analizar(string(src))
		if r.Secuencia == nil {
			t.Fatalf("%s: %v", n, r.Diagnosticos)
		}
		e, err := sequence.EscenaDe(r.Secuencia)
		if err != nil {
			t.Fatal(err)
		}
		anotar(n, e, escribir(t, strings.TrimSuffix(n, ".puml"), e, f, 2*96/25.4))
	}
	// Escala de D-003-1: 1.000 tablas, 10.000 columnas y 3.000 relaciones.
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	m, _, err := an.Analizar(ctx, fuenteEscala(1000))
	if err != nil || m == nil {
		t.Fatalf("escala: %v", err)
	}
	e := dbml.Escena(m, diagrams.DetalleCompleto)
	// PNG a 1 px por unidad (96 ppp) para no superar la memoria de la
	// máquina; a 2x el lienzo tendría 4 veces más píxeles.
	anotar("escala-1000", e, escribir(t, "escala-1000", e, f, 96/25.4))
	t.Log("\n" + informe.String())
	if err := os.WriteFile(filepath.Join("resultados", "informe.txt"), []byte(informe.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
