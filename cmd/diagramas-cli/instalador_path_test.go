//go:build windows

package main

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

const carpetaPrueba = `C:\Users\prueba\AppData\Local\Programs\Diagramas`

func claveDePrueba(t *testing.T) string {
	t.Helper()
	var b [6]byte
	_, _ = rand.Read(b[:])
	sub := fmt.Sprintf("cli%x", b)
	t.Cleanup(func() {
		base := `Software\DiagramasPruebas\` + sub
		for _, h := range []string{`\Environment`, `\Estado`, ""} {
			_ = registry.DeleteKey(registry.CURRENT_USER, base+h)
		}
	})
	return sub
}

func ejecutar(args ...string) (int, string, string) {
	var o, e bytes.Buffer
	c, atendida := instaladorPathSiSePide(append([]string{argumentoInstaladorPath}, args...), &o, &e)
	if !atendida {
		return -1, "", ""
	}
	return c, o.String(), e.String()
}

// RF-132: la orden interna añade, no duplica y quita solo lo suyo, siempre
// sobre una clave de pruebas.
func TestOrdenInternaDelPath(t *testing.T) {
	sub := claveDePrueba(t)
	if c, _, e := ejecutar("anadir", "--carpeta", carpetaPrueba, "--clave-pruebas", sub); c != 0 {
		t.Fatalf("añadir: %d %s", c, e)
	}
	if c, o, _ := ejecutar("anadir", "--carpeta", carpetaPrueba, "--clave-pruebas", sub); c != 0 || !strings.Contains(o, "sin cambios") {
		t.Fatalf("repetir: %d %s", c, o)
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\DiagramasPruebas\`+sub+`\Environment`, registry.QUERY_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	v, tp, _ := k.GetStringValue("Path")
	k.Close()
	if v != carpetaPrueba || tp != registry.EXPAND_SZ {
		t.Fatalf("%q %d", v, tp)
	}
	if c, _, e := ejecutar("quitar", "--clave-pruebas", sub); c != 0 {
		t.Fatalf("quitar: %d %s", c, e)
	}
	// Quitar sin nada anotado es correcto y no toca nada.
	if c, o, _ := ejecutar("quitar", "--clave-pruebas", sub); c != 0 || !strings.Contains(o, "sin cambios") {
		t.Fatalf("segunda baja: %d %s", c, o)
	}
}

func TestOrdenInternaRechazos(t *testing.T) {
	sub := claveDePrueba(t)
	for _, args := range [][]string{
		{},
		{"otra"},
		{"anadir", "--carpeta", `C:\a;b`, "--clave-pruebas", sub},
		{"anadir", "--carpeta", "relativa", "--clave-pruebas", sub},
		{"anadir", "--carpeta", carpetaPrueba, "--clave-pruebas", `..\..\Environment`},
		{"anadir", "--carpeta", carpetaPrueba, "--clave-pruebas", sub, "sobrante"},
	} {
		if c, _, _ := ejecutar(args...); c != 2 {
			t.Errorf("%v: código %d, quiero 2", args, c)
		}
	}
	if c, _ := func() (int, bool) { var b bytes.Buffer; return instaladorPathSiSePide([]string{"export"}, &b, &b) }(); c != 0 {
		t.Error("una orden normal no debe atenderse aquí")
	}
}
