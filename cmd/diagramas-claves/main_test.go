package main

import (
	"bytes"
	"encoding/pem"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func correr(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	c := ejecutar(args, &o, &e)
	return c, o.String(), e.String()
}

// Flujo del promotor, en una carpeta temporal: genera, firma y comprueba.
func TestFlujoCompleto(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "claves")
	c, o, e := correr("generar", "--carpeta", dir)
	if c != 0 || e != "" {
		t.Fatalf("generar: %d %q", c, e)
	}
	for _, debe := range []string{"clave pública", "-X main.clavesPolitica=", "-X main.claveActualizador=", "NO SALE DE ESTA CARPETA", "politica.key"} {
		if !strings.Contains(o, debe) {
			t.Errorf("falta %q en la salida:\n%s", debe, o)
		}
	}
	// Ninguna línea de la salida contiene el material privado.
	for _, n := range []string{"politica.key", "actualizador.key"} {
		b, _ := os.ReadFile(filepath.Join(dir, n))
		bl, _ := pem.Decode(b)
		if strings.Contains(o, strings.TrimSpace(string(bl.Bytes))) || strings.Contains(o, "BEGIN PRIVATE") {
			t.Fatalf("la salida imprime %s", n)
		}
		cuerpo := strings.Split(strings.TrimSpace(string(b)), "\n")[1]
		if strings.Contains(o, cuerpo) {
			t.Fatalf("la salida imprime el cuerpo de %s", n)
		}
	}
	if c, _, e = correr("generar", "--carpeta", dir); c != 1 || !strings.Contains(e, "no se sobrescriben") {
		t.Fatalf("segunda vez: %d %q", c, e)
	}
	pol := filepath.Join(t.TempDir(), "diagramas-policy.json")
	_ = os.WriteFile(pol, []byte(`{"formato":1,"emitida":"2026-12-21T00:00:00Z","min_version":"1.0.0","avisos":[]}`), 0o600)
	if c, _, e = correr("firmar-politica", "--clave", filepath.Join(dir, "politica.key"), "--politica", pol); c != 0 {
		t.Fatalf("firmar: %d %q", c, e)
	}
	if _, err := os.Stat(pol + ".sig"); err != nil {
		t.Fatal(err)
	}
}

func TestUsoYCodigos(t *testing.T) {
	for _, args := range [][]string{{}, {"otra"}, {"generar"}, {"generar", "--carpeta"}, {"firmar-politica"}, {"generar", "--carpeta", "x", "sobrante"}} {
		if c, _, _ := correr(args...); c != 2 {
			t.Errorf("%v: código %d, quiero 2", args, c)
		}
	}
	raiz := t.TempDir()
	_ = os.Mkdir(filepath.Join(raiz, ".git"), 0o700)
	if c, _, e := correr("generar", "--carpeta", filepath.Join(raiz, "k")); c != 1 || !strings.Contains(e, "Git") {
		t.Fatalf("dentro de Git: %d %q", c, e)
	}
	if c, _, e := correr("comprobar-produccion", "--politica", "prueba:AAAA"); c != 1 || e == "" {
		t.Fatalf("comprobar: %d %q", c, e)
	}
	if c, o, _ := correr("comprobar-produccion"); c != 0 || !strings.Contains(o, "aceptables") {
		t.Fatalf("sin claves: %d %q", c, o)
	}
}
