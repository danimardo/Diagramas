package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func ejecutar(t *testing.T, env Entorno, args ...string) (codigo int, salida, errores string) {
	t.Helper()
	var o, e bytes.Buffer
	env.Stdout, env.Stderr = &o, &e
	if env.Version == "" {
		env.Version = "1.2.3"
	}
	return Ejecutar(context.Background(), args, env), o.String(), e.String()
}

func TestDespachadorAyudaYVersion(t *testing.T) {
	c, o, e := ejecutar(t, Entorno{}, "help")
	if c != 0 || !strings.Contains(o, "export") || e != "" {
		t.Fatalf("help: %d %q %q", c, o, e)
	}
	c, o, _ = ejecutar(t, Entorno{}, "help", "export")
	if c != 0 || !strings.Contains(o, "--out") {
		t.Fatalf("help export: %d %q", c, o)
	}
	c, o, _ = ejecutar(t, Entorno{}, "export", "--help")
	if c != 0 || !strings.Contains(o, "--collision") {
		t.Fatalf("export --help: %d %q", c, o)
	}
	c, o, _ = ejecutar(t, Entorno{}, "version")
	if c != 0 || strings.TrimSpace(o) != "diagramas-cli 1.2.3" {
		t.Fatalf("version: %d %q", c, o)
	}
	c, o, e = ejecutar(t, Entorno{}, "help", "inventada")
	if c != 2 || o != "" || e == "" {
		t.Fatalf("help inventada: %d %q %q", c, o, e)
	}
}

// LOG-003: la salida estándar es solo de resultados; un error de parámetros
// va a la salida de errores.
func TestErrorDeUsoVaALaSalidaDeErrores(t *testing.T) {
	c, o, e := ejecutar(t, Entorno{}, "export", "a.dbml", "--out", "o", "--strict", "--allow-partial")
	if c != 2 || o != "" || !strings.Contains(e, "--strict") {
		t.Fatalf("%d %q %q", c, o, e)
	}
	c, o, e = ejecutar(t, Entorno{}, "db", "inspect")
	if c != 2 || o != "" || !strings.Contains(e, MensajeEscritorio) {
		t.Fatalf("%d %q %q", c, o, e)
	}
	c, _, _ = ejecutar(t, Entorno{})
	if c != 2 {
		t.Fatalf("sin orden: %d", c)
	}
}
