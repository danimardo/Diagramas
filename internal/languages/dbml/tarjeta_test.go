package dbml

import (
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/styles"
)

// CA-054c: familia de cada tipo en PostgreSQL, SQL Server, MySQL, MariaDB,
// SQLite y Oracle.
func TestFamiliaDeTipo(t *testing.T) {
	casos := map[string][]string{
		FamiliaNumero: {"int", "integer", "bigint", "smallint", "tinyint", "mediumint", "serial", "bigserial", "int4", "int8", "numeric(10,2)",
			"decimal(18, 4)", "money", "smallmoney", "real", "float8", "double precision", "int unsigned", "NUMBER(10)", "binary_double", "pls_integer"},
		FamiliaTexto: {"text", "varchar(255)", "character varying(80)", "character(2)", "nvarchar(max)", "nchar(3)", "ntext", "citext",
			"longtext", "tinytext", "VARCHAR2(20 CHAR)", "nvarchar2(10)", "CLOB", "nclob", "long", "xml", "sysname", `"public"."citext"`},
		FamiliaFecha: {"date", "time", "datetime", "datetime2(7)", "smalldatetime", "datetimeoffset", "timestamp", "timestamptz",
			"timestamp with time zone", "time without time zone", "TIMESTAMP(6) WITH LOCAL TIME ZONE", "interval", "INTERVAL YEAR TO MONTH", "year"},
		FamiliaLogico:  {"bool", "boolean", "bit", "bit(1)", "tinyint(1)"},
		FamiliaEnum:    {"enum('a','b')", "set('x')"},
		FamiliaJSON:    {"json", "jsonb", "JSON"},
		FamiliaBinario: {"bytea", "blob", "longblob", "binary(16)", "varbinary(max)", "raw(16)", "long raw", "image", "bfile", "rowversion", "bit(8)", "bit varying(5)", "varbit"},
		FamiliaID:      {"uuid", "uniqueidentifier", "guid"},
		FamiliaOtro:    {"geometry", "inet", "int[]", "tipo_inventado", ""},
	}
	for familia, tipos := range casos {
		for _, tipo := range tipos {
			if got := Familia(tipo); got != familia {
				t.Errorf("Familia(%q) = %q, se esperaba %q", tipo, got, familia)
			}
		}
	}
}

type tablaPrueba struct{ esquema, nombre, color string }

// modeloAreas declara las tablas en orden de fuente.
func modeloAreas(ts []tablaPrueba, grupos map[string][]int) *Modelo {
	m := &Modelo{}
	for i, x := range ts {
		esq := x.esquema
		if esq == "" {
			esq = "public"
		}
		m.Tablas = append(m.Tablas, Tabla{ID: IDTabla(esq, x.nombre), Esquema: esq, Nombre: x.nombre, Color: x.color,
			Rango:    diagrams.Rango{Desde: 100 * (i + 1), Hasta: 100*(i+1) + 1},
			Columnas: []Columna{{ID: IDColumna(esq, x.nombre, "id"), Nombre: "id", Tipo: "int", PK: true}}})
	}
	for nombre, idx := range grupos {
		g := Grupo{ID: diagrams.ID("grupo:public." + nombre), Nombre: nombre, Rango: diagrams.Rango{Desde: 1, Hasta: 2}}
		for _, i := range idx {
			g.Tablas = append(g.Tablas, m.Tablas[i].ID)
		}
		m.Grupos = append(m.Grupos, g)
	}
	return m
}

func porEtiqueta(e diagrams.Escena) map[string]diagrams.Elemento {
	out := map[string]diagrams.Elemento{}
	for _, x := range e.Elementos {
		if x.Tipo == "tabla" || x.Tipo == "grupo" {
			out[x.Etiqueta] = x
		}
	}
	return out
}

// CA-054e: color de la fuente, del grupo y del área; «Otras» en neutro.
func TestColoresDeTablas(t *testing.T) {
	m := modeloAreas([]tablaPrueba{{nombre: "venta_a"}, {nombre: "venta_b"}, {nombre: "suelta"}, {nombre: "stock_unica"},
		{nombre: "g_uno"}, {nombre: "venta_c", color: "#ffffff"}}, map[string][]int{"zona": {4}})
	m.Grupos[0].Color = "#000"
	e := porEtiqueta(Escena(m, ""))
	a, b := e["venta_a"], e["venta_b"]
	if a.Color == "" || a.Color == "neutro" || a.Color != b.Color || a.Area != "venta" || a.AreaColor != a.Color {
		t.Errorf("área venta: %+v y %+v", a, b)
	}
	for _, n := range []string{"suelta", "stock_unica"} {
		if x := e[n]; x.Color != "neutro" || x.Area != "" {
			t.Errorf("%s debe quedar en Otras: %q %q", n, x.Color, x.Area)
		}
	}
	g, en := e["zona"], e["g_uno"]
	if g.Color == "" || en.Color != g.Color || en.ColorOscuro != g.ColorOscuro || en.Area != "" {
		t.Errorf("la tabla del grupo usa su color: %+v %+v", g, en)
	}
	c := e["venta_c"]
	if c.Color == a.Color || c.Area != "venta" || c.AreaColor != a.Color {
		t.Errorf("headercolor manda sobre el área: %+v", c)
	}
	// Un color de la fuente sin contraste se adapta en cada tema.
	for _, x := range []diagrams.Elemento{c, g} {
		if r, err := styles.Contraste(x.Color, "#FAF9F7"); err != nil || r < 4.5 {
			t.Errorf("%s claro %q: %v %v", x.Etiqueta, x.Color, r, err)
		}
		if r, err := styles.Contraste(x.ColorOscuro, "#15171A"); err != nil || r < 4.5 {
			t.Errorf("%s oscuro %q: %v %v", x.Etiqueta, x.ColorOscuro, r, err)
		}
	}
}

// CA-054e: añadir una tabla al final no cambia el color de las demás.
func TestColoresEstables(t *testing.T) {
	ts := []tablaPrueba{}
	for _, p := range []string{"alfa", "beta", "gama", "delta", "eco", "zeta"} {
		ts = append(ts, tablaPrueba{nombre: p + "_1"}, tablaPrueba{nombre: p + "_2"})
	}
	antes := porEtiqueta(Escena(modeloAreas(ts, nil), ""))
	distintos := map[string]bool{}
	for _, x := range antes {
		distintos[x.Color] = true
	}
	if len(distintos) != 6 {
		t.Errorf("seis áreas con ocho colores libres no repiten: %v", distintos)
	}
	for _, nuevas := range [][]string{{"aaa_1", "aaa_2"}, {"alfa_3"}, {"sola"}} {
		todas := append([]tablaPrueba(nil), ts...)
		for _, n := range nuevas {
			todas = append(todas, tablaPrueba{nombre: n})
		}
		despues := porEtiqueta(Escena(modeloAreas(todas, nil), ""))
		for n, x := range antes {
			if despues[n].Color != x.Color {
				t.Errorf("con %v, %s pasa de %s a %s", nuevas, n, x.Color, despues[n].Color)
			}
		}
	}
}

// RF-054e: con varios esquemas el área es el esquema.
func TestAreasPorEsquema(t *testing.T) {
	e := porEtiqueta(Escena(modeloAreas([]tablaPrueba{{esquema: "rrhh", nombre: "venta_a"}, {esquema: "rrhh", nombre: "b"}, {nombre: "venta_c"}}, nil), ""))
	if e["rrhh.venta_a"].Area != "rrhh" || e["rrhh.b"].Area != "rrhh" || e["venta_c"].Area != "" {
		t.Errorf("áreas: %+v", e)
	}
}

// RF-054b: marcas de cada campo, también las de índices compuestos.
func TestCamposDeLaEscena(t *testing.T) {
	col := func(n, tipo string) Columna { return Columna{ID: IDColumna("public", "t", n), Nombre: n, Tipo: tipo} }
	m := &Modelo{
		Tablas: []Tabla{{ID: IDTabla("public", "t"), Esquema: "public", Nombre: "t",
			Columnas: []Columna{col("id", "uuid"), col("a", "int"), col("b", "int"), col("c", "text"), col("d", "estado"), col("e", "date")},
			Indices:  []Indice{{Columnas: []string{"a", "b"}, Unico: true}, {Columnas: []string{"c"}, Unico: true}, {Columnas: []string{"e"}}}}},
		Relaciones: []Relacion{{ID: "relacion:x", Tipo: Fisica, Origen: Extremo{Tabla: "tabla:public.t", Columnas: []string{"a"}}, Destino: Extremo{Tabla: "tabla:public.t", Columnas: []string{"id"}}}},
	}
	m.Tablas[0].Columnas[0].PK = true
	m.Tablas[0].Columnas[3].Nulable = true
	m.Tablas[0].Columnas[4].Enumeracion = "enum:public.estado"
	m.Enumeraciones = []Enumeracion{{ID: "enum:public.estado", Nombre: "estado"}}
	campos := map[string]diagrams.Campo{}
	for _, x := range Escena(m, "").Elementos {
		if x.Tipo == "columna" {
			if x.Campo == nil {
				t.Fatalf("%s sin campo", x.Etiqueta)
			}
			campos[x.Etiqueta] = *x.Campo
		}
	}
	quiero := map[string]diagrams.Campo{
		"id": {Tipo: "uuid", Familia: FamiliaID, PK: true},
		"a":  {Tipo: "int", Familia: FamiliaNumero, FK: true, Indice: true},
		"b":  {Tipo: "int", Familia: FamiliaNumero, Indice: true},
		"c":  {Tipo: "text", Familia: FamiliaTexto, Nulable: true, Unico: true},
		"d":  {Tipo: "estado", Familia: FamiliaEnum},
		"e":  {Tipo: "date", Familia: FamiliaFecha, Indice: true},
	}
	for n, q := range quiero {
		if campos[n] != q {
			t.Errorf("%s = %+v, se esperaba %+v", n, campos[n], q)
		}
	}
	// El nivel «claves» de la exportación no lleva tipos (RF-042b).
	for _, x := range Escena(m, DetalleClaves).Elementos {
		if x.Campo != nil && (x.Campo.Tipo != "" || x.Campo.Indice || x.Campo.Unico) {
			t.Errorf("claves con tipo o índices: %+v", *x.Campo)
		}
	}
}
