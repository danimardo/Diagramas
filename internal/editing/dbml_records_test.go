package editing

import (
	"testing"

	"diagramas/internal/diagrams"
)

func renombrarTablaA(t *testing.T, antes, nuevo string) (string, error) {
	t.Helper()
	s, a := servicioReal(t, Documento{ID: "d", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: antes})
	p, err := s.Renombrar(t.Context(), "d", "tabla:public.a", nuevo, false)
	if err == nil {
		_, err = s.Aplicar(t.Context(), p.ID, Seleccion{})
	}
	got, _ := a.texto("d")
	return got, err
}

// RF-055j · Renombrar una tabla actualiza las cabeceras de sus bloques
// records; los datos, las columnas y las cabeceras con alias no cambian.
func TestRenombrarTablaConRecords(t *testing.T) {
	const tabla = "Table a {\n  id int [pk]\n  a varchar\n}\n"
	renombrada := "Table c {\n  id int [pk]\n  a varchar\n}\n"
	for _, c := range []struct{ nombre, nuevo, antes, despues string }{
		{"por nombre, con datos y comentarios homónimos", "c",
			tabla + "// records a(id)\nrecords a(id, a) {\n  1, 'a' // a\n  2, '''\n}\nrecords a(id)\n'''\n  3, `a`\n}\n",
			renombrada + "// records a(id)\nrecords c(id, a) {\n  1, 'a' // a\n  2, '''\n}\nrecords a(id)\n'''\n  3, `a`\n}\n"},
		{"calificada y entrecomillada", "c",
			tabla + "Records public.\"a\" (id)\n{\n  1\n}\n",
			"Table c {\n  id int [pk]\n  a varchar\n}\nRecords public.\"c\" (id)\n{\n  1\n}\n"},
		{"tras la llave de la tabla y con atributo", "c",
			"Table a {\n  id int [pk]\n} records /* a */ a(id) [example] {\n  1\n}\n",
			"Table c {\n  id int [pk]\n} records /* a */ c(id) [example] {\n  1\n}\n"},
		{"nombre nuevo que necesita comillas", "c d",
			tabla + "records a(id) {\n  1\n}\n",
			"Table \"c d\" {\n  id int [pk]\n  a varchar\n}\nrecords \"c d\"(id) {\n  1\n}\n"},
		{"por alias", "c",
			"Table a as al {\n  id int [pk]\n}\nrecords al(id) {\n  1\n}\n",
			"Table c as al {\n  id int [pk]\n}\nrecords al(id) {\n  1\n}\n"},
		{"dentro de la tabla", "c",
			"Table a {\n  id int [pk]\n  records (id) {\n    1\n  }\n}\n",
			"Table c {\n  id int [pk]\n  records (id) {\n    1\n  }\n}\n"},
		{"homónima de otro esquema", "c",
			tabla + "Table s.a {\n  id int [pk]\n}\nrecords s.a(id) {\n  1\n}\nrecords a(id) {\n  2\n}\n",
			renombrada + "Table s.a {\n  id int [pk]\n}\nrecords s.a(id) {\n  1\n}\nrecords c(id) {\n  2\n}\n"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got, err := renombrarTablaA(t, c.antes, c.nuevo)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.despues {
				t.Errorf("\n%s\nse esperaba\n%s", got, c.despues)
			}
		})
	}
}

// RF-055j · Un nombre repetido se rechaza sin cambios y, después, el mismo
// servicio renombra a un nombre libre.
func TestRenombrarTablaConRecordsANombreRepetido(t *testing.T) {
	const antes = "Table a {\n  id int\n}\nTable b {\n  id int\n}\nrecords a(id) {\n  1\n}\n"
	s, a := servicioReal(t, Documento{ID: "d", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: antes})
	if p, err := s.Renombrar(t.Context(), "d", "tabla:public.a", "b", false); err == nil {
		if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err == nil {
			t.Fatal("se aceptó un nombre repetido")
		}
	}
	if got, _ := a.texto("d"); got != antes {
		t.Fatalf("la fuente cambió:\n%s", got)
	}
	p, err := s.Renombrar(t.Context(), "d", "tabla:public.a", "c", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{}); err != nil {
		t.Fatal(err)
	}
	const despues = "Table c {\n  id int\n}\nTable b {\n  id int\n}\nrecords c(id) {\n  1\n}\n"
	if got, _ := a.texto("d"); got != despues {
		t.Errorf("\n%s\nse esperaba\n%s", got, despues)
	}
}
