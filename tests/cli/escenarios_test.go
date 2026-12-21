package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// 012 T016 · escenarios 1 a 7 de la guía de validación, con el binario real y
// el motor real (Node empaquetado), en un perfil limpio (APPDATA y
// LOCALAPPDATA propios) y sin sesión gráfica. Los mismos casos ya se prueban en
// proceso con un doble del motor (internal/cli); aquí se repiten con
// diagramas-cli.exe de extremo a extremo.

const dbmlValido = "Table %s { id int }\n"

// unirCarpetas crea una unión de directorios (no exige administrador).
func unirCarpetas(t *testing.T, enlace, destino string) {
	t.Helper()
	out, err := exec.CommandContext(context.Background(), "cmd", "/c", "mklink", "/J", enlace, destino).CombinedOutput()
	if err != nil {
		t.Skipf("no se pudo crear la unión: %v %s", err, out)
	}
}

func estadosDe(inf []string) map[string]int {
	m := map[string]int{}
	for _, e := range inf {
		m[e]++
	}
	return m
}

// archivosEn lista los archivos (no carpetas) de dir, en barras normales.
func archivosEn(t *testing.T, dir string) []string {
	t.Helper()
	var r []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, _ error) error {
		if !d.IsDir() && d.Name() != ".diagramas-export.json" {
			rel, _ := filepath.Rel(dir, p)
			r = append(r, filepath.ToSlash(rel))
		}
		return nil
	})
	slices.Sort(r)
	return r
}

// Escenario 1 · CA-023: un enlace a otra carpeta no se sigue; ni se lee ni se
// modifica el destino, tanto en la entrada como en la salida.
func TestEscenario1LecturaFueraDeRaizConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	base := t.TempDir()
	escribir(t, filepath.Join(base, "in", "a.dbml"), fmt.Sprintf(dbmlValido, "a"))
	escribir(t, filepath.Join(base, "in", "sub", "b.dbml"), fmt.Sprintf(dbmlValido, "b"))
	escribir(t, filepath.Join(base, "fuera", "z.dbml"), fmt.Sprintf(dbmlValido, "z"))
	previo := escribir(t, filepath.Join(base, "fuera", "b.svg"), "ORIGINAL")
	unirCarpetas(t, filepath.Join(base, "in", "enlace"), filepath.Join(base, "fuera"))
	if err := os.MkdirAll(filepath.Join(base, "out"), 0o750); err != nil {
		t.Fatal(err)
	}
	unirCarpetas(t, filepath.Join(base, "out", "sub"), filepath.Join(base, "fuera"))

	s := correr(t, exe, p, nil, "export", filepath.Join(base, "in"), "--out", filepath.Join(base, "out"), "--recursive", "--format", "svg", "--json")
	inf := informe(t, s)
	por := map[string]string{}
	motivo := map[string]string{}
	for _, r := range inf.Resultados {
		por[r.Entrada] = r.Estado
		motivo[r.Entrada] = r.Motivo
	}
	// Entrada: el enlace se informa y no se recorre.
	if por["in/enlace"] != "omitido" || motivo["in/enlace"] != "CLI-ENLACE-NO-SEGUIDO" {
		t.Fatalf("el enlace de entrada debía omitirse: %v %v", por, motivo)
	}
	for entrada := range por {
		if strings.Contains(entrada, "z.dbml") || strings.Contains(entrada, "enlace/") {
			t.Fatalf("se leyó a través del enlace: %s", entrada)
		}
	}
	if por["a.dbml"] != "completo" {
		t.Fatalf("a.dbml: %v", por)
	}
	// Salida: escribir a través del enlace se rechaza y no se toca el destino.
	if por["sub/b.dbml"] != "fallido" || motivo["sub/b.dbml"] != "EXP-ESCRITURA" || s.codigo != 1 {
		t.Fatalf("sub/b.dbml: %v %v código %d", por, motivo, s.codigo)
	}
	if leer(t, previo) != "ORIGINAL" {
		t.Fatal("se modificó el destino de un enlace")
	}
	if got := archivosEn(t, filepath.Join(base, "fuera")); !slices.Equal(got, []string{"b.svg", "z.dbml"}) {
		t.Fatalf("la carpeta de fuera cambió: %v", got)
	}
}

// Escenario 2 · CA-024: 100 entradas y 6 errores; después --fail-fast.
func TestEscenario2LoteConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	dir := t.TempDir()
	malos := []int{7, 20, 33, 50, 71, 99}
	for i := range 100 {
		contenido := fmt.Sprintf(dbmlValido, fmt.Sprintf("t%03d", i))
		if slices.Contains(malos, i) {
			contenido = "Table roto {{{ sin cerrar"
		}
		escribir(t, filepath.Join(dir, "in", fmt.Sprintf("d%03d.dbml", i)), contenido)
	}
	out := filepath.Join(dir, "out")
	s := correr(t, exe, p, nil, "export", filepath.Join(dir, "in"), "--out", out, "--format", "svg", "--json")
	inf := informe(t, s)
	var estados []string
	fallidos := map[string]string{}
	for _, r := range inf.Resultados {
		estados = append(estados, r.Estado)
		if r.Estado == "fallido" {
			fallidos[r.Entrada] = r.Motivo
		}
	}
	if n := estadosDe(estados); s.codigo != 1 || n["completo"] != 94 || n["fallido"] != 6 || len(inf.Resultados) != 100 {
		t.Fatalf("código %d, estados %v", s.codigo, n)
	}
	for _, i := range malos {
		if fallidos[fmt.Sprintf("d%03d.dbml", i)] == "" {
			t.Errorf("el fallo de d%03d.dbml no está identificado con su motivo: %v", i, fallidos)
		}
	}
	if got := len(archivosEn(t, out)); got != 94 {
		t.Fatalf("%d archivos escritos, quiero 94", got)
	}

	// --fail-fast: tras el primer fallo (el índice 7) el resto no se procesa.
	out2 := filepath.Join(dir, "out2")
	s = correr(t, exe, p, nil, "export", filepath.Join(dir, "in"), "--out", out2, "--format", "svg", "--json", "--fail-fast")
	inf = informe(t, s)
	estados = nil
	for _, r := range inf.Resultados {
		estados = append(estados, r.Estado)
	}
	if n := estadosDe(estados); s.codigo != 1 || n["fallido"] != 1 || n["completo"] != 7 || n["omitido"] != 92 {
		t.Fatalf("fail-fast: código %d, estados %v", s.codigo, n)
	}
	if got := len(archivosEn(t, out2)); got != 7 {
		t.Fatalf("fail-fast escribió %d archivos, quiero 7", got)
	}
}

// Escenario 3 · CA-025: destinos existentes, un fallo al sobrescribir y
// políticas simultáneas.
func TestEscenario3DestinosConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	dir := t.TempDir()
	doc := escribir(t, filepath.Join(dir, "in", "d.dbml"), fmt.Sprintf(dbmlValido, "d"))
	out := filepath.Join(dir, "out")
	previo := escribir(t, filepath.Join(out, "d.svg"), "PREVIO")
	args := func(extra ...string) []string {
		return append([]string{"export", doc, "--out", out, "--format", "svg", "--json"}, extra...)
	}

	// Por defecto: error y se conserva.
	s := correr(t, exe, p, nil, args()...)
	if r := informe(t, s).Resultados[0]; s.codigo != 1 || r.Estado != "fallido" || leer(t, previo) != "PREVIO" {
		t.Fatalf("por defecto: %d %+v", s.codigo, r)
	}
	// --skip-existing: omitido sin error.
	s = correr(t, exe, p, nil, args("--skip-existing")...)
	if r := informe(t, s).Resultados[0]; s.codigo != 0 || r.Estado != "omitido" || leer(t, previo) != "PREVIO" {
		t.Fatalf("skip: %d %+v", s.codigo, r)
	}
	// --rename: otra salida con sufijo.
	s = correr(t, exe, p, nil, args("--rename")...)
	if r := informe(t, s).Resultados[0]; s.codigo != 0 || r.Destino != "d_1.svg" || leer(t, previo) != "PREVIO" || !strings.Contains(leer(t, filepath.Join(out, "d_1.svg")), "<svg") {
		t.Fatalf("rename: %d %+v", s.codigo, r)
	}
	// Políticas simultáneas: uso incorrecto (2) sin escribir.
	for _, par := range [][]string{{"--overwrite", "--skip-existing"}, {"--overwrite", "--rename"}, {"--skip-existing", "--rename"}} {
		if s = correr(t, exe, p, nil, args(par...)...); s.codigo != 2 {
			t.Fatalf("%v: código %d, quiero 2", par, s.codigo)
		}
	}
	if leer(t, previo) != "PREVIO" {
		t.Fatal("una política inválida modificó el destino")
	}
	// Fallo al sobrescribir: el destino es de solo lectura, así que no se
	// puede sustituir. Se conserva el contenido y no quedan temporales.
	if err := os.Chmod(previo, 0o400); err != nil {
		t.Fatal(err)
	}
	antes := archivosEn(t, out)
	s = correr(t, exe, p, nil, args("--overwrite")...)
	r := informe(t, s).Resultados[0]
	if s.codigo != 1 || r.Estado != "fallido" || leer(t, previo) != "PREVIO" {
		t.Fatalf("fallo al sobrescribir: %d %+v %q", s.codigo, r, leer(t, previo))
	}
	if got := archivosEn(t, out); !slices.Equal(got, antes) {
		t.Fatalf("restos tras el fallo: %v frente a %v", got, antes)
	}
	// Con el destino editable, --overwrite sustituye.
	if err := os.Chmod(previo, 0o600); err != nil {
		t.Fatal(err)
	}
	if s = correr(t, exe, p, nil, args("--overwrite")...); s.codigo != 0 || !strings.Contains(leer(t, previo), "<svg") {
		t.Fatalf("overwrite: %d %q", s.codigo, leer(t, previo))
	}
}

// Escenario 4 · CA-026 y CA-027: incremental y salida ajena.
func TestEscenario4IncrementalYAjenoConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	dir := t.TempDir()
	in := filepath.Join(dir, "in")
	for _, n := range []string{"a", "b", "c"} {
		escribir(t, filepath.Join(in, n+".dbml"), fmt.Sprintf(dbmlValido, n))
	}
	out := filepath.Join(dir, "out")
	ejecutar := func(extra ...string) (int, map[string]string) {
		s := correr(t, exe, p, nil, append([]string{"export", in, "--out", out, "--format", "svg", "--json", "--update"}, extra...)...)
		m := map[string]string{}
		for _, r := range informe(t, s).Resultados {
			m[r.Entrada] = r.Estado
		}
		return s.codigo, m
	}
	if c, m := ejecutar(); c != 0 || m["a.dbml"] != "completo" || len(m) != 3 {
		t.Fatalf("primera: %d %v", c, m)
	}
	// Sin cambios: todo omitido.
	if c, m := ejecutar(); c != 0 || m["a.dbml"] != "omitido" || m["b.dbml"] != "omitido" || m["c.dbml"] != "omitido" {
		t.Fatalf("sin cambios: %d %v", c, m)
	}
	// Cambia la fuente de c: solo se regenera c.
	escribir(t, filepath.Join(in, "c.dbml"), "Table otra { id int }\n")
	if c, m := ejecutar(); c != 0 || m["c.dbml"] != "completo" || m["a.dbml"] != "omitido" || m["b.dbml"] != "omitido" {
		t.Fatalf("fuente: %d %v", c, m)
	}
	// Cambia la configuración: se regenera todo.
	if c, m := ejecutar("--theme", "oscuro"); c != 0 || m["a.dbml"] != "completo" || m["b.dbml"] != "completo" || m["c.dbml"] != "completo" {
		t.Fatalf("configuración: %d %v", c, m)
	}
	// Una salida borrada se regenera sin conflicto.
	_ = os.Remove(filepath.Join(out, "b.svg"))
	if c, m := ejecutar("--theme", "oscuro"); c != 0 || m["b.dbml"] != "completo" || m["a.dbml"] != "omitido" {
		t.Fatalf("borrada: %d %v", c, m)
	}
	// Un SVG editado a mano y una fuente cambiada: conflicto que se conserva.
	svg := filepath.Join(out, "a.svg")
	escribir(t, svg, "EDITADO A MANO")
	escribir(t, filepath.Join(in, "a.dbml"), "Table nueva { id int }\n")
	if c, m := ejecutar("--theme", "oscuro"); c != 1 || m["a.dbml"] != "conflicto" || leer(t, svg) != "EDITADO A MANO" {
		t.Fatalf("conflicto: %d %v %q", c, m, leer(t, svg))
	}
	// --on-conflict rename: otra salida, y la editada se conserva.
	if c, m := ejecutar("--theme", "oscuro", "--on-conflict", "rename"); c != 0 || m["a.dbml"] != "completo" || leer(t, svg) != "EDITADO A MANO" {
		t.Fatalf("rename: %d %v", c, m)
	}
	if !strings.Contains(leer(t, filepath.Join(out, "a_1.svg")), "<svg") {
		t.Fatal("falta la salida renombrada")
	}
	// Un manifiesto dañado no da procedencia: nada se sobrescribe.
	escribir(t, filepath.Join(out, ".diagramas-export.json"), "{ no es json")
	escribir(t, filepath.Join(in, "b.dbml"), "Table b2 { id int }\n")
	antes := leer(t, filepath.Join(out, "b.svg"))
	if c, m := ejecutar("--theme", "oscuro"); c != 1 || m["b.dbml"] != "conflicto" || leer(t, filepath.Join(out, "b.svg")) != antes {
		t.Fatalf("manifiesto dañado: %d %v", c, m)
	}
}

// Escenario 5 · CA-028: carpetas homónimas, un borrador excluido, la
// profundidad y un enlace que no se sigue.
func TestEscenario5RecorridoConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	base := t.TempDir()
	raiz := filepath.Join(base, "docs")
	for _, r := range []string{"a.dbml", "clientes/modelo.dbml", "ventas/modelo.dbml", "borrador/oculto.dbml", "ventas/borrador-1.dbml", "ventas/2024/viejo/profundo.dbml"} {
		escribir(t, filepath.Join(raiz, filepath.FromSlash(r)), fmt.Sprintf(dbmlValido, "x"))
	}
	escribir(t, filepath.Join(raiz, "notas.txt"), "no es un diagrama")
	escribir(t, filepath.Join(base, "fuera", "secreto.dbml"), fmt.Sprintf(dbmlValido, "s"))
	unirCarpetas(t, filepath.Join(raiz, "hacia-fuera"), filepath.Join(base, "fuera"))
	unirCarpetas(t, filepath.Join(raiz, "hacia-arriba"), base)

	ejecutar := func(extra ...string) (int, []string) {
		out := filepath.Join(t.TempDir(), "out")
		s := correr(t, exe, p, nil, append([]string{"export", raiz, "--out", out, "--format", "svg", "--json"}, extra...)...)
		informe(t, s)
		return s.codigo, archivosEn(t, out)
	}
	// Sin --recursive, solo la propia carpeta.
	if c, got := ejecutar(); c != 0 || !slices.Equal(got, []string{"a.svg"}) {
		t.Fatalf("sin recursión: %d %v", c, got)
	}
	// Recursivo, sin borradores y sin seguir enlaces.
	quiere := []string{"a.svg", "clientes/modelo.svg", "ventas/2024/viejo/profundo.svg", "ventas/modelo.svg"}
	if c, got := ejecutar("--recursive", "--exclude", "borrador*"); c != 0 || !slices.Equal(got, quiere) {
		t.Fatalf("recursivo: %d %v", c, got)
	}
	// Una rama excluida entera no se recorre.
	if c, got := ejecutar("--recursive", "--exclude", "borrador*", "--exclude", "ventas"); c != 0 || !slices.Equal(got, []string{"a.svg", "clientes/modelo.svg"}) {
		t.Fatalf("rama excluida: %d %v", c, got)
	}
	// --max-depth 1: una carpeta por debajo.
	if _, got := ejecutar("--recursive", "--exclude", "borrador*", "--max-depth", "1"); slices.Contains(got, "ventas/2024/viejo/profundo.svg") || !slices.Contains(got, "ventas/modelo.svg") {
		t.Fatalf("--max-depth 1: %v", got)
	}
	// Sin excluir, los borradores sí salen; los enlaces nunca.
	if _, got := ejecutar("--recursive"); !slices.Contains(got, "borrador/oculto.svg") || slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "secreto") || strings.Contains(s, "hacia-") }) {
		t.Fatalf("sin excluir: %v", got)
	}
}

// Escenario 6 · CA-029: un fallo de PDF deja PNG y SVG válidos y tres
// resultados. El fallo se provoca con una carpeta en el destino del PDF, que
// no se puede sustituir.
func TestEscenario6MultiformatoConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	dir := t.TempDir()
	doc := escribir(t, filepath.Join(dir, "in", "d.dbml"), fmt.Sprintf(dbmlValido, "d"))
	out := filepath.Join(dir, "out")
	if err := os.MkdirAll(filepath.Join(out, "d.pdf"), 0o750); err != nil {
		t.Fatal(err)
	}
	escribir(t, filepath.Join(out, "d.pdf", "dentro.txt"), "no tocar")
	s := correr(t, exe, p, nil, "export", doc, "--out", out, "--format", "png,svg,pdf", "--overwrite", "--json")
	inf := informe(t, s)
	estados := map[string]string{}
	for _, r := range inf.Resultados {
		estados[r.Formato] = r.Estado
	}
	if s.codigo != 1 || len(inf.Resultados) != 3 || estados["png"] != "completo" || estados["svg"] != "completo" || estados["pdf"] != "fallido" {
		t.Fatalf("código %d, %v", s.codigo, estados)
	}
	if !strings.HasPrefix(leer(t, filepath.Join(out, "d.png")), "\x89PNG") || !strings.Contains(leer(t, filepath.Join(out, "d.svg")), "<svg") {
		t.Fatal("el PNG o el SVG no son válidos")
	}
	if got := archivosEn(t, out); !slices.Equal(got, []string{"d.pdf/dentro.txt", "d.png", "d.svg"}) {
		t.Fatalf("restos del PDF fallido: %v", got)
	}
	if leer(t, filepath.Join(out, "d.pdf", "dentro.txt")) != "no tocar" {
		t.Fatal("se modificó lo que había en el destino del PDF")
	}
}

// Escenario 7 · CA-030 y CA-031: tres modelo.dbml con --flatten.
func TestEscenario7NombresYColisionesConElBinario(t *testing.T) {
	exe := construir(t, "")
	p := nuevoPerfil(t)
	dir := t.TempDir()
	for _, c := range []string{"clientes", "pedidos", "stock"} {
		escribir(t, filepath.Join(dir, "proy", c, "modelo.dbml"), fmt.Sprintf(dbmlValido, c))
	}
	hash := func(rel string) string {
		s := sha256.Sum256([]byte(rel))
		return hex.EncodeToString(s[:])[:8]
	}
	casos := map[string][]string{
		"number": {"modelo_001.svg", "modelo_002.svg", "modelo_003.svg"},
		"folder": {"clientes_modelo.svg", "pedidos_modelo.svg", "stock_modelo.svg"},
		"hash": {
			"modelo_" + hash("clientes/modelo.dbml") + ".svg",
			"modelo_" + hash("pedidos/modelo.dbml") + ".svg",
			"modelo_" + hash("stock/modelo.dbml") + ".svg",
		},
	}
	for estrategia, quiere := range casos {
		slices.Sort(quiere)
		var primera []string
		// Dos ejecuciones dan los mismos nombres (deterministas).
		for range 2 {
			out := filepath.Join(t.TempDir(), "out")
			s := correr(t, exe, p, nil, "export", filepath.Join(dir, "proy"), "--out", out, "--recursive", "--flatten", "--collision", estrategia, "--format", "svg", "--json")
			informe(t, s)
			got := archivosEn(t, out)
			if s.codigo != 0 || !slices.Equal(got, quiere) {
				t.Fatalf("%s: código %d, %v, quiero %v (stderr %s)", estrategia, s.codigo, got, quiere, s.stderr)
			}
			if primera != nil && !slices.Equal(primera, got) {
				t.Fatalf("%s no es determinista: %v frente a %v", estrategia, primera, got)
			}
			primera = got
		}
	}
	// Por defecto la colisión es un error y ningún destino se comparte.
	out := filepath.Join(t.TempDir(), "out")
	s := correr(t, exe, p, nil, "export", filepath.Join(dir, "proy"), "--out", out, "--recursive", "--flatten", "--format", "svg", "--json")
	inf := informe(t, s)
	destinos := map[string]bool{}
	for _, r := range inf.Resultados {
		if r.Estado == "completo" {
			if destinos[strings.ToLower(r.Destino)] {
				t.Fatalf("destino compartido: %s", r.Destino)
			}
			destinos[strings.ToLower(r.Destino)] = true
		}
	}
	if s.codigo == 0 || len(destinos) != 0 {
		t.Fatalf("la colisión por defecto debía fallar sin escribir: código %d, %v", s.codigo, inf.Resultados)
	}
	if got := archivosEn(t, out); len(got) != 0 {
		t.Fatalf("se escribió algo pese a la colisión: %v", got)
	}
}
