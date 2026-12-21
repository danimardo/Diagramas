package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/exporting"
)

func entornoExport(d *dobleExportador) Entorno {
	return Entorno{Exportador: d, Ahora: func() time.Time { return time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC) }}
}

func informe(t *testing.T, salida string) InformeLote {
	t.Helper()
	var inf InformeLote
	if err := json.Unmarshal([]byte(salida), &inf); err != nil {
		t.Fatalf("la salida estándar no es el informe JSON: %v\n%s", err, salida)
	}
	return inf
}

func contar(inf InformeLote) map[string]int {
	m := map[string]int{}
	for _, r := range inf.Resultados {
		m[r.Estado]++
	}
	return m
}

func listar(t *testing.T, dir string) []string {
	t.Helper()
	var r []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, _ error) error {
		if !d.IsDir() && d.Name() != ArchivoManifiesto {
			rel, _ := filepath.Rel(dir, p)
			r = append(r, filepath.ToSlash(rel))
		}
		return nil
	})
	return r
}

// CA-024 · EV-024: 100 entradas y seis errores independientes dan 94 éxitos
// y seis fallos identificados; con --fail-fast se detiene tras el primero.
func TestLoteContinuaPorDefectoYFailFast(t *testing.T) {
	dir := t.TempDir()
	docs := crearDocumentos(filepath.Join(dir, "in"), 100)
	d := nuevoDoble()
	d.fallar = map[string]error{}
	malos := []int{7, 20, 33, 50, 71, 99}
	for _, i := range malos {
		d.fallar[filepath.Base(docs[i])+"|svg"] = errMotor
	}
	out := filepath.Join(dir, "out")
	c, o, e := ejecutar(t, entornoExport(d), "export", filepath.Join(dir, "in"), "--out", out, "--format", "svg", "--json")
	if c != 1 {
		t.Fatalf("código %d, quiero 1; stderr %q", c, e)
	}
	inf := informe(t, o)
	if n := contar(inf); n["completo"] != 94 || n["fallido"] != 6 || len(inf.Resultados) != 100 {
		t.Fatalf("estados %v", n)
	}
	fallidos := map[string]bool{}
	for _, r := range inf.Resultados {
		if r.Estado == "fallido" {
			fallidos[r.Entrada] = true
			if r.Motivo == "" {
				t.Errorf("%s: fallo sin motivo", r.Entrada)
			}
		}
	}
	for _, i := range malos {
		if !fallidos[filepath.Base(docs[i])] {
			t.Errorf("no se identificó %s", docs[i])
		}
	}
	if got := len(listar(t, out)); got != 94 {
		t.Fatalf("%d archivos escritos, quiero 94", got)
	}

	// --fail-fast: tras el primer fallo (el 7.º) el resto no se procesa.
	out2 := filepath.Join(dir, "out2")
	c, o, _ = ejecutar(t, entornoExport(d), "export", filepath.Join(dir, "in"), "--out", out2, "--format", "svg", "--json", "--fail-fast")
	inf = informe(t, o)
	if c != 1 || contar(inf)["fallido"] != 1 || contar(inf)["completo"] != 7 || contar(inf)["omitido"] != 92 {
		t.Fatalf("fail-fast: código %d, estados %v", c, contar(inf))
	}
	for _, r := range inf.Resultados {
		if r.Estado == "omitido" && r.Motivo != exporting.MotivoDetenido {
			t.Fatalf("motivo del omitido: %q", r.Motivo)
		}
	}
}

// CA-029 · EV-029: un fallo de PDF deja PNG y SVG válidos y tres resultados.
func TestMultiformatoConFalloDePDF(t *testing.T) {
	dir := t.TempDir()
	docs := crearDocumentos(filepath.Join(dir, "in"), 1)
	d := nuevoDoble()
	d.fallar = map[string]error{"d000.dbml|pdf": errMotor}
	d.escribirAntes = true
	out := filepath.Join(dir, "out")
	c, o, _ := ejecutar(t, entornoExport(d), "export", docs[0], "--out", out, "--format", "png,svg,pdf", "--json")
	inf := informe(t, o)
	if c != 1 || len(inf.Resultados) != 3 {
		t.Fatalf("código %d, %d resultados", c, len(inf.Resultados))
	}
	estados := map[string]string{}
	for _, r := range inf.Resultados {
		estados[r.Formato] = r.Estado
	}
	if estados["png"] != "completo" || estados["svg"] != "completo" || estados["pdf"] != "fallido" {
		t.Fatalf("%v", estados)
	}
	// Sin restos del PDF: ni destino ni temporal (escritura en temporal y
	// renombrado).
	if got := listar(t, out); len(got) != 2 || got[0] != "d000.png" || got[1] != "d000.svg" {
		t.Fatalf("archivos %v", got)
	}
}

func TestInformeJSONEnUTCYSalidaEstandarSoloResultados(t *testing.T) {
	dir := t.TempDir()
	docs := crearDocumentos(filepath.Join(dir, "in"), 1)
	env := entornoExport(nuevoDoble())
	env.Ahora = func() time.Time { return time.Date(2026, 12, 21, 13, 0, 0, 0, time.FixedZone("CET", 3600)) }
	c, o, e := ejecutar(t, env, "export", docs[0], "--out", filepath.Join(dir, "out"), "--json", "--verbose")
	if c != 0 {
		t.Fatalf("%d %q", c, e)
	}
	inf := informe(t, o)
	if inf.Version != 1 || inf.Inicio != "2026-12-21T12:00:00Z" || !strings.HasSuffix(inf.Fin, "Z") || inf.Codigo != 0 {
		t.Fatalf("%+v", inf)
	}
	if strings.TrimSpace(o)[0] != '{' || strings.Count(strings.TrimSpace(o), "\n\n") > 0 && !json.Valid([]byte(o)) {
		t.Fatalf("la salida estándar lleva algo más que el informe: %q", o)
	}
	if !strings.Contains(e, "d000.dbml") {
		t.Fatalf("--verbose debe escribir diagnóstico en la salida de errores: %q", e)
	}
	// Sin --json: resumen legible.
	c, o, _ = ejecutar(t, env, "export", docs[0], "--out", filepath.Join(dir, "out2"))
	if c != 0 || !strings.Contains(o, "1 completo") {
		t.Fatalf("resumen: %d %q", c, o)
	}
}

// CA-025 · EV-025: destino existente.
func TestPoliticasDeDestinoExistente(t *testing.T) {
	dir := t.TempDir()
	docs := crearDocumentos(filepath.Join(dir, "in"), 1)
	out := filepath.Join(dir, "out")
	previo := escribir(t, filepath.Join(out, "d000.svg"), "PREVIO")
	leer := func(r string) string { b, _ := os.ReadFile(r); return string(b) }
	env := entornoExport(nuevoDoble())

	// Por defecto: error y se conserva.
	c, o, _ := ejecutar(t, env, "export", docs[0], "--out", out, "--format", "svg", "--json")
	inf := informe(t, o)
	if c != 1 || inf.Resultados[0].Estado != "fallido" || inf.Resultados[0].Motivo != exporting.MotivoExistente || leer(previo) != "PREVIO" {
		t.Fatalf("por defecto: %d %+v %q", c, inf.Resultados, leer(previo))
	}
	// --skip-existing: omitido sin error.
	c, o, _ = ejecutar(t, env, "export", docs[0], "--out", out, "--format", "svg", "--json", "--skip-existing")
	inf = informe(t, o)
	if c != 0 || inf.Resultados[0].Estado != "omitido" || leer(previo) != "PREVIO" {
		t.Fatalf("skip: %d %+v", c, inf.Resultados)
	}
	// --rename: otra salida con sufijo.
	c, o, _ = ejecutar(t, env, "export", docs[0], "--out", out, "--format", "svg", "--json", "--rename")
	inf = informe(t, o)
	if c != 0 || inf.Resultados[0].Destino != "d000_1.svg" || leer(previo) != "PREVIO" || !strings.HasPrefix(leer(filepath.Join(out, "d000_1.svg")), "svg|") {
		t.Fatalf("rename: %d %+v", c, inf.Resultados)
	}
	// --overwrite: sustituye.
	c, _, _ = ejecutar(t, env, "export", docs[0], "--out", out, "--format", "svg", "--overwrite")
	if c != 0 || !strings.HasPrefix(leer(previo), "svg|") {
		t.Fatalf("overwrite: %d %q", c, leer(previo))
	}
	// Un fallo al sobrescribir conserva el destino previo.
	escribir(t, previo, "PREVIO")
	d := nuevoDoble()
	d.fallar = map[string]error{"d000.dbml|svg": errMotor}
	d.escribirAntes = true
	c, _, _ = ejecutar(t, entornoExport(d), "export", docs[0], "--out", out, "--format", "svg", "--overwrite")
	if c != 1 || leer(previo) != "PREVIO" {
		t.Fatalf("fallo al sobrescribir: %d %q", c, leer(previo))
	}
	if got := listar(t, out); len(got) != 2 {
		t.Fatalf("restos: %v", got)
	}
}

// RF-ACL-072 y RF-118: estados distintos y códigos 1, 3 y 0.
func TestEstadosYCodigosDeSalida(t *testing.T) {
	dir := t.TempDir()
	crearDocumentos(filepath.Join(dir, "in"), 4)
	d := nuevoDoble()
	d.fallar = map[string]error{"d001.dbml|svg": errMotor}
	d.parcial = map[string]bool{"d002.dbml|svg": true}
	d.decision = map[string]bool{"d003.dbml|svg": true}
	d.perdidas = map[string][]string{"d003.dbml|svg": {"nota"}}
	env := entornoExport(d)
	args := func(extra ...string) []string {
		return append([]string{"export", filepath.Join(dir, "in"), "--out", filepath.Join(dir, "out"+strings.Join(extra, "")), "--format", "svg", "--json"}, extra...)
	}
	c, o, _ := ejecutar(t, env, args("--allow-partial")...)
	inf := informe(t, o)
	if c != 1 || contar(inf)["incompleto"] != 1 || contar(inf)["requiere-decision"] != 1 || contar(inf)["fallido"] != 1 || inf.Codigo != 1 {
		t.Fatalf("%d %v", c, contar(inf))
	}
	for _, r := range inf.Resultados {
		if r.Estado == "requiere-decision" && (len(r.Perdidas) != 1 || r.Perdidas[0] != "nota") {
			t.Fatalf("pérdidas: %+v", r)
		}
	}
	// Sin el fallido y sin el parcial: solo requiere decisión → 3.
	d.fallar, d.parcial = nil, nil
	c, o, _ = ejecutar(t, env, args("--overwrite")...)
	if c != 3 || informe(t, o).Codigo != 3 {
		t.Fatalf("solo decisión: %d", c)
	}
	// Sin decisión → 0.
	d.decision = nil
	if c, _, _ = ejecutar(t, env, args("--overwrite")...); c != 0 {
		t.Fatalf("limpio: %d", c)
	}
	// --strict convierte lo incompleto en fallido y conserva el destino.
	d.parcial = map[string]bool{"d002.dbml|svg": true}
	c, o, _ = ejecutar(t, env, args("--strict")...)
	if c != 1 || contar(informe(t, o))["fallido"] != 1 {
		t.Fatalf("strict: %d", c)
	}
	if _, err := os.Stat(filepath.Join(dir, "out--strict", "d002.svg")); err == nil {
		t.Fatal("--strict escribió la salida incompleta")
	}
	// Con una advertencia de legibilidad también.
	d.parcial, d.ilegible = nil, map[string]bool{"d001.dbml|svg": true}
	if c, _, _ = ejecutar(t, env, args("--strict", "--overwrite")...); c != 1 {
		t.Fatalf("strict e ilegible: %d", c)
	}
}

// RF-025 por defecto ya cubierto; aquí: nada se escribe con --dry-run y los
// parámetros inválidos no leen entradas.
func TestDryRunNoEscribeYNoLeeConParametrosInvalidos(t *testing.T) {
	dir := t.TempDir()
	docs := crearDocumentos(filepath.Join(dir, "in"), 2)
	d := nuevoDoble()
	out := filepath.Join(dir, "out")
	c, o, _ := ejecutar(t, entornoExport(d), "export", filepath.Join(dir, "in"), "--out", out, "--dry-run", "--json")
	inf := informe(t, o)
	if c != 0 || len(inf.Resultados) != 2 || len(d.llamadas) != 0 {
		t.Fatalf("dry-run: %d %+v llamadas %v", c, inf.Resultados, d.llamadas)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("--dry-run creó la carpeta de salida")
	}
	if inf.Resultados[0].Destino != "d000.svg" {
		t.Fatalf("destino previsto %q", inf.Resultados[0].Destino)
	}
	// Parámetros inválidos (código 2): no se llama al motor ni se crea nada.
	c, _, _ = ejecutar(t, entornoExport(d), "export", docs[0], "--out", out, "--strict", "--allow-partial")
	if c != 2 || len(d.llamadas) != 0 {
		t.Fatalf("%d %v", c, d.llamadas)
	}
	if _, err := os.Stat(out); err == nil {
		t.Fatal("se creó la salida con parámetros inválidos")
	}
}

// RF-119 y CA-119: SQL y Draw.io como entrada fallan con un motivo que remite
// al escritorio; una extensión desconocida, también, sin interacción.
func TestEntradasSQLYDrawioFallan(t *testing.T) {
	dir := t.TempDir()
	sql := escribir(t, filepath.Join(dir, "in", "esquema.sql"), "create table t(id int);")
	dio := escribir(t, filepath.Join(dir, "in", "d.drawio"), "<mxfile/>")
	raro := escribir(t, filepath.Join(dir, "in", "x.xyz"), "?")
	ok := crearDocumentos(filepath.Join(dir, "in"), 1)
	c, o, _ := ejecutar(t, entornoExport(nuevoDoble()), "export", sql, dio, raro, ok[0], "--out", filepath.Join(dir, "out"), "--format", "svg,png", "--json")
	inf := informe(t, o)
	if c != 1 {
		t.Fatalf("código %d", c)
	}
	n := 0
	for _, r := range inf.Resultados {
		switch filepath.Ext(r.Entrada) {
		case ".sql", ".drawio":
			n++
			if r.Estado != "fallido" || r.Motivo != MotivoSoloEscritorio {
				t.Errorf("%s: %+v", r.Entrada, r)
			}
		case ".xyz":
			if r.Estado != "fallido" || r.Motivo != MotivoEntradaNoAdmitida {
				t.Errorf("%s: %+v", r.Entrada, r)
			}
		case ".dbml":
			if r.Estado != "completo" {
				t.Errorf("%s: %+v", r.Entrada, r)
			}
		}
	}
	if n != 4 {
		t.Fatalf("%d resultados de SQL/Draw.io, quiero 4 (2 entradas × 2 formatos)", n)
	}
}

// RF-023: un recurso vinculado fuera de las raíces no se lee; --allow-read lo
// autoriza.
func TestRecursoFueraDeRaizNoSeLee(t *testing.T) {
	dir := t.TempDir()
	docs := crearDocumentos(filepath.Join(dir, "in"), 1)
	logo := escribir(t, filepath.Join(dir, "recursos", "logo.txt"), "LOGO")
	d := nuevoDoble()
	d.recursos = map[string][]string{"d000.dbml": {logo}}
	out := filepath.Join(dir, "out")
	c, o, _ := ejecutar(t, entornoExport(d), "export", docs[0], "--out", out, "--format", "svg", "--json")
	inf := informe(t, o)
	if c != 1 || inf.Resultados[0].Estado != "fallido" || inf.Resultados[0].Motivo != CodigoLecturaDenegada {
		t.Fatalf("%d %+v", c, inf.Resultados)
	}
	if strings.Contains(o, dir) && strings.Contains(o, "logo.txt") {
		t.Fatalf("el informe revela la ruta del recurso: %s", o)
	}
	c, _, _ = ejecutar(t, entornoExport(d), "export", docs[0], "--out", out, "--format", "svg", "--allow-read", filepath.Dir(logo))
	if c != 0 {
		t.Fatalf("--allow-read: %d", c)
	}
	if b, _ := os.ReadFile(filepath.Join(out, "d000.svg")); !strings.Contains(string(b), "LOGO") {
		t.Fatalf("el recurso no llegó al motor: %q", b)
	}
}

// Cancelación (R-006): lo ya completo se conserva y el código es 1.
func TestCancelacionConservaLoCompleto(t *testing.T) {
	dir := t.TempDir()
	crearDocumentos(filepath.Join(dir, "in"), 5)
	ctx, cancelar := context.WithCancel(context.Background())
	d := nuevoDoble()
	d.tras = func(clave string) {
		if strings.HasPrefix(clave, "d001") {
			cancelar()
		}
	}
	var o, e strings.Builder
	env := entornoExport(d)
	env.Stdout, env.Stderr, env.Version = &o, &e, "1"
	c := Ejecutar(ctx, []string{"export", filepath.Join(dir, "in"), "--out", filepath.Join(dir, "out"), "--format", "svg", "--json"}, env)
	inf := informe(t, o.String())
	if c != 1 || contar(inf)["completo"] < 1 || contar(inf)["fallido"] < 1 {
		t.Fatalf("%d %v", c, contar(inf))
	}
	for _, r := range inf.Resultados[2:] {
		if r.Motivo != exporting.MotivoCancelado {
			t.Fatalf("tras cancelar: %+v", r)
		}
	}
}

// Un perfil que no se puede aplicar no se ignora en silencio: ignorarlo
// podría incluir lo que excluye (RF-087).
func TestPerfilSinFuenteFallaCerrado(t *testing.T) {
	dir := t.TempDir()
	docs := crearDocumentos(filepath.Join(dir, "in"), 1)
	d := nuevoDoble()
	c, _, e := ejecutar(t, entornoExport(d), "export", docs[0], "--out", filepath.Join(dir, "out"), "--profile", "equipo")
	if c != 1 || len(d.llamadas) != 0 || !strings.Contains(e, "--profile") {
		t.Fatalf("%d %q %v", c, e, d.llamadas)
	}
	if _, err := os.Stat(filepath.Join(dir, "out")); err == nil {
		t.Fatal("se creó la salida")
	}
}
