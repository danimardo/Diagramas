package editing

import (
	"reflect"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/dbml"
)

// Renombrar una columna actualiza sus menciones (Ref e indexes); la fuente
// no cambia en nada más y el resultado sigue compilando.
func TestRenombrarColumnaActualizaLasMenciones(t *testing.T) {
	const otras = "Table b {\n  id int [pk]\n  a_id int\n  k int\n}\n"
	for _, c := range []struct {
		nombre, fuente, quiere string
		id                     diagrams.ID
		nuevo                  string
	}{
		{"Ref corta", "Table a {\n  id int [pk]\n}\n" + otras + "Ref: b.a_id > a.id // id\n",
			"Table a {\n  clave int [pk]\n}\n" + otras + "Ref: b.a_id > a.clave // id\n", idCol("a", "id"), "clave"},
		{"Ref larga con nombre y ajustes", "Table a {\n  id int [pk]\n}\n" + otras + "Ref r {\n  a.id < b.a_id [delete: cascade] // a.id\n}\n",
			"Table a {\n  clave int [pk]\n}\n" + otras + "Ref r {\n  a.clave < b.a_id [delete: cascade] // a.id\n}\n", idCol("a", "id"), "clave"},
		{"origen de la relación", "Table a {\n  id int [pk]\n}\n" + otras + "Ref: b.a_id > a.id\n",
			"Table a {\n  id int [pk]\n}\nTable b {\n  id int [pk]\n  padre int\n  k int\n}\nRef: b.padre > a.id\n", idCol("b", "a_id"), "padre"},
		{"en línea hacia otra tabla", "Table a {\n  id int [pk]\n}\nTable b {\n  a_id int [ref: > a.id]\n}\n",
			"Table a {\n  clave int [pk]\n}\nTable b {\n  a_id int [ref: > a.clave]\n}\n", idCol("a", "id"), "clave"},
		{"en línea en la propia columna", "Table a {\n  id int [pk]\n}\nTable b {\n  a_id int [ref: > a.id]\n}\n",
			"Table a {\n  id int [pk]\n}\nTable b {\n  padre int [ref: > a.id]\n}\n", idCol("b", "a_id"), "padre"},
		{"autorreferencia", "Table a {\n  id int [pk]\n  padre int [ref: > a.id]\n}\n",
			"Table a {\n  clave int [pk]\n  padre int [ref: > a.clave]\n}\n", idCol("a", "id"), "clave"},
		{"compuesta e índices", "Table a {\n  x int\n  y int\n  indexes {\n    (x, y) [pk, name: 'x']\n    x [unique]\n    `lower(x)`\n  }\n}\nTable b {\n  x int\n  y int\n}\nRef: b.(x, y) > a.(x, y)\n",
			"Table a {\n  z int\n  y int\n  indexes {\n    (z, y) [pk, name: 'x']\n    z [unique]\n    `lower(x)`\n  }\n}\nTable b {\n  x int\n  y int\n}\nRef: b.(x, y) > a.(z, y)\n", idCol("a", "x"), "z"},
		{"solo en indexes", "Table a {\n  x int\n  indexes {\n    x\n  }\n}\n",
			"Table a {\n  y int\n  indexes {\n    y\n  }\n}\n", idCol("a", "x"), "y"},
		{"esquema, comillas y alias", "Table \"mi esquema\".\"mi tabla\" as T {\n  \"mi id\" int [pk]\n  indexes {\n    \"mi id\" [unique]\n  }\n}\nTable b {\n  x int [ref: > T.\"mi id\"]\n  y int\n}\nRef: b.y > \"mi esquema\" . \"mi tabla\" . \"mi id\"\n",
			"Table \"mi esquema\".\"mi tabla\" as T {\n  \"nuevo id\" int [pk]\n  indexes {\n    \"nuevo id\" [unique]\n  }\n}\nTable b {\n  x int [ref: > T.\"nuevo id\"]\n  y int\n}\nRef: b.y > \"mi esquema\" . \"mi tabla\" . \"nuevo id\"\n", dbml.IDColumna("mi esquema", "mi tabla", "mi id"), "nuevo id"},
		{"comillas conservadas y columna homónima de la tabla", "Table id {\n  \"id\" int [pk]\n}\n" + otras + "Ref: b.a_id > id.\"id\"\n",
			"Table id {\n  clave int [pk]\n}\n" + otras + "Ref: b.a_id > id.\"clave\"\n", idCol("id", "id"), "clave"},
		{"referencia escrita en un parcial", "TablePartial t {\n  c_id int [ref: > c.id]\n}\nTable c {\n  id int [pk]\n}\nTable a {\n  ~t\n}\nTable b {\n  ~t\n}\n",
			"TablePartial t {\n  c_id int [ref: > c.clave]\n}\nTable c {\n  clave int [pk]\n}\nTable a {\n  ~t\n}\nTable b {\n  ~t\n}\n", idCol("c", "id"), "clave"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			s, a, p, err := proponerDBML(t, c.fuente, "renombrar-columna", c.id, map[string]string{"nombre": c.nuevo})
			if err != nil {
				t.Fatal(err)
			}
			// Una referencia que sigue apuntando a la columna no afecta a otra tabla.
			if len(p.TablasAfectadas) != 0 {
				t.Errorf("afectadas %q", p.TablasAfectadas)
			}
			// Con menciones fuera de la definición se muestran las diferencias
			// antes de aplicar.
			fuera := c.nombre != "en línea en la propia columna"
			if p.RequiereRevision != fuera || (len(p.Documentos[0].Diferencias) > 1) != fuera {
				t.Errorf("sin revisión de diferencias: %+v", p.Documentos[0].Diferencias)
			}
			// El índice de expresión conserva el nombre anterior y se avisa (RF-055i).
			avisa := c.nombre == "compuesta e índices"
			if (len(p.ExpresionesAfectadas) > 0) != avisa {
				t.Errorf("expresiones %+v", p.ExpresionesAfectadas)
			}
			if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{ConfirmaAfectadas: avisa}); err != nil {
				t.Fatal(err)
			}
			if got, _ := a.texto("d"); got != c.quiere {
				t.Errorf("\n%s\nse esperaba\n%s", got, c.quiere)
			}
		})
	}
}

func TestRenombrarColumnaSinMencionesSeAplicaDirectamente(t *testing.T) {
	_, _, p, err := proponerDBML(t, "Table a {\n  id int [pk]\n  x int\n}\n", "renombrar-columna", idCol("a", "x"), map[string]string{"nombre": "y"})
	if err != nil || p.RequiereRevision {
		t.Fatalf("%v %+v", err, p)
	}
}

// Una columna de un TablePartial arrastra las menciones de todas las tablas
// que la reciben, no las de una columna propia homónima (RF-055f).
func TestRenombrarColumnaDeParcialActualizaLasMenciones(t *testing.T) {
	const fuente = "TablePartial t {\n  x int\n  indexes {\n    x\n  }\n}\nTable a {\n  ~t\n}\nTable b {\n  ~t\n}\nTable d {\n  x text\n}\nTable c {\n  p int\n  q int\n}\nRef: c.p > b.x\nRef: c.q > d.x\n"
	s, a, p, err := proponerDBML(t, fuente, "renombrar-columna", idCol("a", "x"), map[string]string{"nombre": "y"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.TablasAfectadas, []string{"b"}) {
		t.Fatalf("afectadas %q", p.TablasAfectadas)
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{ConfirmaAfectadas: true}); err != nil {
		t.Fatal(err)
	}
	quiere := strings.NewReplacer("  x int\n", "  y int\n", "    x\n", "    y\n", "> b.x", "> b.y").Replace(fuente)
	if got, _ := a.texto("d"); got != quiere {
		t.Errorf("\n%s", got)
	}
}

func TestRenombrarColumnaAUnNombreRepetido(t *testing.T) {
	for _, c := range []struct {
		fuente string
		id     diagrams.ID
	}{
		{"Table a {\n  id int [pk]\n  x int\n}\n", idCol("a", "x")},
		// La columna repetida está en otra tabla que comparte el parcial.
		{"TablePartial t {\n  x int\n}\nTable a {\n  ~t\n}\nTable b {\n  id int\n  ~t\n}\n", idCol("a", "x")},
		// Fuente que no compila: edición parcial (RF-052).
		{"Table a {\n  id int [pk]\n  x int\n}\nTable b {\n  y\n", idCol("a", "x")},
	} {
		_, _, _, err := proponerDBML(t, c.fuente, "renombrar-columna", c.id, map[string]string{"nombre": "id"})
		esCodigo(t, err, CodigoNombreDuplicado)
	}
}

// RF-052: con errores en otra parte, las menciones de la propia tabla se
// actualizan y las de fuera siguen impidiendo el renombrado.
func TestRenombrarColumnaEnFuenteConErrores(t *testing.T) {
	const fuente = "Table a {\n  x int\n  indexes {\n    x\n  }\n}\nTable b {\n  y\n"
	got := aplicado(t, fuente, "renombrar-columna", idCol("a", "x"), map[string]string{"nombre": "z"})
	if want := "Table a {\n  z int\n  indexes {\n    z\n  }\n}\nTable b {\n  y\n"; got != want {
		t.Errorf("%q", got)
	}
}
