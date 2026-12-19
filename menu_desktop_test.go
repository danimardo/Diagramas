//go:build !server

package main

import (
	"strings"
	"testing"

	"diagramas/internal/menu"
)

func etiquetasDePrueba(t *testing.T, prefijo string) menu.Etiquetas {
	t.Helper()
	m := map[string]string{}
	for _, k := range menu.Claves() {
		m[k] = prefijo + k
	}
	et, err := menu.Validar(m)
	if err != nil {
		t.Fatal(err)
	}
	return et
}

// TestMenuNativoSeConstruyeEnWails comprueba la barra real de Wails: dos menús
// traducidos, sus entradas en orden y el separador antes de «Salir».
func TestMenuNativoSeConstruyeEnWails(t *testing.T) {
	m := construirMenuNativo(etiquetasDePrueba(t, "x:"), func(menu.Accion) {})
	archivo, ayuda := m.ItemAt(0), m.ItemAt(1)
	if archivo == nil || ayuda == nil || m.ItemAt(2) != nil {
		t.Fatal("la barra debe tener exactamente Archivo y Ayuda")
	}
	if archivo.Label() != "x:menu.archivo" || ayuda.Label() != "x:menu.ayuda" {
		t.Fatalf("etiquetas %q y %q", archivo.Label(), ayuda.Label())
	}
	a := archivo.GetSubmenu()
	if a == nil || !strings.HasPrefix(a.ItemAt(0).Label(), "x:menu.archivo.nuevo") || !a.ItemAt(3).IsSeparator() || !strings.HasPrefix(a.ItemAt(4).Label(), "x:menu.archivo.salir") {
		t.Fatal("estructura de Archivo inesperada")
	}
	h := ayuda.GetSubmenu()
	if h == nil || !strings.HasPrefix(h.ItemAt(0).Label(), "x:menu.ayuda.preferencias") || !strings.HasPrefix(h.ItemAt(1).Label(), "x:menu.ayuda.acercaDe") {
		t.Fatal("estructura de Ayuda inesperada")
	}
}

// TestMenuNativoSeReconstruyeAlCambiarElIdioma: una barra nueva con otras
// etiquetas sustituye a la anterior sin compartir elementos.
func TestMenuNativoSeReconstruyeAlCambiarElIdioma(t *testing.T) {
	es := construirMenuNativo(etiquetasDePrueba(t, "es:"), func(menu.Accion) {})
	en := construirMenuNativo(etiquetasDePrueba(t, "en:"), func(menu.Accion) {})
	if es.ItemAt(0).Label() == en.ItemAt(0).Label() || es.ItemAt(0) == en.ItemAt(0) {
		t.Fatal("la reconstrucción debe producir una barra nueva con otro idioma")
	}
}
