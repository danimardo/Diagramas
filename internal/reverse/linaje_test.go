package reverse

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/schema/relations"
)

func aristas(ls []Linaje) []string {
	var r []string
	for _, l := range ls {
		r = append(r, l.Origen+" -> "+l.Destino+" ["+string(l.Transformacion)+"]")
	}
	slices.Sort(r)
	return r
}

func contiene(t *testing.T, ls []Linaje, quiero ...string) {
	t.Helper()
	got := aristas(ls)
	for _, q := range quiero {
		if !slices.Contains(got, q) {
			t.Fatalf("falta %q en:\n%s", q, strings.Join(got, "\n"))
		}
	}
}

func catalogoLinaje() Fuente {
	f := Fuente{Motor: "postgres", Objetos: []Objeto{
		{Categoria: CategoriaTabla, Esquema: "ventas", Nombre: "pedidos", Columnas: []Columna{
			{Nombre: "id", Tipo: "int"}, {Nombre: "cliente_id", Tipo: "int"}, {Nombre: "importe", Tipo: "numeric"},
			{Nombre: "fecha", Tipo: "timestamp"}, {Nombre: "estado", Tipo: "text"}}},
		{Categoria: CategoriaTabla, Esquema: "ventas", Nombre: "clientes", Columnas: []Columna{
			{Nombre: "id", Tipo: "int"}, {Nombre: "nombre", Tipo: "text"}}},
		{Categoria: CategoriaTabla, Esquema: "ventas", Nombre: "historico", Columnas: []Columna{
			{Nombre: "id", Tipo: "int"}, {Nombre: "total", Tipo: "text"}}},
	}}
	f.Normalizar()
	return f
}

func vista(nombre string, columnas ...string) Objeto {
	o := Objeto{Categoria: CategoriaVista, Esquema: "ventas", Nombre: nombre, ID: IDObjeto(CategoriaVista, "ventas", nombre)}
	for _, c := range columnas {
		o.Columnas = append(o.Columnas, Columna{Nombre: c, Tipo: "x"})
	}
	return o
}

func analizar(t *testing.T, dialecto, def string, v Objeto) []Linaje {
	t.Helper()
	ls, err := AnalizarVista(catalogoLinaje(), dialecto, v, def)
	if err != nil {
		t.Fatalf("AnalizarVista: %v", err)
	}
	return ls
}

func TestLinajeConAgregacionUnionConversionYFiltro(t *testing.T) {
	def := `SELECT c.nombre, SUM(p.importe) AS total, CAST(p.fecha AS date) AS dia
		FROM ventas.pedidos p JOIN ventas.clientes c ON c.id = p.cliente_id
		WHERE p.estado = 'secreto-filtro' GROUP BY c.nombre, CAST(p.fecha AS date)`
	ls := analizar(t, "postgres", def, vista("resumen", "nombre", "total", "dia"))
	contiene(t, ls,
		"columna:ventas.clientes.nombre -> columna:ventas.resumen.nombre [proyeccion]",
		"columna:ventas.pedidos.importe -> columna:ventas.resumen.total [agregacion]",
		"columna:ventas.pedidos.fecha -> columna:ventas.resumen.dia [conversion]",
		"columna:ventas.clientes.id -> vista:ventas.resumen [union]",
		"columna:ventas.pedidos.cliente_id -> vista:ventas.resumen [union]",
		"columna:ventas.pedidos.estado -> vista:ventas.resumen [filtro]",
	)
	datos, _ := json.Marshal(ls)
	for _, f := range []string{"secreto-filtro", "SUM", "CAST", "c.id"} {
		if strings.Contains(string(datos), f) {
			t.Fatalf("el linaje guarda texto de la definición: %q", f)
		}
	}
}

func TestLinajeUnionDeConsultas(t *testing.T) {
	def := "SELECT id, importe FROM ventas.pedidos UNION ALL SELECT id, CAST(total AS numeric) FROM ventas.historico"
	ls := analizar(t, "postgres", def, vista("todo", "id", "importe"))
	contiene(t, ls,
		"columna:ventas.pedidos.id -> columna:ventas.todo.id [union]",
		"columna:ventas.historico.id -> columna:ventas.todo.id [union]",
		"columna:ventas.pedidos.importe -> columna:ventas.todo.importe [union]",
		"columna:ventas.historico.total -> columna:ventas.todo.importe [conversion]",
	)
}

func TestLinajePorDialecto(t *testing.T) {
	casos := []struct{ dialecto, def string }{
		{"sqlserver", "SELECT TOP 10 [p].[id] AS [codigo], CONVERT(varchar(10), [p].[fecha], 103) AS [cuando] FROM [ventas].[pedidos] AS [p]"},
		{"mysql", "SELECT `p`.`id` AS `codigo`, CONVERT(`p`.`fecha`, CHAR) AS `cuando` FROM `ventas`.`pedidos` `p` WHERE `p`.`estado` = \"x\""},
		{"postgres", `SELECT "p"."id" AS codigo, p.fecha::date AS cuando FROM "ventas"."pedidos" AS "p" -- comentario`},
		{"sqlite", "/* vista */ SELECT p.id codigo, date(p.fecha) cuando FROM ventas.pedidos AS p"},
	}
	for _, c := range casos {
		ls := analizar(t, c.dialecto, c.def, vista("v", "codigo", "cuando"))
		contiene(t, ls,
			"columna:ventas.pedidos.id -> columna:ventas.v.codigo [proyeccion]",
			"columna:ventas.pedidos.fecha -> columna:ventas.v.cuando [conversion]",
		)
	}
}

func TestLinajeAsteriscoSubconsultaYCTE(t *testing.T) {
	ls := analizar(t, "postgres", "SELECT * FROM ventas.clientes", vista("todos", "id", "nombre"))
	contiene(t, ls,
		"columna:ventas.clientes.id -> columna:ventas.todos.id [proyeccion]",
		"columna:ventas.clientes.nombre -> columna:ventas.todos.nombre [proyeccion]")

	ls = analizar(t, "postgres", `SELECT s.cliente, s.suma FROM (SELECT cliente_id AS cliente, SUM(importe) AS suma FROM ventas.pedidos GROUP BY cliente_id) AS s`,
		vista("agregada", "cliente", "suma"))
	contiene(t, ls,
		"columna:ventas.pedidos.cliente_id -> columna:ventas.agregada.cliente [proyeccion]",
		"columna:ventas.pedidos.importe -> columna:ventas.agregada.suma [agregacion]")

	ls = analizar(t, "postgres", `WITH x AS (SELECT id, nombre FROM ventas.clientes) SELECT x.nombre FROM x`, vista("cte", "nombre"))
	contiene(t, ls, "columna:ventas.clientes.nombre -> columna:ventas.cte.nombre [proyeccion]")
}

func TestLinajeColumnaAmbiguaEsIndeterminada(t *testing.T) {
	ls := analizar(t, "postgres", "SELECT id FROM ventas.pedidos, ventas.clientes", vista("amb", "id"))
	contiene(t, ls,
		"tabla:ventas.pedidos -> columna:ventas.amb.id [indeterminado]",
		"tabla:ventas.clientes -> columna:ventas.amb.id [indeterminado]")
	for _, l := range ls {
		if strings.HasPrefix(l.Origen, "columna:") {
			t.Fatalf("una columna ambigua no puede atribuirse: %+v", l)
		}
	}
}

func TestLinajeNoAnalizable(t *testing.T) {
	for _, def := range []string{"", "DELETE FROM ventas.pedidos", "SELECT (id FROM ventas.pedidos", "SELECT id FROM"} {
		if _, err := AnalizarVista(catalogoLinaje(), "postgres", vista("x", "id"), def); err == nil {
			t.Fatalf("%q debería no ser analizable", def)
		}
	}
	if _, err := AnalizarVista(catalogoLinaje(), "oracle", vista("x", "id"), "SELECT id FROM ventas.pedidos"); err == nil {
		t.Fatal("dialecto desconocido aceptado")
	}
}

func TestLinajeDeLaImportacion(t *testing.T) {
	f := fuente(t, "v1-completo.json")
	r, err := Proponer(f, Perfil{})
	if err != nil {
		t.Fatal(err)
	}
	imp := Importar(f, r, OpcionesImportacion{ID: "i", Instante: time.Unix(0, 0)})
	contiene(t, imp.Linaje,
		"columna:ventas.pedidos.importe -> columna:ventas.resumen_ventas.total [agregacion]",
		"columna:ventas.clientes.pais -> columna:ventas.mv_paises.pais [proyeccion]",
		"tabla:ventas.clientes -> columna:ventas.mv_paises.clientes [agregacion]",
		// Rutinas y triggers solo a nivel de objeto, inciertos.
		"tabla:ventas.pedidos -> funcion:ventas.total_cliente [indeterminado]",
		"tabla:ventas.pedidos -> procedimiento:ventas.cerrar_pedidos [indeterminado]",
		"tabla:ventas.pedidos -> trigger:ventas.tr_pedidos_auditoria [indeterminado]",
	)
	for _, l := range imp.Linaje {
		if (strings.Contains(l.Destino, "total_cliente") || strings.Contains(l.Destino, "tr_pedidos")) && l.Transformacion != Indeterminado {
			t.Fatalf("una rutina con linaje de columnas: %+v", l)
		}
	}

	// Una vista sin definición legible queda a nivel de objeto, incierta.
	delete(f.Definiciones, "vista:ventas.resumen_ventas")
	imp = Importar(f, r, OpcionesImportacion{ID: "i"})
	contiene(t, imp.Linaje,
		"tabla:ventas.pedidos -> vista:ventas.resumen_ventas [indeterminado]",
		"tabla:ventas.clientes -> vista:ventas.resumen_ventas [indeterminado]")
	// Una definición no analizable también.
	f.Definiciones["vista:ventas.resumen_ventas"] = "SELECT (roto"
	imp = Importar(f, r, OpcionesImportacion{ID: "i"})
	contiene(t, imp.Linaje, "tabla:ventas.pedidos -> vista:ventas.resumen_ventas [indeterminado]")
}

func TestRecorrerLinaje(t *testing.T) {
	f := fuente(t, "v1-completo.json")
	r, _ := Proponer(f, Perfil{})
	imp := Importar(f, r, OpcionesImportacion{ID: "i"})

	g, err := Recorrer(imp.Linaje, "columna:ventas.pedidos.importe", relations.Descendente, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Aristas) != 1 || g.Aristas[0].Destino != "columna:ventas.resumen_ventas.total" || g.Aristas[0].Transformacion != Agregacion {
		t.Fatalf("descendente: %+v", g)
	}
	g, err = Recorrer(imp.Linaje, "columna:ventas.resumen_ventas.total", relations.Ascendente, ProfundidadCompleta)
	if err != nil || !slices.ContainsFunc(g.Nodos, func(n NodoLinaje) bool { return n.ID == "columna:ventas.pedidos.importe" && n.Nivel == 1 }) {
		t.Fatalf("ascendente: %+v %v", g, err)
	}
	g, _ = Recorrer(imp.Linaje, "tabla:ventas.pedidos", relations.Ambas, 1)
	if !slices.ContainsFunc(g.Aristas, func(l Linaje) bool { return l.Transformacion == Indeterminado }) {
		t.Fatal("el recorrido de objeto no distingue los enlaces inciertos")
	}
	for _, mal := range []struct {
		s relations.Direccion
		p int
	}{{"lateral", 1}, {relations.Ambas, 11}, {relations.Ambas, -2}} {
		if _, err := Recorrer(imp.Linaje, "tabla:ventas.pedidos", mal.s, mal.p); err == nil {
			t.Fatalf("recorrido no válido aceptado: %+v", mal)
		}
	}
}
