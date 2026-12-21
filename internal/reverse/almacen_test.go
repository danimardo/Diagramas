package reverse_test

import (
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/reverse"
)

// 014 T015: las importaciones se guardan en el equipo, por documento, sin
// credenciales ni datos de conexión más allá del identificador.
func TestAlmacenGuardaYRecuperaPorDocumento(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "ingenieria.db")
	a, err := reverse.AbrirAlmacen(t.Context(), ruta)
	if err != nil {
		t.Fatal(err)
	}
	reg := reverse.Registro{DocumentoID: "d1", ProyectoID: "p1", ConexionID: "c1", Importacion: reverse.Importacion{ID: "i1", ConexionID: "c1", Motor: "postgres",
		Instante: time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC), Objetos: []reverse.Objeto{{ID: "tabla:a.b", Categoria: reverse.CategoriaTabla, Esquema: "a", Nombre: "b"}}}}
	if err = a.Guardar(t.Context(), reg); err != nil {
		t.Fatal(err)
	}
	if err = a.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b, err := reverse.AbrirAlmacen(t.Context(), ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	got, ok := b.PorDocumento("d1")
	if !ok || got.ProyectoID != "p1" || got.Importacion.ID != "i1" || len(got.Importacion.Objetos) != 1 {
		t.Fatalf("registro: %+v %v", got, ok)
	}
	if _, ok := b.PorDocumento("otro"); ok {
		t.Fatal("documento ajeno")
	}
	if n := len(b.DeProyecto("p1")); n != 1 {
		t.Fatalf("de proyecto: %d", n)
	}
	// Guardar de nuevo sustituye la importación de ese documento.
	reg.Importacion.ID = "i2"
	if err := b.Guardar(t.Context(), reg); err != nil {
		t.Fatal(err)
	}
	if got, _ := b.PorDocumento("d1"); got.Importacion.ID != "i2" {
		t.Fatalf("sustituida: %+v", got)
	}
	if err := b.Quitar(t.Context(), "d1"); err != nil {
		t.Fatal(err)
	}
	if _, ok := b.PorDocumento("d1"); ok {
		t.Fatal("quitado")
	}
}
