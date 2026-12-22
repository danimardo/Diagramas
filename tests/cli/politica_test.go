package cli

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func firmarPolitica(t *testing.T, priv ed25519.PrivateKey, dir, emitida, minima string) string {
	t.Helper()
	datos := []byte(fmt.Sprintf(`{"formato":1,"emitida":%q,"min_version":%q}`, emitida, minima))
	ruta := filepath.Join(dir, "diagramas-policy.json")
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta+".sig", []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, datos))), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// CA-075 y CA-POLITICA-01 (escenario 10) con el binario: sin red, se importa
// una política firmada; por debajo de la mínima se rechaza convertir (4) y se
// conservan las salidas; ayuda, versión, diagnóstico y policy check siguen
// funcionando; con versión igual a la mínima se permite.
func TestPoliticaMinimaConElBinario(t *testing.T) {
	ldflags, priv := clavesDePrueba(t, "1.0.0")
	exe := construir(t, ldflags)
	p := nuevoPerfil(t)
	dir := t.TempDir()
	doc := escribir(t, filepath.Join(dir, "in", "a.dbml"), "Table a { id int }")
	out := filepath.Join(dir, "out")
	previa := escribir(t, filepath.Join(out, "a.dbml"), "SALIDA PREVIA")

	// Sin política: se permite el uso local.
	if s := correr(t, exe, p, nil, "export", doc, "--out", filepath.Join(dir, "libre"), "--format", "fuente", "--json"); s.codigo != 0 {
		t.Fatalf("sin política: %d %s %s", s.codigo, s.stdout, s.stderr)
	}
	// Se importa una política firmada con mínima 1.1.0 (la versión es 1.0.0).
	s := correr(t, exe, p, nil, "policy", "import", firmarPolitica(t, priv, t.TempDir(), "2026-12-10T00:00:00Z", "1.1.0"))
	if s.codigo != 0 || !strings.Contains(s.stdout, "1.1.0") {
		t.Fatalf("import: %d %s %s", s.codigo, s.stdout, s.stderr)
	}
	// Convertir y exportar, rechazados con 4 sin tocar nada.
	for _, args := range [][]string{
		{"export", doc, "--out", out, "--format", "fuente", "--overwrite"},
		{"convert", corpus("secuencias", "activaciones.puml"), "--to", "mermaid", "--out", filepath.Join(out, "x.mmd")},
	} {
		s = correr(t, exe, p, nil, args...)
		if s.codigo != 4 || s.stdout != "" || !strings.Contains(s.stderr, "POL-RESTRINGIDO") {
			t.Fatalf("%v: %+v", args, s)
		}
	}
	if leer(t, previa) != "SALIDA PREVIA" {
		t.Fatal("se modificó una salida por debajo de la mínima")
	}
	if _, err := os.Stat(filepath.Join(out, "x.mmd")); err == nil {
		t.Fatal("se escribió una salida por debajo de la mínima")
	}
	// Argumentos inválidos: 2 antes que 4.
	if s = correr(t, exe, p, nil, "export", doc, "--out", out, "--strict", "--allow-partial"); s.codigo != 2 {
		t.Fatalf("2 antes que 4: %d", s.codigo)
	}
	// Siguen funcionando.
	for _, args := range [][]string{{"help"}, {"version"}, {"policy", "check"}, {"diagnostico", "--out", filepath.Join(dir, "diag.json")}} {
		if s = correr(t, exe, p, nil, args...); s.codigo != 0 {
			t.Fatalf("%v: %d %s", args, s.codigo, s.stderr)
		}
	}
	if c := correr(t, exe, p, nil, "policy", "check"); !strings.Contains(c.stdout, "modo: restringido") || !strings.Contains(c.stdout, "minima: 1.1.0") {
		t.Fatalf("policy check: %s", c.stdout)
	}
	// policy refresh sin dirección: error de red (1), sin tocar la mínima.
	if s = correr(t, exe, p, nil, "policy", "refresh"); s.codigo != 1 || !strings.Contains(s.stderr, "POL-SIN-RED") {
		t.Fatalf("refresh: %d %s", s.codigo, s.stderr)
	}
	// Una política firmada con otra clave se rechaza.
	_, ajena := clavesDePrueba(t, "x")
	s = correr(t, exe, p, nil, "policy", "import", firmarPolitica(t, ajena, t.TempDir(), "2026-12-15T00:00:00Z", "0.1.0"))
	if s.codigo != 4 { // por debajo de la mínima policy import tampoco se atiende (T019)
		t.Fatalf("import por debajo: %d %s", s.codigo, s.stderr)
	}

	// Versión igual a la mínima: se permite convertir.
	ld2, priv2 := clavesDePrueba(t, "1.1.0")
	exe2 := construir(t, ld2)
	p2 := nuevoPerfil(t)
	if s = correr(t, exe2, p2, nil, "policy", "import", firmarPolitica(t, priv2, t.TempDir(), "2026-12-10T00:00:00Z", "1.1.0")); s.codigo != 0 {
		t.Fatalf("import 2: %d %s", s.codigo, s.stderr)
	}
	if s = correr(t, exe2, p2, nil, "export", doc, "--out", filepath.Join(dir, "igual"), "--format", "fuente", "--json"); s.codigo != 0 {
		t.Fatalf("versión igual a la mínima: %d %s %s", s.codigo, s.stdout, s.stderr)
	}
	// Una mínima inferior importada después no la reduce.
	if s = correr(t, exe2, p2, nil, "policy", "import", firmarPolitica(t, priv2, t.TempDir(), "2026-12-20T00:00:00Z", "0.9.0")); s.codigo != 0 {
		t.Fatalf("import inferior: %d %s", s.codigo, s.stderr)
	}
	if c := correr(t, exe2, p2, nil, "policy", "check"); !strings.Contains(c.stdout, "minima: 1.1.0") {
		t.Fatalf("la mínima bajó: %s", c.stdout)
	}
	// Una versión beta de la mínima queda por debajo.
	ld3, priv3 := clavesDePrueba(t, "1.1.0-beta.1")
	exe3 := construir(t, ld3)
	p3 := nuevoPerfil(t)
	if s = correr(t, exe3, p3, nil, "policy", "import", firmarPolitica(t, priv3, t.TempDir(), "2026-12-10T00:00:00Z", "1.1.0")); s.codigo != 0 {
		t.Fatalf("import 3: %d", s.codigo)
	}
	if s = correr(t, exe3, p3, nil, "export", doc, "--out", filepath.Join(dir, "beta"), "--format", "fuente"); s.codigo != 4 {
		t.Fatalf("beta: %d %s", s.codigo, s.stderr)
	}
}
