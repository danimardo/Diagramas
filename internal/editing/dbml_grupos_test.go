package editing

import (
	"testing"

	"diagramas/internal/diagrams"
)

// RF-049 · Renombrar una tabla incluida en un TableGroup actualiza las
// entradas del grupo que la nombran; las escritas con el alias no cambian.
func TestRenombrarTablaDeUnTableGroup(t *testing.T) {
	const resto = "Table b {\n  id int [pk]\n}\n"
	for _, c := range []struct{ nombre, antes, despues string }{
		{"por nombre, con comentario y homónimos de texto",
			"Table a {\n  id int [pk]\n}\n" + resto + "TableGroup a_grupo [note: 'a'] {\n  a // a\n  b\n}\n",
			"Table c {\n  id int [pk]\n}\n" + resto + "TableGroup a_grupo [note: 'a'] {\n  c // a\n  b\n}\n"},
		{"calificada, entrecomillada y en una referencia",
			"Table a {\n  id int [pk]\n}\n" + resto + "Ref: b.id > a.id\nTableGroup g {\n  public.\"a\"\n  b\n}\n",
			"Table c {\n  id int [pk]\n}\n" + resto + "Ref: b.id > c.id\nTableGroup g {\n  public.\"c\"\n  b\n}\n"},
		{"por alias",
			"Table a as al {\n  id int [pk]\n}\n" + resto + "TableGroup g {\n  al\n  b\n}\n",
			"Table c as al {\n  id int [pk]\n}\n" + resto + "TableGroup g {\n  al\n  b\n}\n"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			s, a := servicioReal(t, Documento{ID: "d", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: c.antes})
			p, err := s.Renombrar(t.Context(), "d", "tabla:public.a", "c", false)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err != nil {
				t.Fatal(err)
			}
			if got, _ := a.texto("d"); got != c.despues {
				t.Errorf("\n%s\nse esperaba\n%s", got, c.despues)
			}
		})
	}
}
