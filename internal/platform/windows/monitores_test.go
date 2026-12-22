//go:build windows

package windows

import "testing"

// 002 T017: lectura de monitores con su área de trabajo.
func TestMonitores(t *testing.T) {
	ms, err := Monitores()
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) == 0 {
		t.Fatal("al menos un monitor")
	}
	principales := 0
	for _, m := range ms {
		if m.ID == "" || m.Trabajo.Ancho <= 0 || m.Trabajo.Alto <= 0 || m.Trabajo.Ancho > m.Pantalla.Ancho {
			t.Fatalf("monitor no válido: %+v", m)
		}
		if m.Principal {
			principales++
		}
	}
	if principales != 1 {
		t.Fatalf("un monitor principal: %+v", ms)
	}
	// La segunda lectura reutiliza la misma retrollamada.
	if _, err = Monitores(); err != nil {
		t.Fatal(err)
	}
}
