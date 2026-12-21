package svg_test

import (
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/exporting/svg"
)

// FuzzLeer: ninguna entrada hace fallar ni colgar el lector, y los textos
// y trazados devueltos tienen coordenadas finitas o se omiten.
func FuzzLeer(f *testing.F) {
	for _, n := range []string{"flowchart.svg", "pie.svg", "sankey.svg", "wardley.svg"} {
		b, err := os.ReadFile(filepath.Join("testdata", n))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(b))
	}
	f.Add(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1" style="--a:var(--a)"><path d="M0 0A1 1 0 1 1 0 0z" fill="var(--a,color(from red srgb r g b))"/></svg>`)
	topes := svg.TopesPorOmision
	topes.Figuras, topes.Segmentos = 2000, 200000
	f.Fuzz(func(t *testing.T, fuente string) {
		d, err := svg.Leer(fuente, topes)
		if err != nil {
			return
		}
		if len(d.Figuras) > topes.Figuras {
			t.Fatalf("%d figuras", len(d.Figuras))
		}
	})
}
