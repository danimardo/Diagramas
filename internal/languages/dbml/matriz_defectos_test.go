package dbml

import (
	"errors"
	"testing"

	"diagramas/internal/validation"
)

// Defectos 4 a 7 de la edición visual (specs/006-dbml/ejecucion.md, RF-055g).

// Defecto 4 · «[]» pegado al tipo es parte del tipo, no el bloque de ajustes.
func TestEditarColumnaConTipoDeLista(t *testing.T) {
	op := func(o Operacion, c string) Edicion { return Edicion{Operacion: o, Tabla: "tabla:public.a", Columna: c} }
	nota := op(OpCambiarNota, "x")
	nota.Nota = "n"
	tipo := op(OpCambiarTipo, "x")
	tipo.TipoDato = "text[]"
	aEscalar := op(OpCambiarTipo, "x")
	aEscalar.TipoDato = "text"
	aLista := op(OpCambiarTipo, "x")
	aLista.TipoDato = "int[][]"
	for _, c := range []struct {
		nombre, columna string
		op              Edicion
		want            string
	}{
		{"nulabilidad", "x int[]", ajusteNulable(false), "x int[] [not null]"},
		{"nulabilidad con ajustes", "x int[] [unique]", ajusteNulable(false), "x int[] [not null, unique]"},
		{"nota", "x int[]", nota, "x int[] [note: 'n']"},
		{"tipo", "x int[] [unique]", tipo, "x text[] [unique]"},
		{"de lista a escalar", "x int[] [unique]", aEscalar, "x text [unique]"},
		{"de escalar a lista", "x int", aLista, "x int[][]"},
		{"con longitud", "x varchar(10)[]", ajusteNulable(false), "x varchar(10)[] [not null]"},
		{"dos dimensiones y tamaño", "x int[3][]", ajusteNulable(false), "x int[3][] [not null]"},
		{"tipo entrecomillado", `x "int"[]`, ajusteNulable(false), `x "int"[] [not null]`},
		// Separado por un espacio, «[]» son unos ajustes vacíos.
		{"ajustes vacíos", "x int []", ajusteNulable(false), "x int [not null]"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			editarExacto(t, "Table a {\n  "+c.columna+"\n}\n", c.op, "Table a {\n  "+c.want+"\n}\n")
		})
	}
}

func borrarColumna(tabla, columna string) Edicion {
	return Edicion{Operacion: OpBorrarColumna, Tabla: IDTabla("public", tabla), Columna: columna}
}

// Defecto 5 · Borrar una columna borra enteros los índices que la nombran.
func TestBorrarColumnaUsadaEnIndices(t *testing.T) {
	editarExacto(t,
		"Table a {\n  id int\n  x int\n  y int\n  indexes {\n    (id, x) [pk] // c\n    x [unique]\n    y\n    `lower(x)`\n  }\n}\n",
		borrarColumna("a", "x"),
		"Table a {\n  id int\n  y int\n  indexes {\n     // c\n    y\n    `lower(x)`\n  }\n}\n")
	editarExacto(t, "Table a {\n  id int\n  \"x y\" int\n  indexes {\n    \"x y\"\n  }\n}\n", borrarColumna("a", "x y"),
		"Table a {\n  id int\n  indexes {\n  }\n}\n")
}

// Defecto 5 · La columna de un parcial arrastra los índices y relaciones de
// todas las tablas que la reciben, no los de una columna propia homónima.
func TestBorrarColumnaDeParcialUsadaEnIndices(t *testing.T) {
	editarExacto(t,
		"TablePartial p {\n  x int\n  z int\n  indexes {\n    x\n  }\n}\n"+
			"Table a {\n  id int [pk]\n  ~p\n}\n"+
			"Table b {\n  id int [pk]\n  ~p\n  indexes {\n    (id, x)\n  }\n}\n"+
			"Table d {\n  x int\n  ~p\n  indexes {\n    (x, z)\n  }\n}\n"+
			"Table e {\n  id int [pk]\n}\nRef: b.x > e.id\nRef: d.x > e.id\n",
		borrarColumna("a", "x"),
		"TablePartial p {\n  z int\n  indexes {\n  }\n}\n"+
			"Table a {\n  id int [pk]\n  ~p\n}\n"+
			"Table b {\n  id int [pk]\n  ~p\n  indexes {\n  }\n}\n"+
			"Table d {\n  x int\n  ~p\n  indexes {\n    (x, z)\n  }\n}\n"+
			"Table e {\n  id int [pk]\n}\nRef: d.x > e.id\n")
}

// Defecto 5 · Borrar una tabla quita su entrada de los grupos.
func TestBorrarTablaDeGrupo(t *testing.T) {
	borrar := func(id string) Edicion { return Edicion{Operacion: OpBorrarTabla, Tabla: IDTabla("public", id)} }
	const a, b = "Table a as al {\n  x int\n}\n", "Table s.b {\n  x int\n}\n"
	for _, c := range []struct{ nombre, tabla, grupos, want string }{
		{"por nombre", "a", "TableGroup g {\n  a\n  s.b\n}\n", "TableGroup g {\n  s.b\n}\n"},
		{"por alias, con comentario", "a", "TableGroup g {\n  al // a\n  s.b\n}\n", "TableGroup g {\n   // a\n  s.b\n}\n"},
		{"calificada y entrecomillada", "a", "TableGroup g {\n  public.\"a\"\n  s.b\n}\n", "TableGroup g {\n  s.b\n}\n"},
		{
			"notas y ajustes que la nombran", "a",
			"TableGroup \"a {\" [note: 'a'] {\n  // a\n  note: '''\n  a\n  '''\n  a\n  s.b\n}\n",
			"TableGroup \"a {\" [note: 'a'] {\n  // a\n  note: '''\n  a\n  '''\n  s.b\n}\n",
		},
		{"bloque de nota", "a", "TableGroup g {\n  Note {\n    'a'\n  }\n  a\n}\n", "TableGroup g {\n  Note {\n    'a'\n  }\n}\n"},
		{"grupo en una línea", "a", "TableGroup g { a }\n", "TableGroup g {  }\n"},
		{"sin grupos que la nombren", "a", "TableGroup g {\n  s.b\n}\n", "TableGroup g {\n  s.b\n}\n"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			editarExacto(t, a+b+c.grupos, borrar(c.tabla), b+c.want)
		})
	}
	// Mismo nombre en otro esquema: la entrada se queda.
	editarExacto(t, "Table b {\n  x int\n}\n"+b+"TableGroup g {\n  b\n  s.b\n}\n", borrar("b"), b+"TableGroup g {\n  s.b\n}\n")
}

// Defecto 5 · No hay resultado sensato al borrar la única columna.
func TestBorrarUnicaColumnaSeRechaza(t *testing.T) {
	for _, fuente := range []string{
		"Table a {\n  x int\n}\n",
		"Table a {\n  x int\n  indexes {\n    x\n  }\n}\n",
		"TablePartial p {\n  x int\n}\nTable a {\n  ~p\n}\n",
	} {
		m, _, err := analizadorDePrueba(t).Analizar(t.Context(), fuente)
		if err != nil || m == nil {
			t.Fatal(err)
		}
		_, err = Editar(fuente, m, borrarColumna("a", "x"))
		v, ok := errors.AsType[*validation.Error](err)
		if !ok || v.Codigo != CodigoEdicionNoAdmitida || v.Parametros["motivo"] != "tabla-sin-columnas" {
			t.Errorf("%q: %v", fuente, err)
		}
	}
}

// Defecto 6 · Una «ref:» en su propia línea dentro de los ajustes no es una
// línea Ref: se quita con su coma.
func TestBorrarReferenciaEnAjustesDeVariasLineas(t *testing.T) {
	const b = "Table b {\n  id int [pk]\n}\n"
	const a = "Table a {\n  x int [\n    pk,\n    ref: > b.id\n  ]\n}\n"
	borrarTabla := Edicion{Operacion: OpBorrarTabla, Tabla: "tabla:public.b"}
	editarExacto(t, a+b, Edicion{Operacion: OpBorrarRelacion, Relacion: relacionDe(t, a+b, "x")}, "Table a {\n  x int [pk]\n}\n"+b)
	editarExacto(t, a+b, borrarTabla, "Table a {\n  x int [pk]\n}\n")
	editarExacto(t, "Table a {\n  x int [\n    ref: > b.id\n  ]\n}\n"+b, borrarTabla, "Table a {\n  x int\n}\n")
	editarExacto(t, "Table a {\n  x int [\n    ref: > b.id,\n    not null\n  ]\n}\n"+b, borrarTabla, "Table a {\n  x int [not null]\n}\n")
}

// Defecto 7 · Las inserciones usan el final de línea de la fuente.
func TestInsertarEnFuenteCRLF(t *testing.T) {
	const fuente = "Table a {\r\n  id int [pk]\r\n}\r\nTable b {\r\n  id int [pk]\r\n}\r\n"
	editarExacto(t, fuente, Edicion{Operacion: OpCrearColumna, Tabla: "tabla:public.a", Nombre: "y", TipoDato: "int"},
		"Table a {\r\n  id int [pk]\r\n  y int\r\n}\r\nTable b {\r\n  id int [pk]\r\n}\r\n")
	editarExacto(t, fuente, Edicion{Operacion: OpCrearTabla, Nombre: "c", Columnas: []ColumnaNueva{{Nombre: "id", TipoDato: "int", PK: true}}},
		fuente+"\r\nTable c {\r\n  id int [pk]\r\n}\r\n")
	relacion := Edicion{
		Operacion: OpCrearRelacion,
		Origen:    Extremo{Tabla: "tabla:public.a", Columnas: []string{"id"}},
		Destino:   Extremo{Tabla: "tabla:public.b", Columnas: []string{"id"}},
	}
	editarExacto(t, fuente, relacion, fuente+"Ref: a.id > b.id\r\n")
	// Sin salto final, y con la llave en la línea de la última columna.
	const corta = "Table a {\r\n  id int [pk] }\r\nTable b {\r\n  id int [pk]\r\n}"
	editarExacto(t, corta, relacion, corta+"\r\nRef: a.id > b.id\r\n")
	editarExacto(t, corta, Edicion{Operacion: OpCrearColumna, Tabla: "tabla:public.a", Nombre: "y", TipoDato: "int"},
		"Table a {\r\n  id int [pk] \r\n  y int\r\n}\r\nTable b {\r\n  id int [pk]\r\n}")
	editarExacto(t, corta, Edicion{Operacion: OpCrearTabla, Nombre: "c", Columnas: []ColumnaNueva{{Nombre: "id", TipoDato: "int"}}},
		corta+"\r\n\r\nTable c {\r\n  id int\r\n}\r\n")
}
