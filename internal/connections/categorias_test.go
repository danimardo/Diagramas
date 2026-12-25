package connections

import (
	"path/filepath"
	"slices"
	"testing"

	"diagramas/internal/connectors"
)

// RF-CONEX-02a: una categoría en uso o la única no se borra; el borrado
// persiste y una categoría nueva queda al final.
func TestBorrarCategoria(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "conexiones.db")
	abrir := func() *Biblioteca {
		b, err := Abrir(t.Context(), ruta, Opciones{})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	b := abrir()
	c, _, err := b.Guardar(Conexion{Nombre: "local", Ambito: AmbitoProyecto, ProyectoID: "p1", Motor: connectors.MotorSQLite,
		Parametros: connectors.Parametros{Ruta: filepath.Join(t.TempDir(), "a.db")}, CategoriaID: "desarrollo"})
	if err != nil {
		t.Fatal(err)
	}
	if err = b.BorrarCategoria("desarrollo"); codigo(err) != CodigoCategoriaEnUso {
		t.Fatalf("en uso: %v", err)
	}
	if err = b.BorrarCategoria("inexistente"); codigo(err) != CodigoNoEncontrada {
		t.Fatalf("inexistente: %v", err)
	}
	if err = b.BorrarCategoria("pruebas"); err != nil {
		t.Fatal(err)
	}
	nueva, err := b.CrearCategoria(CategoriaEntorno{Nombre: "Ensayo", Etiqueta: "ENS"}, ClaseNoProduccion)
	if err != nil {
		t.Fatal(err)
	}
	orden := func(b *Biblioteca) []string {
		var r []string
		for _, x := range b.Categorias() {
			r = append(r, x.ID)
		}
		return r
	}
	esperado := []string{"desarrollo", "preproduccion", "produccion", nueva.ID}
	if got := orden(b); !slices.Equal(got, esperado) {
		t.Fatalf("orden: %v", got)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b = abrir()
	defer func() { _ = b.Cerrar() }()
	if got := orden(b); !slices.Equal(got, esperado) {
		t.Fatalf("tras reabrir: %v", got)
	}
	// Al liberar la conexión se puede borrar; la última nunca.
	if err := b.Borrar(c.ID); err != nil {
		t.Fatal(err)
	}
	for _, id := range esperado[:3] {
		if err = b.BorrarCategoria(id); err != nil {
			t.Fatal(id, err)
		}
	}
	if err = b.BorrarCategoria(nueva.ID); codigo(err) != CodigoUltimaCategoria {
		t.Fatalf("última: %v", err)
	}
}
