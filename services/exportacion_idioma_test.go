package services

import (
	"context"
	"path/filepath"
	"testing"

	"diagramas/internal/preferences"
)

// 011 RF-053 (26-12-2026): la marca de un gráfico parcial sale en el idioma de
// la interfaz; el servicio lo toma de las preferencias, no de la solicitud.
func TestExportacionUsaElIdiomaDeLaInterfaz(t *testing.T) {
	e := nuevo002(t, motorLienzo{})
	pref, err := preferences.Abrir(context.Background(), filepath.Join(t.TempDir(), "preferencias.db"), e.reloj)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pref.Cerrar() })
	e.n.op.Preferencias = pref
	s := NuevoExportacion(&Dependencias{Nucleo: e.n, Preferencias: pref, IdiomaSistema: func() string { return "pt-BR" }})
	comprobar := func(esperado string) {
		t.Helper()
		op, errO := s.opciones(OpcionesExportacionDTO{})
		if errO != nil || op.Idioma != esperado {
			t.Errorf("idioma %q %v, se esperaba %q", op.Idioma, errO, esperado)
		}
	}
	comprobar("pt") // «sistema»
	for _, idioma := range []string{"es", "en", "fr"} {
		if _, err = pref.Actualizar("idioma", idioma); err != nil {
			t.Fatal(err)
		}
		comprobar(idioma)
	}
}
