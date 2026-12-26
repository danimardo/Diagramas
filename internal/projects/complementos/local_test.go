package complementos

import (
	"path/filepath"
	"testing"

	"diagramas/internal/storage"
)

func TestAlmacenLocalGuardaPorRutaYRecuperaPorDocumento(t *testing.T) {
	b, err := storage.Abrir(t.Context(), filepath.Join(t.TempDir(), "h.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	a := Nuevo(b.DB())
	if r, ok, errL := a.Leer(t.Context(), "c:/a.dbml", "d1"); errL != nil || ok {
		t.Fatalf("vacío: %+v %v %v", r, ok, errL)
	}
	if err = a.Guardar(t.Context(), "c:/a.dbml", "d1", Registro{Datos: []byte("uno"), Huella: "h1"}); err != nil {
		t.Fatal(err)
	}
	if err = a.Guardar(t.Context(), "c:/a.dbml", "d1", Registro{Datos: []byte("dos"), Huella: "h2"}); err != nil {
		t.Fatal(err)
	}
	for _, clave := range []string{"c:/a.dbml", "c:/movido.dbml"} {
		r, ok, errL := a.Leer(t.Context(), clave, "d1")
		if errL != nil || !ok || string(r.Datos) != "dos" || r.Huella != "h2" {
			t.Fatalf("%s: %+v %v %v", clave, r, ok, errL)
		}
	}
	if _, ok, _ := a.Leer(t.Context(), "c:/otro.dbml", "d2"); ok {
		t.Fatal("otro documento no hereda")
	}
	if err = a.Borrar(t.Context(), "c:/a.dbml"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := a.Leer(t.Context(), "c:/a.dbml", "d1"); ok {
		t.Fatal("borrado")
	}
}
