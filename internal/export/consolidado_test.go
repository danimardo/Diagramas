package export_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
	"diagramas/internal/exporting"
)

const fuenteSecreta = "SECRETO-DE-LA-FUENTE"

type proveedorPrueba struct {
	fallan map[string]bool
	escena diagrams.Escena
	vistas int
}

func (p *proveedorPrueba) Contenido(_ context.Context, d export.Documento) (export.Contenido, error) {
	p.vistas++
	if p.fallan[d.ID] {
		return export.Contenido{Codigo: "DBML-SINTAXIS"}, nil
	}
	e := p.escena
	return export.Contenido{Escena: &e, Fuente: fuenteSecreta}, nil
}

func documentos(n int) []export.Documento {
	var ds []export.Documento
	for i := range n {
		carpeta := []string{"", "modelo/", "procesos/"}[i%3]
		ds = append(ds, export.Documento{ID: fmt.Sprintf("d%02d", i), Ruta: fmt.Sprintf("%sdoc%02d.dbml", carpeta, i),
			Nombre: fmt.Sprintf("Documento %02d", i), Descripcion: "Descripción del documento con ñ y <etiquetas> & más", Tipo: "dbml"})
	}
	return ds
}

func generar(t *testing.T, p export.Proveedor, ds []export.Documento, formato string, op export.Opciones) (exporting.Informe, []byte, map[string][]byte) {
	t.Helper()
	aux := map[string][]byte{}
	op.Auxiliar = func(ruta string, datos []byte) error { aux[ruta] = datos; return nil }
	g := export.NuevoGenerador(p, ds, map[string]export.Consolidado{"c": {Titulo: "Integración", Descripcion: "Todos los diagramas", Autor: "Equipo", Fecha: "2026-12-21", Documentos: ds}}, op)
	var b bytes.Buffer
	inf, err := g.Generar(t.Context(), exporting.Entrada{Documento: "c", Formato: formato, Destino: "salida/consolidado." + formato}, &b)
	if err != nil {
		t.Fatal(err)
	}
	return inf, b.Bytes(), aux
}

// Escenario 1 · CA-032: HTML sin red, índice correcto y sin fuente.
func TestConsolidadoHTMLAutonomoSinFuente(t *testing.T) {
	p := &proveedorPrueba{escena: escenaPrueba()}
	inf, html, _ := generar(t, p, documentos(25), "html", export.Opciones{})
	s := string(html)
	if inf.Incompleto {
		t.Fatalf("no debe ser incompleto: %+v", inf)
	}
	if strings.Contains(s, fuenteSecreta) {
		t.Fatal("la fuente no se incluye sin --include-source")
	}
	for _, m := range regexp.MustCompile(`(?:src|href|url\()=?["(]?(https?:|//|file:)[^"')>]*`).FindAllString(s, -1) {
		t.Errorf("recurso externo: %s", m)
	}
	enlaces := regexp.MustCompile(`href="#(d-\d+)"`).FindAllStringSubmatch(s, -1)
	if len(enlaces) != 25 {
		t.Fatalf("enlaces del índice %d, quiere 25", len(enlaces))
	}
	for _, m := range enlaces {
		if !strings.Contains(s, `id="`+m[1]+`"`) {
			t.Errorf("el enlace %s no tiene destino", m[1])
		}
	}
	if n := strings.Count(s, "<svg "); n != 25 {
		t.Errorf("gráficos %d, quiere 25", n)
	}
	if !strings.Contains(s, "Descripción del documento con ñ y &lt;etiquetas&gt; &amp; más") {
		t.Error("la descripción debe escaparse")
	}
	if !strings.Contains(s, "Content-Security-Policy") || !strings.Contains(s, "@font-face") {
		t.Error("faltan la política de contenido o las fuentes incrustadas")
	}
	_, con, _ := generar(t, p, documentos(2), "html", export.Opciones{IncluirFuente: true})
	if !strings.Contains(string(con), fuenteSecreta) {
		t.Error("con --include-source la fuente debe aparecer")
	}
}

// Escenario 2 · CA-033 y CA-INFORME-01: 47 gráficos y 3 secciones de error.
func TestConsolidadoConErroresYEstados(t *testing.T) {
	p := &proveedorPrueba{escena: escenaPrueba(), fallan: map[string]bool{"d03": true, "d17": true, "d40": true}}
	ds := documentos(50)
	inf, html, _ := generar(t, p, ds, "html", export.Opciones{})
	s := string(html)
	if n := strings.Count(s, "<svg "); n != 47 {
		t.Errorf("gráficos %d, quiere 47", n)
	}
	if n := strings.Count(s, `class="error"`); n != 3 {
		t.Errorf("secciones de error %d, quiere 3", n)
	}
	if !inf.Incompleto || len(inf.Omisiones) != 3 {
		t.Fatalf("informe %+v", inf)
	}
	if !strings.Contains(s, "DBML-SINTAXIS") {
		t.Error("la sección de error lleva el código del diagnóstico")
	}
	// Estados de RF-118 con el caso de uso de T026.
	dir := t.TempDir()
	raiz, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer raiz.Close()
	g := export.NuevoGenerador(p, ds, map[string]export.Consolidado{"c": {Titulo: "x", Documentos: ds}}, export.Opciones{})
	en := []exporting.Entrada{{Documento: "c", Formato: "html", Destino: "c.html"}}
	rs, err := exporting.Ejecutar(t.Context(), raiz, en, g.Generar, exporting.Opciones{})
	if err != nil || rs[0].Estado != exporting.Fallido || rs[0].Motivo != exporting.MotivoIncompleto {
		t.Fatalf("sin permiso parcial: %+v %v", rs, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "c.html")); !strings.Contains(string(b), `class="error"`) {
		t.Error("RF-033: el documento con secciones de error se escribe")
	}
	if err := os.WriteFile(filepath.Join(dir, "c.html"), []byte("anterior"), 0o600); err != nil {
		t.Fatal(err)
	}
	rs, _ = exporting.Ejecutar(t.Context(), raiz, en, g.Generar, exporting.Opciones{Estricto: true})
	if b, _ := os.ReadFile(filepath.Join(dir, "c.html")); rs[0].Estado != exporting.Fallido || string(b) != "anterior" {
		t.Fatalf("--strict conserva el destino: %+v %q", rs, b)
	}
	rs, _ = exporting.Ejecutar(t.Context(), raiz, en, g.Generar, exporting.Opciones{PermitirParcial: true})
	if rs[0].Estado != exporting.Incompleto || len(rs[0].Omisiones) != 3 {
		t.Fatalf("--allow-partial: %+v", rs)
	}
}

func TestConsolidadoMarkdownConCarpetaDeImagenes(t *testing.T) {
	p := &proveedorPrueba{escena: escenaPrueba(), fallan: map[string]bool{"d01": true}}
	inf, md, aux := generar(t, p, documentos(4), "md", export.Opciones{})
	s := string(md)
	if !strings.HasPrefix(s, "# Integración\n") || !strings.Contains(s, "](#d-1)") {
		t.Fatalf("estructura:\n%s", s)
	}
	if len(aux) != 3 || !inf.Incompleto {
		t.Fatalf("imágenes %d (quiere 3), informe %+v", len(aux), inf)
	}
	for ruta, datos := range aux {
		if !strings.HasPrefix(ruta, "salida/consolidado-imagenes/") || !bytes.HasPrefix(datos, []byte("\x89PNG")) {
			t.Errorf("imagen %s", ruta)
		}
		if !strings.Contains(s, "![") || !strings.Contains(s, "(consolidado-imagenes/") {
			t.Error("faltan las referencias a las imágenes")
		}
	}
	if strings.Contains(s, fuenteSecreta) {
		t.Error("sin fuente")
	}
}

// Escenario 6 · CA-042: claro por defecto y el original intacto.
func TestTemaClaroPorDefectoYEscenaIntacta(t *testing.T) {
	e := escenaPrueba()
	antes := escenaPrueba()
	p := &proveedorPrueba{escena: e}
	_, html, _ := generar(t, p, documentos(1), "html", export.Opciones{})
	if !bytes.Contains(html, []byte("#1d1e22")) || bytes.Contains(html, []byte("#1a1d21")) {
		t.Error("el consolidado usa el tema claro")
	}
	oscuro, err := export.TemaPorNombre("oscuro")
	if err != nil {
		t.Fatal(err)
	}
	_, html, _ = generar(t, p, documentos(1), "html", export.Opciones{Tema: &oscuro})
	if !bytes.Contains(html, []byte("#1a1d21")) {
		t.Error("tema oscuro")
	}
	if !reflect.DeepEqual(e, antes) {
		t.Error("exportar no debe modificar la escena")
	}
	if _, err := export.TemaPorNombre("personalizado"); err == nil {
		t.Error("el tema personalizado no tiene definición en esta versión")
	}
}

func pyMuPDF(t *testing.T) string {
	t.Helper()
	py, err := exec.LookPath("python")
	if err != nil || exec.CommandContext(t.Context(), py, "-I", "-c", "import fitz").Run() != nil {
		t.Skip("sin PyMuPDF")
	}
	return py
}

func leerPDF(t *testing.T, pdf []byte) []string {
	t.Helper()
	py := pyMuPDF(t)
	ruta := filepath.Join(t.TempDir(), "c.pdf")
	if err := os.WriteFile(ruta, pdf, 0o600); err != nil {
		t.Fatal(err)
	}
	prog := `import sys
try:
 import pymupdf as fitz
except ImportError:
 import fitz
d=fitz.open(sys.argv[1])
print(d.page_count)
print(sum(len(p.get_links()) for p in d))
print(round(d[0].rect.width),round(d[0].rect.height))
for p in d:
 print("PAGINA|"+p.get_text().replace("\n","|"))
`
	out, err := exec.CommandContext(t.Context(), py, "-I", "-X", "utf8", "-c", prog, ruta).Output()
	if err != nil {
		t.Fatalf("lector: %v", err)
	}
	return strings.Split(strings.ReplaceAll(strings.TrimSpace(string(out)), "\r\n", "\n"), "\n")
}

// El PDF consolidado: portada, índice enlazado, páginas numeradas y una
// sección de error por gráfico fallido; el texto se puede buscar.
func TestConsolidadoPDFLegibleConLectorIndependiente(t *testing.T) {
	pyMuPDF(t)
	p := &proveedorPrueba{escena: escenaPrueba(), fallan: map[string]bool{"d02": true}}
	ds := documentos(6)
	inf, pdf, _ := generar(t, p, ds, "pdf", export.Opciones{})
	if !inf.Incompleto || len(inf.Omisiones) != 1 {
		t.Fatalf("informe %+v", inf)
	}
	l := leerPDF(t, pdf)
	if l[2] != "595 842" {
		t.Errorf("tamaño de la portada %s, quiere A4 vertical", l[2])
	}
	var paginas int
	_, _ = fmt.Sscan(l[0], &paginas)
	// portada + índice + 6 portadillas de documento + 5 gráficos.
	if paginas < 13 {
		t.Fatalf("páginas %d", paginas)
	}
	var enlaces int
	_, _ = fmt.Sscan(l[1], &enlaces)
	if enlaces < 6 {
		t.Errorf("enlaces internos %d, quiere al menos 6", enlaces)
	}
	todo := strings.Join(l[3:], "\n")
	for _, quiere := range []string{"Integración", "Todos los diagramas", "Documento 00", "Documento 05", "DBML-SINTAXIS", "1 / " + strconv.Itoa(paginas), strconv.Itoa(paginas) + " / " + strconv.Itoa(paginas)} {
		if !strings.Contains(todo, quiere) {
			t.Errorf("el PDF no contiene %q", quiere)
		}
	}
	if strings.Contains(todo, fuenteSecreta) {
		t.Error("sin fuente")
	}
}

func TestPDFIndividualMosaicoConMarcas(t *testing.T) {
	pyMuPDF(t)
	e := escenaPrueba()
	e.Limites = diagrams.Rect{Ancho: 2400, Alto: 600}
	e.Elementos[2].Geometria.X = 2200
	e.Relaciones[0].Puntos = []diagrams.Punto{{X: 150, Y: 40}, {X: 2200, Y: 130}}
	p := &proveedorPrueba{escena: e}
	op := export.OpcionesPorOmision()
	op.Modo = export.ModoMosaico
	g := export.NuevoGenerador(p, documentos(1), nil, export.Opciones{Pagina: op})
	var b bytes.Buffer
	if _, err := g.Generar(t.Context(), exporting.Entrada{Documento: "d00", Formato: "pdf", Destino: "x.pdf"}, &b); err != nil {
		t.Fatal(err)
	}
	plan, err := export.Paginar(e, op)
	if err != nil {
		t.Fatal(err)
	}
	l := leerPDF(t, b.Bytes())
	if l[0] != strconv.Itoa(len(plan.Paginas)) || len(plan.Marcas) == 0 {
		t.Fatalf("páginas %s, plan %d, marcas %d", l[0], len(plan.Paginas), len(plan.Marcas))
	}
	if !strings.Contains(strings.Join(l[3:], "\n"), "»") {
		t.Error("las marcas de continuidad deben verse en el texto de la página")
	}
}

// PAR-023 (001): al paginar en mosaico no se pierde ninguna etiqueta.
func TestPDFMosaicoConservaLasEtiquetas(t *testing.T) {
	pyMuPDF(t)
	e := escenaPrueba()
	e.Limites = diagrams.Rect{Ancho: 2400, Alto: 1800}
	e.Elementos[2].Geometria.X, e.Elementos[2].Geometria.Y = 2200, 1700
	e.Relaciones[0].Puntos = []diagrams.Punto{{X: 150, Y: 40}, {X: 2200, Y: 1730}}
	op := export.OpcionesPorOmision()
	op.Modo = export.ModoMosaico
	g := export.NuevoGenerador(&proveedorPrueba{escena: e}, documentos(1), nil, export.Opciones{Pagina: op})
	var b bytes.Buffer
	if _, err := g.Generar(t.Context(), exporting.Entrada{Documento: "d00", Formato: "pdf", Destino: "x.pdf"}, &b); err != nil {
		t.Fatal(err)
	}
	l := leerPDF(t, b.Bytes())
	if paginas, err := strconv.Atoi(l[0]); err != nil || paginas < 2 {
		t.Fatalf("páginas %s: el caso debe paginar", l[0])
	}
	texto := strings.Join(l[3:], "\n")
	for _, el := range e.Elementos {
		if !strings.Contains(texto, el.Etiqueta) {
			t.Errorf("falta %q en el PDF paginado", el.Etiqueta)
		}
	}
}

func TestIndividualesPNGJPEGWebPSVG(t *testing.T) {
	p := &proveedorPrueba{escena: escenaPrueba()}
	g := export.NuevoGenerador(p, documentos(1), nil, export.Opciones{})
	firmas := map[string]string{"png": "\x89PNG", "jpeg": "\xff\xd8", "webp": "RIFF", "svg": "<?xml"}
	for f, firma := range firmas {
		var b bytes.Buffer
		if _, err := g.Generar(t.Context(), exporting.Entrada{Documento: "d00", Formato: f, Destino: "x." + f}, &b); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if !strings.HasPrefix(b.String(), firma) {
			t.Errorf("%s: cabecera %q", f, b.Bytes()[:8])
		}
	}
	if _, err := g.Generar(t.Context(), exporting.Entrada{Documento: "d00", Formato: "bmp", Destino: "x.bmp"}, &bytes.Buffer{}); err == nil {
		t.Error("formato desconocido")
	}
}

func TestMermaidReutilizaSuSVGEnLaSalidaSVG(t *testing.T) {
	const nativo = `<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20" viewBox="0 0 40 20"><rect width="40" height="20" fill="#ff0000"/></svg>`
	pr := proveedorFunc(func(context.Context, export.Documento) (export.Contenido, error) {
		return export.Contenido{SVG: nativo}, nil
	})
	g := export.NuevoGenerador(pr, documentos(1), nil, export.Opciones{})
	var b bytes.Buffer
	if _, err := g.Generar(t.Context(), exporting.Entrada{Documento: "d00", Formato: "svg", Destino: "x.svg"}, &b); err != nil || b.String() != nativo {
		t.Fatalf("salida SVG de Mermaid: %v %q", err, b.String())
	}
	b.Reset()
	if _, err := g.Generar(t.Context(), exporting.Entrada{Documento: "d00", Formato: "png", Destino: "x.png"}, &b); err != nil || !strings.HasPrefix(b.String(), "\x89PNG") {
		t.Fatalf("PNG desde el SVG de Mermaid: %v", err)
	}
}

type proveedorFunc func(context.Context, export.Documento) (export.Contenido, error)

func (f proveedorFunc) Contenido(c context.Context, d export.Documento) (export.Contenido, error) {
	return f(c, d)
}
