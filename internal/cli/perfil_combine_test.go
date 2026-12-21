package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func escribirPerfil(t *testing.T, raiz, nombre, json string) {
	t.Helper()
	d := filepath.Join(raiz, "perfiles")
	if err := os.MkdirAll(d, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, nombre+".json"), []byte(json), 0o600); err != nil {
		t.Fatal(err)
	}
}

const perfilBase = `{"formato":"diagramas.perfil","version":1,"nombre":"equipo","exclusiones":{"documentos":["d001.dbml"]},"salida":{"formatos":["pdf"],"tema":"oscuro"}}`

// RF-047 y RF-087: el perfil aporta formatos y tema, excluye documentos y
// la línea de órdenes gana en lo ordinario.
func TestPerfilAportaFormatoTemaYExclusiones(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	crearDocumentos(in, 2)
	escribirPerfil(t, in, "equipo", perfilBase)
	d := nuevoDoble()
	c, o, e := ejecutar(t, entornoExport(d), "export", in, "--out", filepath.Join(dir, "out"), "--profile", "equipo", "--json")
	inf := informe(t, o)
	if c != 0 || len(inf.Resultados) != 2 {
		t.Fatalf("%d %s %s", c, o, e)
	}
	var omitido, completo int
	for _, r := range inf.Resultados {
		switch {
		case r.Estado == "omitido" && r.Motivo == MotivoPerfilExcluido:
			omitido++
		case r.Estado == "completo" && r.Formato == "pdf":
			completo++
		}
	}
	if omitido != 1 || completo != 1 {
		t.Fatalf("%s", o)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "out", "d000.pdf"))
	if !strings.Contains(string(b), "|oscuro|") {
		t.Fatalf("el tema del perfil no llegó al motor: %q", b)
	}
	// La línea de órdenes tiene prioridad sobre el perfil.
	d = nuevoDoble()
	c, _, _ = ejecutar(t, entornoExport(d), "export", in, "--out", filepath.Join(dir, "out2"), "--profile", "equipo", "--theme", "claro", "--json")
	b, _ = os.ReadFile(filepath.Join(dir, "out2", "d000.pdf"))
	if c != 0 || !strings.Contains(string(b), "|claro|") {
		t.Fatalf("%d %q", c, b)
	}
}

// RF-087 / CA-PERFIL-01: pedir la fuente que el perfil excluye es un conflicto
// que no revela contenido; un perfil ausente o ilegible falla cerrado.
func TestPerfilConflictoAusenteEIlegible(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	crearDocumentos(in, 1)
	escribirPerfil(t, in, "equipo", perfilBase)
	d := nuevoDoble()
	c, o, _ := ejecutar(t, entornoExport(d), "export", in, "--out", filepath.Join(dir, "o1"), "--profile", "equipo", "--include-source", "--json")
	if c != 1 || len(d.llamadas) != 0 || informe(t, o).Resultados[0].Motivo != MotivoPerfilConflicto {
		t.Fatalf("%d %s %v", c, o, d.llamadas)
	}
	c, o, _ = ejecutar(t, entornoExport(d), "export", in, "--out", filepath.Join(dir, "o2"), "--profile", "otro", "--json")
	if c != 1 || len(d.llamadas) != 0 || informe(t, o).Resultados[0].Motivo != MotivoPerfilNoEncontrado {
		t.Fatalf("ausente: %d %s", c, o)
	}
	escribirPerfil(t, in, "roto", `{"formato":"x"`)
	c, o, _ = ejecutar(t, entornoExport(d), "export", in, "--out", filepath.Join(dir, "o3"), "--profile", "roto", "--json")
	if c != 1 || len(d.llamadas) != 0 {
		t.Fatalf("ilegible: %d %s", c, o)
	}
	if c, _, _ = ejecutar(t, entornoExport(d), "export", in, "--out", filepath.Join(dir, "o4"), "--profile", "../x", "--json"); c != 1 || len(d.llamadas) != 0 {
		t.Fatalf("nombre con ruta: %d", c)
	}
}

// RF-032: --combine produce un solo consolidado por carpeta y formato.
func TestCombineProduceUnConsolidado(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "proyecto")
	crearDocumentos(in, 3)
	d := nuevoDoble()
	c, o, e := ejecutar(t, entornoExport(d), "export", in, "--out", filepath.Join(dir, "out"), "--combine", "--format", "pdf,html", "--json")
	inf := informe(t, o)
	if c != 0 || len(inf.Resultados) != 2 || len(d.llamadas) != 2 {
		t.Fatalf("%d %s %s %v", c, o, e, d.llamadas)
	}
	for _, r := range inf.Resultados {
		if r.Entrada != "proyecto" || r.Estado != "completo" {
			t.Fatalf("%+v", r)
		}
	}
	for _, f := range []string{"proyecto.pdf", "proyecto.html"} {
		if _, err := os.Stat(filepath.Join(dir, "out", f)); err != nil {
			t.Fatal(err)
		}
	}
	// Sin --format, el consolidado es PDF.
	c, o, _ = ejecutar(t, entornoExport(nuevoDoble()), "export", in, "--out", filepath.Join(dir, "out2"), "--combine", "--json")
	if r := informe(t, o).Resultados; c != 0 || len(r) != 1 || r[0].Formato != "pdf" {
		t.Fatalf("%d %s", c, o)
	}
	// Un formato sin consolidado es un error de parámetros.
	if c, _, _ = ejecutar(t, entornoExport(nuevoDoble()), "export", in, "--out", filepath.Join(dir, "out3"), "--combine", "--format", "png"); c != 2 {
		t.Fatalf("png con --combine: %d", c)
	}
	if c, _, _ = ejecutar(t, entornoExport(nuevoDoble()), "export", in, "--out", filepath.Join(dir, "out4"), "--width", "100", "--dpi", "96"); c != 2 {
		t.Fatalf("width y dpi: %d", c)
	}
}
