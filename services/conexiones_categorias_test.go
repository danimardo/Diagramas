package services

import "testing"

// RF-CONEX-02a en la frontera: crear, personalizar y borrar categorías.
func TestConexionesBorrarCategoria(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	n, err := p.s.GuardarCategoria(CategoriaDTO{Nombre: "Ensayo", Etiqueta: "ENS", Color: "#336699", Icono: "matraz", Clase: "no-produccion"})
	if err != nil {
		t.Fatal(err)
	}
	n.Nombre, n.Etiqueta = "Ensayos", "EN"
	if n, err = p.s.GuardarCategoria(n); err != nil || n.Nombre != "Ensayos" || n.Color != "#336699" {
		t.Fatalf("personalizar: %+v %v", n, err)
	}
	if err := p.s.BorrarCategoria(n.ID); err != nil {
		t.Fatal(err)
	}
	for _, c := range p.s.Categorias() {
		if c.ID == n.ID {
			t.Fatal("sigue tras borrar")
		}
	}
	if err := p.s.BorrarCategoria(n.ID); codigoDe(err) != "CON-NO-ENCONTRADA" {
		t.Fatalf("repetido: %v", err)
	}
}
