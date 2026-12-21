package export_test

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
)

func escenaPrueba() diagrams.Escena {
	return diagrams.Escena{
		DocumentoID: "d", Revision: 1, Estado: diagrams.Vigente,
		Limites: diagrams.Rect{X: 0, Y: 0, Ancho: 400, Alto: 200},
		Elementos: []diagrams.Elemento{
			{ID: "tabla:a", Tipo: "tabla", Geometria: diagrams.Rect{X: 10, Y: 10, Ancho: 140, Alto: 60}, Etiqueta: "Ñandú (año) \\ <&>"},
			{ID: "columna:a.id", Tipo: "columna", Geometria: diagrams.Rect{X: 10, Y: 34, Ancho: 140, Alto: 24}, Etiqueta: "id: integer"},
			{ID: "tabla:b", Tipo: "tabla", Geometria: diagrams.Rect{X: 250, Y: 100, Ancho: 140, Alto: 60}, Etiqueta: "pedidos"},
		},
		Relaciones: []diagrams.Relacion{{ID: "relacion:1", Origen: "tabla:a", Destino: "tabla:b",
			Puntos: []diagrams.Punto{{X: 150, Y: 40}, {X: 200, Y: 40}, {X: 200, Y: 130}, {X: 250, Y: 130}}}},
	}
}

func laminaPrueba(t *testing.T) export.Lamina {
	t.Helper()
	return export.LaminaDeDibujo(export.DibujoDeEscena(escenaPrueba()), export.MargenImagen)
}

func TestPNGAlfaYProporciones(t *testing.T) {
	var b bytes.Buffer
	d, err := export.CodificarPNG(&b, laminaPrueba(t), 2)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(&b)
	if err != nil {
		t.Fatal(err)
	}
	if got := img.Bounds().Dx(); got != 832 || d.Ancho != 832 {
		t.Fatalf("ancho %d (dim %d), quiere 832", got, d.Ancho)
	}
	if got := img.Bounds().Dy(); got != 432 {
		t.Fatalf("alto %d, quiere 432", got)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Fatalf("la esquina debe ser transparente, alfa %d", a)
	}
	// Dentro de la tabla hay relleno opaco.
	if _, _, _, a := img.At(2*(8+80), 2*(8+14)).RGBA(); a == 0 {
		t.Fatal("el interior de la tabla debe pintarse")
	}
}

func TestJPEGFondoBlanco(t *testing.T) {
	var b bytes.Buffer
	if _, err := export.CodificarJPEG(&b, laminaPrueba(t), 2, 95); err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(&b)
	if err != nil {
		t.Fatal(err)
	}
	r, g, bl, _ := img.At(1, 1).RGBA()
	if r>>8 < 250 || g>>8 < 250 || bl>>8 < 250 {
		t.Fatalf("fondo no blanco: %d %d %d", r>>8, g>>8, bl>>8)
	}
}

func TestPNGDeterminista(t *testing.T) {
	var a, b bytes.Buffer
	_, _ = export.CodificarPNG(&a, laminaPrueba(t), 1)
	_, _ = export.CodificarPNG(&b, laminaPrueba(t), 1)
	if !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatal("PNG no determinista")
	}
}

func TestSVGBienFormadoConFuentes(t *testing.T) {
	var b bytes.Buffer
	if _, err := export.EscribirSVG(&b, laminaPrueba(t)); err != nil {
		t.Fatal(err)
	}
	s := b.String()
	for _, quiere := range []string{`viewBox="0 0 416 216"`, "@font-face", "font/ttf", "Inter", "<text", "&lt;&amp;&gt;", "Ñandú"} {
		if !strings.Contains(s, quiere) {
			t.Errorf("falta %q", quiere)
		}
	}
	dec := xml.NewDecoder(strings.NewReader(s))
	for {
		if _, err := dec.Token(); err != nil {
			if !errors.Is(err, io.EOF) {
				t.Fatalf("XML mal formado: %v", err)
			}
			break
		}
	}
	var c bytes.Buffer
	_, _ = export.EscribirSVG(&c, laminaPrueba(t))
	if s != c.String() {
		t.Fatal("SVG no determinista")
	}
}

func docPDF(t *testing.T, titulo string) []byte {
	t.Helper()
	l := laminaPrueba(t)
	var b bytes.Buffer
	if _, err := export.EscribirPDF(&b, export.DocumentoPDF{Titulo: titulo, PtPorUnidad: 0.75, Laminas: []export.Lamina{l}}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestPDFEstructuraYDeterminismo(t *testing.T) {
	a := docPDF(t, "Título (con) paréntesis \\ y ñ")
	s := string(a)
	for _, quiere := range []string{"%PDF-1.7", "/FontFile2", "/ToUnicode", "/Identity-H", "/CIDFontType2", "%%EOF", "/MediaBox"} {
		if !strings.Contains(s, quiere) {
			t.Errorf("falta %q", quiere)
		}
	}
	for _, no := range []string{"/CreationDate", "/ModDate", "/ID "} {
		if strings.Contains(s, no) {
			t.Errorf("no debe contener %q", no)
		}
	}
	if !bytes.Equal(a, docPDF(t, "Título (con) paréntesis \\ y ñ")) {
		t.Fatal("PDF no determinista")
	}
	// startxref apunta a la tabla xref.
	_, resto, _ := strings.Cut(s[strings.LastIndex(s, "startxref\n"):], "\n")
	var off int
	if _, err := fmtSscan(resto, &off); err != nil || !strings.HasPrefix(s[off:], "xref\n") {
		t.Fatalf("startxref inválido: %v", err)
	}
}

func fmtSscan(s string, off *int) (int, error) {
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			break
		}
		n = n*10 + int(c-'0')
	}
	*off = n
	return 1, nil
}

// Lector independiente: PyMuPDF (si está instalado) extrae el texto y
// rasteriza el PDF.
func TestPDFLectorIndependiente(t *testing.T) {
	py, err := exec.LookPath("python")
	if err != nil {
		t.Skip("sin python")
	}
	if err = exec.CommandContext(t.Context(), py, "-I", "-c", "import fitz").Run(); err != nil {
		t.Skip("sin PyMuPDF")
	}
	dir := t.TempDir()
	ruta := filepath.Join(dir, "a.pdf")
	titulo := "Título (con) paréntesis \\ y ñ"
	if err = os.WriteFile(ruta, docPDF(t, titulo), 0o600); err != nil {
		t.Fatal(err)
	}
	prog := `import sys
try:
 import pymupdf as fitz
except ImportError:
 import fitz
d=fitz.open(sys.argv[1])
print(d.page_count)
print(d.metadata.get("title"))
t=d[0].get_text()
print("OK" if "pedidos" in t and "id: integer" in t and "Ñandú (año)" in t else "TEXTO:"+t)
p=d[0].get_pixmap()
print(p.width,p.height)
`
	cmd := exec.CommandContext(t.Context(), py, "-I", "-X", "utf8", "-c", prog, ruta)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("lector: %v\n%s", err, out)
	}
	l := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(l) < 4 || strings.TrimSpace(l[0]) != "1" || strings.TrimSpace(l[1]) != titulo || strings.TrimSpace(l[2]) != "OK" {
		t.Fatalf("salida inesperada:\n%s", out)
	}
}

func TestFuenteRestringidaNoSeIncrusta(t *testing.T) {
	datos := make([]byte, 12+16+12)
	binary.BigEndian.PutUint16(datos[4:], 1)
	copy(datos[12:], "OS/2")
	binary.BigEndian.PutUint32(datos[12+8:], 28)
	binary.BigEndian.PutUint16(datos[28+8:], 0x0002)
	if err := export.PermiteIncrustar(datos); err == nil {
		t.Fatal("una fuente con fsType restringido no debe incrustarse")
	}
	binary.BigEndian.PutUint16(datos[28+8:], 0)
	if err := export.PermiteIncrustar(datos); err != nil {
		t.Fatalf("fsType 0: %v", err)
	}
}

func TestMemoriaPNGRechazaAntesDeDibujar(t *testing.T) {
	l := laminaPrueba(t)
	var b bytes.Buffer
	if _, err := export.CodificarPNG(&b, l, 5000); err == nil {
		t.Fatal("debe rechazar por tope")
	}
	if b.Len() != 0 {
		t.Fatal("no debe escribir nada")
	}
}
