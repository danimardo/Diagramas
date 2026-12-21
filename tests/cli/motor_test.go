package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/projects"
)

// carpetaDeEntrada copia dos documentos de referencia a una carpeta propia.
func carpetaDeEntrada(t *testing.T, nombre string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), nombre)
	for _, r := range []string{corpus("dbml", "paridad.dbml"), corpus("mermaid", "flujo.mmd"), corpus("bpmn", "pedido.bpmn")} {
		datos, err := os.ReadFile(r)
		if err != nil {
			t.Fatal(err)
		}
		escribir(t, filepath.Join(dir, filepath.Base(r)), string(datos))
	}
	return dir
}

// RF-032 (011 T011 y 012 T011): --combine con el motor real escribe un
// consolidado por formato.
func TestCombineConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	in := carpetaDeEntrada(t, "proyecto")
	out := filepath.Join(t.TempDir(), "out")
	s := correr(t, exe, p, nil, "export", in, "--out", out, "--combine", "--format", "pdf,html,markdown", "--json")
	inf := informe(t, s)
	if s.codigo != 0 || len(inf.Resultados) != 3 {
		t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
	}
	for _, r := range inf.Resultados {
		if r.Estado != "completo" || r.Entrada != "proyecto" {
			t.Fatalf("%+v", r)
		}
	}
	if b := leer(t, filepath.Join(out, "proyecto.pdf")); !strings.HasPrefix(b, "%PDF-") {
		t.Fatalf("PDF: %.20q", b)
	}
	if b := leer(t, filepath.Join(out, "proyecto.html")); !strings.Contains(strings.ToLower(b), "<html") {
		t.Fatalf("HTML: %.80q", b)
	}
	if b := leer(t, filepath.Join(out, "proyecto.md")); !strings.Contains(b, "#") {
		t.Fatalf("Markdown: %.80q", b)
	}
	// Un formato que no es de consolidado se rechaza antes de leer.
	if s = correr(t, exe, p, nil, "export", in, "--out", filepath.Join(t.TempDir(), "x"), "--combine", "--format", "png"); s.codigo != 2 {
		t.Fatalf("png con --combine: %d", s.codigo)
	}
}

// El Markdown individual escribe sus imágenes junto al destino.
func TestMarkdownIndividualEscribeSusImagenes(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	out := filepath.Join(t.TempDir(), "out")
	s := correr(t, exe, p, nil, "export", corpus("dbml", "paridad.dbml"), "--out", out, "--format", "markdown", "--json")
	if s.codigo != 0 {
		t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
	}
	md := leer(t, filepath.Join(out, "paridad.md"))
	var pngs int
	_ = filepath.WalkDir(out, func(r string, d os.DirEntry, _ error) error {
		if !d.IsDir() && strings.HasSuffix(r, ".png") {
			pngs++
		}
		return nil
	})
	if !strings.Contains(md, ".png") || pngs == 0 {
		t.Fatalf("sin imágenes auxiliares (%d): %.200s", pngs, md)
	}
}

// RF-047 y RF-087 con el binario: el perfil de la carpeta de entrada excluye
// documentos, fija formato y tema, y pedir la fuente excluida es un conflicto.
func TestPerfilConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	in := carpetaDeEntrada(t, "proyecto")
	escribir(t, filepath.Join(in, "perfiles", "equipo.json"),
		`{"formato":"diagramas.perfil","version":1,"nombre":"equipo","exclusiones":{"documentos":["pedido.bpmn"]},"salida":{"formatos":["svg"],"tema":"oscuro"}}`)
	out := filepath.Join(t.TempDir(), "out")
	s := correr(t, exe, p, nil, "export", in, "--out", out, "--profile", "equipo", "--json")
	inf := informe(t, s)
	if s.codigo != 0 || len(inf.Resultados) != 3 {
		t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
	}
	for _, r := range inf.Resultados {
		excluido := r.Entrada == "pedido.bpmn"
		if excluido && (r.Estado != "omitido" || r.Motivo != "CLI-PERFIL-EXCLUIDO") || !excluido && (r.Estado != "completo" || r.Formato != "svg") {
			t.Fatalf("%+v", r)
		}
	}
	if _, err := os.Stat(filepath.Join(out, "pedido.svg")); err == nil {
		t.Fatal("se exportó un documento que el perfil excluye")
	}
	s = correr(t, exe, p, nil, "export", in, "--out", filepath.Join(t.TempDir(), "o2"), "--profile", "equipo", "--include-source", "--json")
	if s.codigo != 1 || strings.Contains(s.stdout, "Table") {
		t.Fatalf("conflicto de fuente: %d %s", s.codigo, s.stdout)
	}
}

// CA-047 (012 T016): dos perfiles de usuario distintos y las mismas entradas
// producen salidas idénticas byte a byte, y una variable de entorno con el
// nombre de una propiedad no influye.
func TestReproducibilidadEntrePerfiles(t *testing.T) {
	exe := construir(t, "")
	in := carpetaDeEntrada(t, "proyecto")
	formatos := "svg,png,pdf,jpeg,webp,html,markdown"
	salidas := [2]string{filepath.Join(t.TempDir(), "a"), filepath.Join(t.TempDir(), "b")}
	for i, out := range salidas {
		extra := []string{}
		if i == 1 {
			extra = []string{"THEME=oscuro", "DPI=300", "DIAGRAMAS_TEMA=oscuro"}
		}
		s := correr(t, exe, nuevoPerfil(t), extra, "export", in, "--out", out, "--format", formatos, "--json")
		if s.codigo != 0 {
			t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
		}
	}
	n := 0
	_ = filepath.WalkDir(salidas[0], func(r string, d os.DirEntry, _ error) error {
		if d.IsDir() || strings.HasPrefix(d.Name(), ".diagramas-export") {
			return nil // el manifiesto incremental lleva la hora de la ejecución
		}
		rel, _ := filepath.Rel(salidas[0], r)
		a, _ := os.ReadFile(r)
		b, err := os.ReadFile(filepath.Join(salidas[1], rel))
		if err != nil || !bytes.Equal(a, b) {
			t.Errorf("%s difiere entre perfiles (%v)", rel, err)
		}
		n++
		return nil
	})
	if n < 20 {
		t.Fatalf("pocas salidas comparadas: %d", n)
	}
}

// 012 · decisión del 21-12-2026: DIAGRAMAS_NODE solo vale en desarrollo y
// pruebas. La CLI publicada (-tags produccion) la ignora y exige el Node
// incluido junto al ejecutable; sin él, los motores no abren.
func TestVariableNodeIgnoradaEnProduccion(t *testing.T) {
	p := nuevoPerfil(t)
	entrada := corpus("dbml", "paridad.dbml")
	desarrollo := construirCon(t, "", "")
	if s := correr(t, desarrollo, p, nil, "export", entrada, "--out", filepath.Join(t.TempDir(), "d"), "--format", "svg", "--json"); s.codigo != 0 {
		t.Fatalf("desarrollo con DIAGRAMAS_NODE: %d %s %s", s.codigo, s.stdout, s.stderr)
	}
	produccion := construirCon(t, "", "produccion")
	out := filepath.Join(t.TempDir(), "p")
	s := correr(t, produccion, p, nil, "export", entrada, "--out", out, "--format", "svg", "--json")
	if s.codigo != 1 || informe(t, s).Resultados[0].Estado != "fallido" {
		t.Fatalf("producción debía ignorar DIAGRAMAS_NODE: %d %s %s", s.codigo, s.stdout, s.stderr)
	}
	if _, err := os.Stat(filepath.Join(out, "paridad.svg")); err == nil {
		t.Fatal("producción escribió una salida con un Node elegido por el entorno")
	}
}

// RF-119 · 012 (internal/projects ya no arrastra database/sql): un proyecto
// empaquetado se exporta y uno hostil falla con su motivo sin extraerse.
func TestProyectoEmpaquetadoConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	dir := t.TempDir()
	paquete := filepath.Join(dir, "ventas.diagramas")
	if err := projects.Empaquetar(filepath.Join("..", "fixtures", "proyectos", "ventas"), paquete, projects.TopesIniciales()); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "out")
	s := correr(t, exe, p, nil, "export", paquete, "--out", out, "--format", "svg", "--json")
	inf := informe(t, s)
	if s.codigo != 0 || len(inf.Resultados) != 1 || inf.Resultados[0].Estado != "completo" || !strings.Contains(leer(t, filepath.Join(out, "modelos", "ventas.svg")), "<svg") {
		t.Fatalf("%d %s %s", s.codigo, s.stdout, s.stderr)
	}
	// Una carpeta de proyecto también.
	s = correr(t, exe, p, nil, "export", filepath.Join("..", "fixtures", "proyectos", "ventas"), "--out", filepath.Join(dir, "o2"), "--format", "svg", "--recursive", "--json")
	if s.codigo != 0 {
		t.Fatalf("carpeta: %d %s %s", s.codigo, s.stdout, s.stderr)
	}
	hostil := filepath.Join("..", "fixtures", "proyectos", "hostiles", "ruta-relativa-fuera.diagramas")
	s = correr(t, exe, p, nil, "export", hostil, "--out", filepath.Join(dir, "o3"), "--format", "svg", "--json")
	inf = informe(t, s)
	if s.codigo != 1 || inf.Resultados[0].Estado != "fallido" || inf.Resultados[0].Motivo == "" {
		t.Fatalf("hostil: %d %s", s.codigo, s.stdout)
	}
}
