package svg_test

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/engines/js"
	"diagramas/internal/exporting/svg"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/validation"
)

func cerca(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

func leer(t *testing.T, fuente string) *svg.Dibujo {
	t.Helper()
	d, err := svg.Leer(fuente, svg.TopesPorOmision)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

const cab = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="10 20 100 50">`

func TestTrazadoRelativoAbreviadoYArcos(t *testing.T) {
	segs, ok := svg.Trazado("m10,10 h5 v5 l-5-5z M0 0 20 0 S30 10 40 0 Q50 10 60 0 T80 0 A10 10 0 0 1 100 0")
	if !ok {
		t.Fatal("trazado no válido")
	}
	if segs[0].Puntos[0] != (svg.Punto{X: 10, Y: 10}) || segs[1].Puntos[0] != (svg.Punto{X: 15, Y: 10}) || segs[2].Puntos[0] != (svg.Punto{X: 15, Y: 15}) {
		t.Errorf("relativos: %+v", segs[:3])
	}
	// «M0 0 20 0»: el segundo par es una línea.
	if segs[5].Orden != svg.Mover || segs[6].Orden != svg.Linea || segs[6].Puntos[0].X != 20 {
		t.Errorf("pares tras M: %+v", segs[5:7])
	}
	ultimo := segs[len(segs)-1]
	if ultimo.Orden != svg.Cubica || ultimo.Puntos[2] != (svg.Punto{X: 100, Y: 0}) {
		t.Errorf("arco termina en %+v", ultimo)
	}
	// Un semicírculo de radio 10 pasa por (90, -10) con barrido positivo… en
	// coordenadas SVG (y hacia abajo), por encima.
	medio := segs[len(segs)-2].Puntos[2]
	if !cerca(medio.X, 90) || !cerca(medio.Y, -10) {
		t.Errorf("punto medio del arco = %+v", medio)
	}
	// Banderas compactas «01».
	if _, ok := svg.Trazado("M0 0A5 5 0 0110 0"); !ok {
		t.Error("banderas compactas rechazadas")
	}
	for _, malo := range []string{"M0", "X10 10", "M0 0 L", "M0 0 A5 5 0 2 1 10 0"} {
		if _, ok := svg.Trazado(malo); ok {
			t.Errorf("%q aceptado", malo)
		}
	}
}

func TestTransformacionesYViewBox(t *testing.T) {
	d := leer(t, cab+`<g transform="translate(10,20) scale(2)"><rect x="5" y="5" width="10" height="10" fill="#f00"/></g>`+
		`<g transform="rotate(90, 60, 45)"><line x1="60" y1="45" x2="70" y2="45" stroke="black"/></g></svg>`)
	if d.Ancho != 100 || d.Alto != 50 {
		t.Errorf("dimensiones %v×%v", d.Ancho, d.Alto)
	}
	r := d.Figuras[0]
	// viewBox desplaza (-10, -20); translate (10, 20); scale 2: (5,5) → (10,10).
	if p := r.Trazado[0].Puntos[0]; !cerca(p.X, 10) || !cerca(p.Y, 10) {
		t.Errorf("rect empieza en %+v", p)
	}
	if r.Relleno == nil || *r.Relleno != (svg.Color{R: 1, A: 1}) {
		t.Errorf("relleno %+v", r.Relleno)
	}
	l := d.Figuras[1]
	if p := l.Trazado[1].Puntos[0]; !cerca(p.X, 50) || !cerca(p.Y, 35) {
		t.Errorf("línea girada termina en %+v", p)
	}
	if l.Relleno != nil || l.Trazo == nil || !cerca(l.Grosor, 1) {
		t.Errorf("línea: %+v", l)
	}
}

func TestVariablesYColoresDeMermaid(t *testing.T) {
	casos := map[string]svg.Color{
		"#336699": {R: 0x33 / 255.0, G: 0x66 / 255.0, B: 0x99 / 255.0, A: 1},
		"#fff8":   {R: 1, G: 1, B: 1, A: 0x88 / 255.0},
		"rgb(from #102030 clamp(0, r + 5, 255) clamp(0, g - 5, 255) b / alpha)": {R: 0x15 / 255.0, G: 0x1b / 255.0, B: 0x30 / 255.0, A: 1},
		"rgb(0 0 0 / 0.06)":                      {A: 0.06},
		"rgba(255, 0, 0, 0.5)":                   {R: 1, A: 0.5},
		"color-mix(in srgb,#ffffff 50%,#000000)": {R: 0.5, G: 0.5, B: 0.5, A: 1},
		// Contraste de Mermaid: fondo claro → texto oscuro; oscuro → blanco.
		"color(from color(from #f0f1fe srgb-linear clamp(0,((0.2126*r + 0.7152*g + 0.0722*b) - 0.217316)*1e9,1) 0 0 / 1) srgb calc(1 + -0.878431*r) calc(1 + -0.866667*r) calc(1 + -0.74902*r))": {R: 1 - 0.878431, G: 1 - 0.866667, B: 1 - 0.74902, A: 1},
		"color(from color(from #101020 srgb-linear clamp(0,((0.2126*r + 0.7152*g + 0.0722*b) - 0.217316)*1e9,1) 0 0 / 1) srgb calc(1 + -0.878431*r) calc(1 + -0.866667*r) calc(1 + -0.74902*r))": {R: 1, G: 1, B: 1, A: 1},
	}
	for s, quiere := range casos {
		c, ok := svg.ParsearColor(s)
		if !ok || !cerca(c.R, quiere.R) || !cerca(c.G, quiere.G) || !cerca(c.B, quiere.B) || !cerca(c.A, quiere.A) {
			t.Errorf("%.40s: %+v %v, quiere %+v", s, c, ok, quiere)
		}
	}
	for _, malo := range []string{"#12", "rgb(1,2)", "hsl(0,0%,0%)", "color(from #fff lab 1 2 3)", "color-mix(in oklch, red, blue)", "calc(1"} {
		if _, ok := svg.ParsearColor(malo); ok {
			t.Errorf("%q aceptado", malo)
		}
	}
	d := leer(t, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" style="--_a:var(--mermaid-a,#00ff00);--_b:var(--_a);--_c:var(--_d)" font-size="var(--_fs, 12px)">`+
		`<rect width="1" height="1" fill="var(--_b)"/><rect width="1" height="1" fill="var(--_c)"/><text x="1" y="2" fill="var(--_b)">hola</text></svg>`)
	if len(d.Figuras) != 2 || d.Figuras[0].Relleno.G != 1 {
		t.Fatalf("figuras %+v", d.Figuras)
	}
	if tx := d.Figuras[1].Texto; tx == nil || tx.Tamano != 12 || tx.Cadena != "hola" {
		t.Errorf("texto %+v", tx)
	}
	if !slices.Contains(d.Avisos, svg.AvisoColor) {
		t.Errorf("var() sin valor ni alternativa sin aviso: %v", d.Avisos)
	}
	// Un ciclo de variables no cuelga.
	d = leer(t, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" style="--a:var(--b);--b:var(--a)"><rect width="1" height="1" fill="var(--a)"/></svg>`)
	if len(d.Figuras) != 0 || !slices.Contains(d.Avisos, svg.AvisoColor) {
		t.Errorf("ciclo: %+v", d)
	}
}

func TestHerenciaTextoYOpacidad(t *testing.T) {
	d := leer(t, cab+`<g fill="#000" font-family="'JetBrains Mono', monospace" font-weight="bold" opacity="0.5" text-anchor="middle">`+
		`<text x="10" y="20" font-size="10pt">uno<tspan x="5" dy="12" font-weight="normal">dos</tspan></text>`+
		`<rect width="2" height="2" fill-opacity="0.5" display="none"/><polyline points="0,0 1,1" fill="none" stroke="#000" stroke-dasharray="2 1"/></g></svg>`)
	if len(d.Figuras) != 3 {
		t.Fatalf("figuras %d: %+v", len(d.Figuras), d.Figuras)
	}
	uno, dos := d.Figuras[0].Texto, d.Figuras[1].Texto
	if uno.Familia != "JetBrains Mono" || !uno.Negrita || uno.Anclaje != svg.Medio || !cerca(uno.Tamano, 10*96.0/72) || !cerca(uno.Relleno.A, 0.5) {
		t.Errorf("uno %+v", uno)
	}
	if dos.Negrita || dos.X != 5 || dos.Y != 32 {
		t.Errorf("dos %+v", dos)
	}
	if p := d.Figuras[2]; p.Relleno != nil || len(p.Discontinuo) != 2 {
		t.Errorf("polilínea %+v", p)
	}
}

func TestRechazosYOmisiones(t *testing.T) {
	for nombre, fuente := range map[string]string{
		"DTD":        `<!DOCTYPE svg [<!ENTITY a "x">]><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"/>`,
		"no SVG":     `<html xmlns="http://www.w3.org/1999/xhtml"/>`,
		"sin medida": `<svg xmlns="http://www.w3.org/2000/svg" width="100%"/>`,
		"truncado":   `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><g>`,
	} {
		if _, err := svg.Leer(fuente, svg.TopesPorOmision); !validation.Es(err, svg.CodigoNoValido) {
			t.Errorf("%s: err = %v", nombre, err)
		}
	}
	d := leer(t, cab+`<script>alert(1)</script><image href="https://ejemplo.invalid/a.png" width="1" height="1"/>`+
		`<foreignObject width="1" height="1"><div xmlns="http://www.w3.org/1999/xhtml">x</div></foreignObject>`+
		`<style>.a{fill:red}</style><rect width="1" height="1" filter="url(#f)"/></svg>`)
	if len(d.Figuras) != 1 {
		t.Errorf("figuras %+v", d.Figuras)
	}
	for _, a := range []string{svg.AvisoElemento, svg.AvisoExterno, svg.AvisoEstiloCSS, svg.AvisoFiltro} {
		if !slices.Contains(d.Avisos, a) {
			t.Errorf("falta el aviso %s en %v", a, d.Avisos)
		}
	}
	topes := svg.TopesPorOmision
	topes.Figuras = 2
	if _, err := svg.Leer(cab+strings.Repeat(`<rect width="1" height="1"/>`, 3)+`</svg>`, topes); !validation.Es(err, validation.CodigoTope) {
		t.Errorf("tope de figuras: %v", err)
	}
}

// contar devuelve los textos y trazados de un dibujo.
func contar(d *svg.Dibujo) (textos, trazados int) {
	for _, f := range d.Figuras {
		if f.Texto != nil {
			textos++
		} else {
			trazados++
		}
	}
	return
}

func TestFixturasDeMermaid(t *testing.T) {
	quiere := map[string][2]int{"flowchart.svg": {6, 13}, "pie.svg": {5, 4}}
	for nombre, q := range quiere {
		b, err := os.ReadFile(filepath.Join("testdata", nombre))
		if err != nil {
			t.Fatal(err)
		}
		d := leer(t, string(b))
		tx, tr := contar(d)
		if tx != q[0] || tr != q[1] {
			t.Errorf("%s: %d textos y %d trazados, quiere %v", nombre, tx, tr, q)
		}
		if slices.Contains(d.Avisos, svg.AvisoColor) || slices.Contains(d.Avisos, svg.AvisoUnidad) {
			t.Errorf("%s: avisos %v", nombre, d.Avisos)
		}
	}
	// El texto de los nodos del diagrama de flujo es oscuro sobre fondo claro.
	b, _ := os.ReadFile(filepath.Join("testdata", "flowchart.svg"))
	d := leer(t, string(b))
	for _, f := range d.Figuras {
		if f.Texto != nil && f.Texto.Cadena == "Pedido" {
			if c := f.Texto.Relleno; c.R > 0.3 || f.Texto.Anclaje != svg.Medio || f.Texto.Familia != "Inter" || !cerca(f.Texto.Tamano, 14) {
				t.Errorf("texto del nodo: %+v %+v", f.Texto, c)
			}
		}
	}
	// El sankey usa gradientes: se aproximan con aviso; el wardley gira texto.
	for _, n := range []string{"sankey.svg", "wardley.svg"} {
		b, _ := os.ReadFile(filepath.Join("testdata", n))
		d := leer(t, string(b))
		if n == "sankey.svg" && !slices.Contains(d.Avisos, svg.AvisoGradiente) {
			t.Errorf("sankey sin aviso de gradiente: %v", d.Avisos)
		}
		if n == "wardley.svg" && !slices.ContainsFunc(d.Figuras, func(f svg.Figura) bool { return f.Texto != nil && cerca(f.Texto.Matriz[1], -1) }) {
			t.Error("wardley sin texto girado")
		}
	}
}

const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

// Piloto de T029 con el SVG de 009: todas las familias del corpus se leen
// sin colores ni unidades sin resolver, con todos sus textos.
func TestPilotoCorpusMermaid(t *testing.T) {
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
	if err != nil {
		t.Fatal(err)
	}
	anf := js.Nuevo(js.Opciones{Node: node})
	t.Cleanup(func() { _ = anf.Cerrar() })
	an, err := mermaid.NuevoAnalizador(anf)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "..", "..", "tests", "corpus", "mermaid", "familias")
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		dib, _, err := an.Dibujar(context.Background(), string(b))
		if err != nil || dib == nil {
			t.Errorf("%s: mermaid no dibuja: %v", e.Name(), err)
			continue
		}
		d, err := svg.Leer(dib.SVG, svg.TopesPorOmision)
		if err != nil {
			t.Errorf("%s: %v", e.Name(), err)
			continue
		}
		textos, trazados := contar(d)
		// Cada <text> o <tspan> con contenido da una figura de texto.
		esperados := strings.Count(dib.SVG, "</text>") + strings.Count(dib.SVG, "</tspan>") - strings.Count(dib.SVG, "></text>") - strings.Count(dib.SVG, "></tspan>")
		if textos < esperados-strings.Count(dib.SVG, "</tspan></text>") || trazados == 0 && e.Name() != "info.mmd" {
			t.Errorf("%s: %d textos (≈%d) y %d trazados", e.Name(), textos, esperados, trazados)
		}
		for _, a := range d.Avisos {
			if a != svg.AvisoFiltro && a != svg.AvisoGradiente {
				t.Errorf("%s: aviso %s", e.Name(), a)
			}
		}
		t.Logf("%s: %d textos, %d trazados, avisos %v", e.Name(), textos, trazados, d.Avisos)
	}
}

// Variables que se duplican en cada nivel no disparan el tiempo de lectura.
func TestVariablesExponenciales(t *testing.T) {
	var estilo strings.Builder
	for k := range 30 {
		estilo.WriteString("--v" + strings.Repeat("x", k) + ":var(--v" + strings.Repeat("x", k+1) + ") var(--v" + strings.Repeat("x", k+1) + ");")
	}
	fuente := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1" style="` + estilo.String() + `--v` + strings.Repeat("x", 30) + `:#000">` +
		strings.Repeat(`<rect width="1" height="1" fill="var(--v)"/>`, 50) + `</svg>`
	ini := time.Now()
	d, err := svg.Leer(fuente, svg.TopesPorOmision)
	if err != nil {
		t.Fatal(err)
	}
	if dur := time.Since(ini); dur > 2*time.Second {
		t.Errorf("lectura en %v", dur)
	}
	if !slices.Contains(d.Avisos, svg.AvisoColor) {
		t.Errorf("sin aviso: %v", d.Avisos)
	}
}
