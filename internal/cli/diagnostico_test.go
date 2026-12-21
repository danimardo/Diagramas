package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// RF-120 y LOG-003: el informe de diagnóstico no lleva variables de entorno,
// credenciales ni contenido de documentos, y no sobrescribe nada.
func TestDiagnosticoSinSecretos(t *testing.T) {
	t.Setenv("DIAGRAMAS_SECRETO", "clave-sintetica-123")
	t.Setenv("PASSWORD", "clave-sintetica-123")
	p := nuevaPoliticaPrueba(t)
	env := Entorno{
		Politica: &PoliticaGestor{Gestor: p.gestor(t, "1.0.0")},
		Ahora:    func() time.Time { return time.Date(2026, 12, 21, 10, 0, 0, 0, time.FixedZone("CET", 3600)) },
	}
	ruta := filepath.Join(t.TempDir(), "sub", "diag.json")
	c, o, e := ejecutar(t, env, "diagnostico", "--out", ruta)
	if c != 0 || o != "" {
		t.Fatalf("%d %q %q", c, o, e)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(datos), "clave-sintetica") {
		t.Fatal("el diagnóstico filtra una variable de entorno")
	}
	var d map[string]any
	if err := json.Unmarshal(datos, &d); err != nil {
		t.Fatal(err)
	}
	if d["version"] != "1.2.3" || d["instante"] != "2026-12-21T09:00:00Z" || d["modo"] != "normal" {
		t.Fatalf("campos: %v", d)
	}
	// No sobrescribe.
	c, _, e = ejecutar(t, env, "diagnostico", "--out", ruta)
	if c != 1 || !strings.Contains(e, "ya existe") {
		t.Fatalf("segunda vez: %d %q", c, e)
	}
	after, _ := os.ReadFile(ruta)
	if string(after) != string(datos) {
		t.Fatal("se modificó el informe anterior")
	}
}
