package export_test

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"diagramas/internal/export"
)

// diferencia devuelve la fracción de píxeles que difieren según el umbral
// de R-007: un píxel coincide si alguno de sus vecinos inmediatos coincide;
// difiere si algún canal se separa más de 24/255. Se compara sobre fondo
// blanco.
func diferencia(a, b image.Image) float64 {
	r := a.Bounds()
	ia, ib := image.NewRGBA(r), image.NewRGBA(r)
	fondo := image.NewUniform(image.White)
	draw.Draw(ia, r, fondo, image.Point{}, draw.Src)
	draw.Draw(ib, r, fondo, image.Point{}, draw.Src)
	draw.Draw(ia, r, a, a.Bounds().Min, draw.Over)
	draw.Draw(ib, r, b, b.Bounds().Min, draw.Over)
	cerca := func(x1, y1, x2, y2 int) bool {
		p, q := ia.RGBAAt(x1, y1), ib.RGBAAt(x2, y2)
		d := func(u, v uint8) int {
			if u > v {
				return int(u - v)
			}
			return int(v - u)
		}
		return d(p.R, q.R) <= 24 && d(p.G, q.G) <= 24 && d(p.B, q.B) <= 24
	}
	var mal, total int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			total++
			ok := false
			for dy := -1; dy <= 1 && !ok; dy++ {
				for dx := -1; dx <= 1 && !ok; dx++ {
					xx, yy := x+dx, y+dy
					if xx < r.Min.X || yy < r.Min.Y || xx >= r.Max.X || yy >= r.Max.Y {
						continue
					}
					ok = cerca(x, y, xx, yy) || cerca(xx, yy, x, y)
				}
			}
			if !ok {
				mal++
			}
		}
	}
	return float64(mal) / float64(total)
}

const umbralDiferencia = 0.01

func TestCompararPNGConPDFLectorIndependiente(t *testing.T) {
	py, err := exec.LookPath("python")
	if err != nil || exec.CommandContext(t.Context(), py, "-I", "-c", "import fitz").Run() != nil {
		t.Skip("sin PyMuPDF")
	}
	dir := t.TempDir()
	if err = os.WriteFile(filepath.Join(dir, "a.pdf"), docPDF(t, "t"), 0o600); err != nil {
		t.Fatal(err)
	}
	prog := `import sys
try:
 import pymupdf as fitz
except ImportError:
 import fitz
d=fitz.open(sys.argv[1]); p=d[0]
z=832/p.rect.width
p.get_pixmap(matrix=fitz.Matrix(z,z)).save(sys.argv[2])
`
	out, err := exec.CommandContext(t.Context(), py, "-I", "-X", "utf8", "-c", prog, filepath.Join(dir, "a.pdf"), filepath.Join(dir, "a.png")).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	ref, err := os.ReadFile(filepath.Join(dir, "a.png"))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err = export.CodificarPNG(&b, laminaPrueba(t), 2); err != nil {
		t.Fatal(err)
	}
	a, _ := png.Decode(&b)
	r, err := png.Decode(bytes.NewReader(ref))
	if err != nil {
		t.Fatal(err)
	}
	if a.Bounds().Dx() != r.Bounds().Dx() || abs(a.Bounds().Dy()-r.Bounds().Dy()) > 1 {
		t.Fatalf("tamaños %v y %v", a.Bounds(), r.Bounds())
	}
	if os.Getenv("DIAGRAMAS_VOLCADO") != "" {
		_ = os.WriteFile(filepath.Join(os.Getenv("DIAGRAMAS_VOLCADO"), "pdf-ref.png"), ref, 0o600)
		var c bytes.Buffer
		_, _ = export.CodificarPNG(&c, laminaPrueba(t), 2)
		_ = os.WriteFile(filepath.Join(os.Getenv("DIAGRAMAS_VOLCADO"), "propio.png"), c.Bytes(), 0o600)
	}
	if f := diferencia(a, r); f > umbralDiferencia {
		t.Fatalf("difieren %.2f %% de los píxeles (máximo %.0f %%)", 100*f, 100*umbralDiferencia)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func TestCompararSVGConNavegador(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("sin node")
	}
	core, _ := filepath.Abs(filepath.Join("..", "..", "frontend", "node_modules", "playwright-core"))
	if _, err = os.Stat(core); err != nil {
		t.Skip("sin playwright-core")
	}
	dir := t.TempDir()
	var s bytes.Buffer
	if _, err = export.EscribirSVG(&s, laminaPrueba(t)); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, "a.svg")
	if err = os.WriteFile(ruta, s.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	script, _ := filepath.Abs(filepath.Join("testdata", "svg_captura.mjs"))
	out, err := exec.CommandContext(t.Context(), node, script, core, ruta, filepath.Join(dir, "a.png"), "416", "216").CombinedOutput()
	if err != nil {
		t.Skipf("Edge no disponible: %v\n%s", err, out)
	}
	ref, err := os.ReadFile(filepath.Join(dir, "a.png"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := png.Decode(bytes.NewReader(ref))
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if _, err := export.CodificarPNG(&b, laminaPrueba(t), 2); err != nil {
		t.Fatal(err)
	}
	a, _ := png.Decode(&b)
	if d := os.Getenv("DIAGRAMAS_VOLCADO"); d != "" {
		_ = os.WriteFile(filepath.Join(d, "edge.png"), ref, 0o600)
	}
	if f := diferencia(a, r); f > umbralDiferencia {
		t.Fatalf("difieren %.2f %% de los píxeles frente a Edge", 100*f)
	}
}
