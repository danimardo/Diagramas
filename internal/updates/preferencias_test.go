package updates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreferenciasPersistenYValidan(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "actualizacion.json")
	a := NuevoAlmacenPreferencias(ruta)
	if p := a.Obtener(); p.Canal != CanalEstable || p.Automatica {
		t.Fatalf("iniciales %+v", p)
	}
	if err := a.Fijar(Preferencias{Canal: CanalPreliminar, Automatica: true}); err != nil {
		t.Fatal(err)
	}
	if p := NuevoAlmacenPreferencias(ruta).Obtener(); p.Canal != CanalPreliminar || !p.Automatica {
		t.Fatalf("persistidas %+v", p)
	}
	if err := a.Fijar(Preferencias{Canal: "nocturno"}); err == nil {
		t.Fatal("canal no admitido")
	}
	// Un archivo ilegible vale lo inicial sin fallar.
	if err := os.WriteFile(ruta, []byte("{roto"), 0o600); err != nil {
		t.Fatal(err)
	}
	if p := NuevoAlmacenPreferencias(ruta).Obtener(); p.Canal != CanalEstable {
		t.Fatalf("ilegible %+v", p)
	}
}
