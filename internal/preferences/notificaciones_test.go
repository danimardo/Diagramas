package preferences

import (
	"path/filepath"
	"testing"
)

// 014 T027 · RF-059e: notificaciones del sistema por importancia. Lo inicial
// conserva lo que ya se hacía: alta, media y baja sí; informativa no.
func TestNotificacionesDelSistemaPorImportancia(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	for imp, quiere := range map[string]bool{"alta": true, "media": true, "baja": true, "informativa": false, "urgente": false} {
		if got := s.NotificaImportancia(imp); got != quiere {
			t.Fatalf("inicial %s: %v", imp, got)
		}
	}
	if _, err := s.Actualizar("notificarAlta", "desactivado"); err != nil {
		t.Fatal(err)
	}
	p, err := s.Actualizar("notificarInformativa", "activado")
	if err != nil || p.NotificarAlta != "desactivado" || p.NotificarInformativa != "activado" || p.NotificarMedia != "activado" {
		t.Fatalf("cambio: %+v %v", p, err)
	}
	if _, err = s.Actualizar("notificarBaja", "quizá"); err == nil {
		t.Fatal("valor no admitido aceptado")
	}
	_ = s.Cerrar()
	s = abrir(t, ruta)
	if s.NotificaImportancia("alta") || !s.NotificaImportancia("informativa") || !s.NotificaImportancia("baja") {
		t.Fatal("no se conserva al reabrir")
	}
	if p, err = s.Restablecer(); err != nil || p.NotificarAlta != "activado" || p.NotificarInformativa != "desactivado" {
		t.Fatalf("restablecer: %+v %v", p, err)
	}
}
