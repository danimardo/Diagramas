package ddl_test

import (
	"slices"
	"strings"
	"testing"

	"diagramas/internal/interchange/ddl"
	"diagramas/internal/interchange/sql"
	"diagramas/internal/interchange/sql/sqlite"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/validation"
)

// T028: identificadores hostiles por dialecto.
func TestIdentificadorHostil(t *testing.T) {
	casos := []struct {
		d      sql.Dialecto
		in     string
		quiere string
	}{
		{sql.PostgreSQL, `a"b`, `"a""b"`},
		{sql.PostgreSQL, "x; DROP TABLE y; --", `"x; DROP TABLE y; --"`},
		{sql.SQLite, "salto\nlinea", "\"salto\nlinea\""},
		{sql.SQLServer, "a]]b", "[a]]]]b]"},
		{sql.SQLServer, "a]; DROP TABLE x --", "[a]]; DROP TABLE x --]"},
		{sql.MySQL, "a`b", "`a``b`"},
		{sql.MariaDB, "--", "`--`"},
	}
	for _, c := range casos {
		got, err := ddl.Identificador(c.d, c.in)
		if err != nil || got != c.quiere {
			t.Errorf("%s %q = %q, %v; quiere %q", c.d, c.in, got, err, c.quiere)
		}
	}
	malos := []struct {
		d  sql.Dialecto
		in string
	}{
		{sql.PostgreSQL, ""},
		{sql.PostgreSQL, "a\x00b"},
		{sql.PostgreSQL, strings.Repeat("a", 64)},
		{sql.MySQL, strings.Repeat("ñ", 65)},
		{sql.SQLServer, strings.Repeat("b", 129)},
		{sql.SQLite, "\xff"},
	}
	for _, m := range malos {
		if _, err := ddl.Identificador(m.d, m.in); !validation.Es(err, ddl.CodigoIdentificadorNoValido) {
			t.Errorf("%s %q: err = %v, quiere %s", m.d, m.in, err, ddl.CodigoIdentificadorNoValido)
		}
	}
	// En el límite sí se admite.
	if _, err := ddl.Identificador(sql.PostgreSQL, strings.Repeat("a", 63)); err != nil {
		t.Errorf("63 bytes en PostgreSQL: %v", err)
	}
}

// T028: la cabecera y los comentarios no pueden cerrar el comentario ni
// introducir líneas de SQL.
func TestCabeceraHostil(t *testing.T) {
	c := ddl.Cabecera{Documento: "pedidos\n DROP TABLE x; -- */ /*", Dialecto: sql.PostgreSQL}
	txt := c.Texto()
	for l := range strings.SplitSeq(strings.TrimRight(txt, "\n"), "\n") {
		if !strings.HasPrefix(l, "-- ") {
			t.Errorf("línea de cabecera sin comentario: %q", l)
		}
	}
	if strings.Contains(txt, "*/") || strings.Contains(txt, "/*") {
		t.Errorf("la cabecera conserva delimitadores de bloque: %q", txt)
	}
	if strings.Count(txt, "\n") != 3 {
		t.Errorf("cabecera de %d líneas, quiere 3: %q", strings.Count(txt, "\n"), txt)
	}
	if d := ddl.Comentario("a\r\nb\u2028c"); strings.ContainsAny(d, "\r\n\u2028") {
		t.Errorf("Comentario conserva saltos: %q", d)
	}
}

// modelo con clave compuesta, una relación física, una lógica, una sugerida
// y una N:M.
func modelo() *dbml.Modelo {
	cli := dbml.IDTabla("public", "clientes")
	ped := dbml.IDTabla("public", "pedidos")
	lin := dbml.IDTabla("public", "lineas")
	return &dbml.Modelo{
		Tablas: []dbml.Tabla{
			{ID: cli, Esquema: "public", Nombre: "clientes", Columnas: []dbml.Columna{
				{Nombre: "id", Tipo: "integer", PK: true, Incremento: true},
				{Nombre: "correo", Tipo: "varchar(255)", Unica: true},
			}},
			{ID: ped, Esquema: "public", Nombre: "pedidos", Columnas: []dbml.Columna{
				{Nombre: "id", Tipo: "integer", PK: true},
				{Nombre: "cliente_id", Tipo: "integer"},
				{Nombre: "vendedor_id", Tipo: "integer", Nulable: true},
				{Nombre: "estado", Tipo: "text", Nulable: true, Predeterminado: &dbml.Predeterminado{Valor: "nuevo's", Tipo: "string"}},
			}, Indices: []dbml.Indice{{Nombre: "pedidos_cliente_idx", Columnas: []string{"cliente_id"}}}},
			{ID: lin, Esquema: "public", Nombre: "lineas", Columnas: []dbml.Columna{
				{Nombre: "pedido_id", Tipo: "integer"},
				{Nombre: "numero", Tipo: "integer"},
				{Nombre: "cantidad", Tipo: "integer", Predeterminado: &dbml.Predeterminado{Valor: "1); DROP TABLE x; --", Tipo: "expression"}},
			}, Indices: []dbml.Indice{{Columnas: []string{"pedido_id", "numero"}, PK: true}}},
		},
		Relaciones: []dbml.Relacion{
			{ID: "relacion:fk", Nombre: "pedidos_cliente_fk", Tipo: dbml.Fisica, Cardinalidad: "N:1",
				Origen: dbml.Extremo{Tabla: ped, Columnas: []string{"cliente_id"}}, Destino: dbml.Extremo{Tabla: cli, Columnas: []string{"id"}}},
			{ID: "relacion:lineas", Tipo: dbml.Fisica, Cardinalidad: "N:1",
				Origen: dbml.Extremo{Tabla: lin, Columnas: []string{"pedido_id"}}, Destino: dbml.Extremo{Tabla: ped, Columnas: []string{"id"}}},
			{ID: "relacion:logica", Tipo: dbml.Logica, Cardinalidad: "N:1",
				Origen: dbml.Extremo{Tabla: ped, Columnas: []string{"vendedor_id"}}, Destino: dbml.Extremo{Tabla: cli, Columnas: []string{"id"}}},
			{ID: "relacion:sugerida", Tipo: dbml.Sugerida, Cardinalidad: "N:1",
				Origen: dbml.Extremo{Tabla: lin, Columnas: []string{"numero"}}, Destino: dbml.Extremo{Tabla: cli, Columnas: []string{"id"}}},
			{ID: "relacion:nm", Tipo: dbml.Fisica, Cardinalidad: "N:M",
				Origen: dbml.Extremo{Tabla: cli, Columnas: []string{"correo"}}, Destino: dbml.Extremo{Tabla: ped, Columnas: []string{"estado"}}},
		},
	}
}

// T031: Go filtra las relaciones lógicas y sugeridas antes de generar DDL.
func TestDesdeModeloFiltraLogicas(t *testing.T) {
	e, avisos := ddl.DesdeModelo(modelo())
	if len(e.ClavesForaneas) != 2 {
		t.Fatalf("claves foráneas = %+v, quiere solo las 2 físicas N:1", e.ClavesForaneas)
	}
	for _, fk := range e.ClavesForaneas {
		if slices.Contains(fk.Columnas, "vendedor_id") || slices.Contains(fk.Columnas, "numero") {
			t.Errorf("una relación lógica o sugerida llegó al DDL: %+v", fk)
		}
	}
	if !hay(avisos, ddl.CodigoSinEquivalente, "construccion", "muchos-a-muchos") {
		t.Errorf("falta el aviso de N:M: %+v", avisos)
	}
	lin := e.Tablas[2]
	if !slices.Equal(lin.ClavePrimaria, []string{"pedido_id", "numero"}) {
		t.Errorf("clave compuesta = %v", lin.ClavePrimaria)
	}
	if !slices.Equal(e.Tablas[0].ClavePrimaria, []string{"id"}) || !e.Tablas[0].Columnas[0].Incremento {
		t.Errorf("clave de clientes = %+v", e.Tablas[0])
	}
}

func hay(avisos []ddl.Aviso, codigo, clave, valor string) bool {
	return slices.ContainsFunc(avisos, func(a ddl.Aviso) bool { return a.Codigo == codigo && a.Parametros[clave] == valor })
}

func TestExportarDialectoSinEmisor(t *testing.T) {
	e, _ := ddl.DesdeModelo(modelo())
	_, _, err := ddl.Exportar(e, sql.PostgreSQL, ddl.Cabecera{}, map[sql.Dialecto]ddl.Emisor{sql.SQLite: sqlite.Emisor{}})
	if !validation.Es(err, ddl.CodigoDialectoNoAdmitido) {
		t.Fatalf("err = %v, quiere %s", err, ddl.CodigoDialectoNoAdmitido)
	}
}

// CA-117 con SQLite: exportar, volver a importar con el analizador de
// RF-068 y comparar claves; la relación lógica no aparece.
func TestReimportacionSQLite(t *testing.T) {
	e, _ := ddl.DesdeModelo(modelo())
	cab := ddl.Cabecera{Documento: "tienda\n; DROP", Dialecto: sql.SQLite}
	txt, avisos, err := ddl.Exportar(e, sql.SQLite, cab, map[sql.Dialecto]ddl.Emisor{sql.SQLite: sqlite.Emisor{}})
	if err != nil {
		t.Fatal(err)
	}
	if !hay(avisos, ddl.CodigoSinEquivalente, "construccion", "predeterminado") {
		t.Errorf("la expresión hostil no se avisó: %+v", avisos)
	}
	if strings.Contains(txt, "DROP TABLE x") {
		t.Fatalf("la expresión hostil llegó al DDL:\n%s", txt)
	}
	div, err := sql.Dividir(txt, sql.Opciones{Dialecto: sql.SQLite})
	if err != nil || len(div.Errores) > 0 {
		t.Fatalf("división: %v %+v\n%s", err, div.Errores, txt)
	}
	res := sqlite.Analizar(div.Sentencias)
	if len(res.Errores) > 0 || len(res.NoInterpretadas) > 0 {
		t.Fatalf("reimportación: errores %+v, no interpretadas %+v\n%s", res.Errores, res.NoInterpretadas, txt)
	}
	got := res.Esquema
	if len(got.Tablas) != 3 {
		t.Fatalf("tablas = %d\n%s", len(got.Tablas), txt)
	}
	for i, tb := range e.Tablas {
		g := got.Tablas[i]
		if g.Nombre != tb.Nombre || !slices.Equal(g.ClavePrimaria, tb.ClavePrimaria) {
			t.Errorf("tabla %s: clave %v, quiere %v", tb.Nombre, g.ClavePrimaria, tb.ClavePrimaria)
		}
	}
	if len(got.ClavesForaneas) != 2 {
		t.Fatalf("claves foráneas reimportadas = %+v", got.ClavesForaneas)
	}
	for _, fk := range got.ClavesForaneas {
		if slices.Contains(fk.Columnas, "vendedor_id") {
			t.Errorf("la relación lógica aparece: %+v", fk)
		}
	}
	if !slices.ContainsFunc(got.Tablas[1].Indices, func(ix ddl.Indice) bool { return ix.Nombre == "pedidos_cliente_idx" }) {
		t.Errorf("falta el índice: %+v", got.Tablas[1].Indices)
	}
	if c := got.Tablas[1].Columnas[3]; c.Predeterminado == nil || c.Predeterminado.Valor != "nuevo's" {
		t.Errorf("predeterminado de cadena = %+v", c.Predeterminado)
	}
}
