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

// TestMenuNativoSeConstruyeEnWails comprueba la barra real de Wails: cuatro
// menús traducidos, sus entradas en orden, el separador antes de «Salir», el
// estado habilitado de las condicionales y que ninguna entrada registra un
// acelerador (F2 lo atiende solo la ventana: no se ejecuta dos veces).
func TestMenuNativoSeConstruyeEnWails(t *testing.T) {
	m := construirMenuNativo(etiquetasDePrueba(t, "x:"), menu.Habilitadas{menu.AccionHistorial: true}, func(menu.Accion) {})
	nombres := []string{"x:menu.archivo", "x:menu.editar", "x:menu.ver", "x:menu.ayuda"}
	for i, n := range nombres {
		if it := m.ItemAt(i); it == nil || it.Label() != n {
			t.Fatalf("menú %d: %v", i, it)
		}
	}
	if m.ItemAt(4) != nil {
		t.Fatal("la barra debe tener exactamente Archivo, Editar, Ver y Ayuda")
	}
	a := m.ItemAt(0).GetSubmenu()
	if a == nil || !strings.HasPrefix(a.ItemAt(0).Label(), "x:menu.archivo.nuevo") || !strings.HasPrefix(a.ItemAt(5).Label(), "x:menu.archivo.guardarComo") || !a.ItemAt(9).IsSeparator() || !a.ItemAt(12).IsSeparator() || !strings.HasPrefix(a.ItemAt(13).Label(), "x:menu.archivo.salir") {
		t.Fatal("estructura de Archivo inesperada")
	}
	if a.ItemAt(10).Label() != "x:menu.archivo.cerrar\tCtrl+W" || a.ItemAt(10).Enabled() || a.ItemAt(11).Label() != "x:menu.archivo.cerrarTodo" || a.ItemAt(11).Enabled() {
		t.Fatal("Archivo › Cerrar debe mostrar Ctrl+W y, como Cerrar todo, estar deshabilitada sin nada abierto")
	}
	ed := m.ItemAt(1).GetSubmenu()
	if ed == nil || ed.ItemAt(0).Label() != "x:menu.editar.renombrar\tF2" || ed.ItemAt(0).Enabled() {
		t.Fatal("Editar › Renombrar debe mostrar F2 y estar deshabilitada sin elemento seleccionado")
	}
	ver := m.ItemAt(2).GetSubmenu()
	if ver == nil || ver.ItemAt(0).Label() != "x:menu.ver.inicio" || !ver.ItemAt(0).Enabled() || !strings.HasPrefix(ver.ItemAt(1).Label(), "x:menu.ver.historial") || !ver.ItemAt(1).Enabled() || !strings.HasPrefix(ver.ItemAt(2).Label(), "x:menu.ver.comparar") || ver.ItemAt(2).Enabled() {
		t.Fatal("estructura o estado de Ver inesperados")
	}
	h := m.ItemAt(3).GetSubmenu()
	if h == nil || !strings.HasPrefix(h.ItemAt(0).Label(), "x:menu.ayuda.preferencias") || !strings.HasPrefix(h.ItemAt(1).Label(), "x:menu.ayuda.diagnostico") || !strings.HasPrefix(h.ItemAt(2).Label(), "x:menu.ayuda.acercaDe") || !h.ItemAt(1).Enabled() {
		t.Fatal("estructura de Ayuda inesperada")
	}
	for i := range 4 {
		sub := m.ItemAt(i).GetSubmenu()
		for j := 0; sub.ItemAt(j) != nil; j++ {
			if acc := sub.ItemAt(j).GetAccelerator(); acc != "" {
				t.Errorf("la entrada %q registra el acelerador %q", sub.ItemAt(j).Label(), acc)
			}
		}
	}
}

// TestMenuNativoSeReconstruyeAlCambiarElIdioma: una barra nueva con otras
// etiquetas sustituye a la anterior sin compartir elementos.
func TestMenuNativoSeReconstruyeAlCambiarElIdioma(t *testing.T) {
	es := construirMenuNativo(etiquetasDePrueba(t, "es:"), nil, func(menu.Accion) {})
	en := construirMenuNativo(etiquetasDePrueba(t, "en:"), nil, func(menu.Accion) {})
	if es.ItemAt(0).Label() == en.ItemAt(0).Label() || es.ItemAt(0) == en.ItemAt(0) {
		t.Fatal("la reconstrucción debe producir una barra nueva con otro idioma")
	}
}
