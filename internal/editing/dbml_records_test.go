package editing

import (
	"errors"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/validation"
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

// editarColumna aplica una operación gráfica y comprueba que el resultado
// vuelve a analizarse sin errores.
func editarColumna(t *testing.T, antes, tipo string, el diagrams.ID, nombre string) (string, Propuesta, error) {
	t.Helper()
	s, a := servicioReal(t, Documento{ID: "d", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: antes})
	p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: tipo, DocumentoID: "d", Revision: 1, ElementoID: el, Parametros: map[string]string{"nombre": nombre}})
	if err == nil {
		_, err = s.Aplicar(t.Context(), p.ID, Seleccion{})
	}
	got, _ := a.texto("d")
	if escenaDe(t, diagrams.LenguajeDBML, got) == nil {
		t.Errorf("la fuente no vuelve a analizarse:\n%s", got)
	}
	return got, p, err
}

// RF-055k · Renombrar una columna actualiza las listas de columnas de sus
// bloques records; las filas y las listas de otras tablas no cambian.
func TestRenombrarColumnaConRecords(t *testing.T) {
	a := dbml.IDColumna("public", "t", "a")
	for _, c := range []struct{ nombre, nuevo, antes, despues string }{
		{"fuera, con filas, comentarios y homónima de otra tabla", "c",
			"Table t {\n  id int\n  a varchar\n}\nTable u {\n  a int\n}\n// records t(a)\nrecords t(id, a) {\n  1, 'a' // a\n}\nrecords u(a) {\n  2\n}\n",
			"Table t {\n  id int\n  c varchar\n}\nTable u {\n  a int\n}\n// records t(a)\nrecords t(id, c) {\n  1, 'a' // a\n}\nrecords u(a) {\n  2\n}\n"},
		{"calificada, entrecomillada y con atributo", "c",
			"Table t {\n  a int\n}\nRecords public.\"t\" (/* a */ \"a\") [example] {\n  1\n}\n",
			"Table t {\n  c int\n}\nRecords public.\"t\" (/* a */ \"c\") [example] {\n  1\n}\n"},
		{"por alias", "c d",
			"Table t as al {\n  a int\n}\nrecords al(a) {\n  1\n}\n",
			"Table t as al {\n  \"c d\" int\n}\nrecords al(\"c d\") {\n  1\n}\n"},
		{"dentro de la tabla", "c",
			"Table t {\n  id int\n  a int\n  records (id, a) {\n    1, 2\n  }\n}\n",
			"Table t {\n  id int\n  c int\n  records (id, c) {\n    1, 2\n  }\n}\n"},
		{"dentro, sin lista de columnas", "c",
			"Table t {\n  a int\n  records {\n    1\n  }\n}\n",
			"Table t {\n  c int\n  records {\n    1\n  }\n}\n"},
		{"columna de un parcial", "c",
			"TablePartial p {\n  a int\n}\nTable t {\n  ~p\n}\nTable u {\n  ~p\n}\nrecords t(a) {\n  1\n}\nrecords u(a) {\n  2\n}\n",
			"TablePartial p {\n  c int\n}\nTable t {\n  ~p\n}\nTable u {\n  ~p\n}\nrecords t(c) {\n  1\n}\nrecords u(c) {\n  2\n}\n"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			s, al := servicioReal(t, Documento{ID: "d", Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: c.antes})
			p, err := s.Proponer(t.Context(), OperacionGrafica{Tipo: "renombrar-columna", DocumentoID: "d", Revision: 1, ElementoID: a, Parametros: map[string]string{"nombre": c.nuevo}})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{ConfirmaAfectadas: true}); err != nil {
				t.Fatal(err)
			}
			got, _ := al.texto("d")
			if got != c.despues {
				t.Errorf("\n%s\nse esperaba\n%s", got, c.despues)
			}
			if escenaDe(t, diagrams.LenguajeDBML, got) == nil {
				t.Error("la fuente no vuelve a analizarse")
			}
		})
	}
}

// RF-055l · Los borrados que dejarían filas sin tabla o sin columna se
// rechazan con un motivo propio y sin cambios; el resto funciona.
func TestBorrarConRecords(t *testing.T) {
	const fuera = "Table t {\n  id int\n  a int\n  b int\n}\nrecords t(id, a) {\n  1, 2\n}\n"
	const dentro = "Table t {\n  id int\n  a int\n  records {\n    1, 2\n  }\n}\n"
	a, b := dbml.IDColumna("public", "t", "a"), dbml.IDColumna("public", "t", "b")
	for _, c := range []struct {
		nombre, tipo string
		el           diagrams.ID
		antes        string
	}{
		{"tabla nombrada fuera", "borrar-tabla", "tabla:public.t", fuera},
		{"tabla nombrada por alias", "borrar-tabla", "tabla:public.t", "Table t as al {\n  id int\n}\nrecords al(id) {\n  1\n}\n"},
		{"columna de la lista", "borrar-columna", a, fuera},
		{"columna con filas sin lista", "borrar-columna", a, dentro},
		{"columna de la lista dentro", "borrar-columna", a, "Table t {\n  id int\n  a int\n  records (a) {\n    1\n  }\n}\n"},
		{"columna de un parcial", "borrar-columna", a, "TablePartial p {\n  a int\n  z int\n}\nTable t {\n  ~p\n}\nrecords t(a) {\n  1\n}\n"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got, _, err := editarColumna(t, c.antes, c.tipo, c.el, "")
			v, ok := errors.AsType[*validation.Error](err)
			if !ok || v.Codigo != CodigoNoAdmitida || v.Parametros["motivo"] != MotivoConRecords {
				t.Errorf("error %v", err)
			}
			if got != c.antes {
				t.Errorf("la fuente cambió:\n%s", got)
			}
		})
	}
	for _, c := range []struct {
		nombre, tipo string
		el           diagrams.ID
		antes        string
	}{
		{"columna que ningún records nombra", "borrar-columna", b, fuera},
		{"tabla con records dentro", "borrar-tabla", "tabla:public.t", dentro + "Table u {\n  id int\n}\n"},
		{"otra tabla", "borrar-tabla", "tabla:public.u", fuera + "Table u {\n  id int\n}\n"},
		{"sin lista y sin filas", "borrar-columna", a, "Table t {\n  id int\n  a int\n  records {\n  }\n}\n"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			got, _, err := editarColumna(t, c.antes, c.tipo, c.el, "")
			if err != nil || got == c.antes {
				t.Errorf("error %v\n%s", err, got)
			}
		})
	}
}
