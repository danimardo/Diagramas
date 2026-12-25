package services

import (
	"context"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/schema/diff"
)

// catalogoRico es una base con todo lo que la instantánea de un modelo DBML no
// lleva: vista, índice, única, nulos, predeterminados y acciones de clave
// foránea.
func catalogoRico() []diff.Elemento {
	return []diff.Elemento{
		elm("tabla:public.pais", "tabla", "", "pais"),
		elm("pais.id", "columna", "tabla:public.pais", "id", "tipo", "integer", "nula", "false", "predeterminado", "", "posicion", "1"),
		elm("clave:pais", "clave", "tabla:public.pais", "clave", "columnas", "id"),
		elm("tabla:public.cliente", "tabla", "", "cliente"),
		elm("cliente.id", "columna", "tabla:public.cliente", "id", "tipo", "integer", "nula", "false", "predeterminado", "", "posicion", "1"),
		elm("cliente.nombre", "columna", "tabla:public.cliente", "nombre", "tipo", "text", "nula", "false", "predeterminado", "'x'::text", "posicion", "2"),
		elm("cliente.pais", "columna", "tabla:public.cliente", "pais", "tipo", "integer", "nula", "true", "predeterminado", "", "posicion", "3"),
		elm("clave:cliente", "clave", "tabla:public.cliente", "clave", "columnas", "id"),
		elm("unica:cliente.nombre", "unica", "tabla:public.cliente", "nombre", "columnas", "nombre"),
		elm("indice:cliente.ix", "indice", "tabla:public.cliente", "ix_pais", "columnas", "pais", "unico", "false"),
		elm("foranea:cliente.fk", "foranea", "tabla:public.cliente", "fk_cliente_pais", "columnas", "pais", "referencia", "tabla:public.pais(id)", "alBorrar", "cascada", "alActualizar", "sin-accion"),
		elm("vista:public.v", "vista", "", "v", "definicion", "abc"),
		elm("v.a", "columna", "vista:public.v", "a", "tipo", "text", "nula", "true", "predeterminado", "", "posicion", "1"),
	}
}

// modeloDeCatalogo es lo que InstantaneaDeEsquema dice de un DBML de esa base
// que no escribe nulos, predeterminados, índices ni únicas.
func modeloDeCatalogo(renombrar map[string]string) []diff.Elemento {
	n := func(s string) string {
		if v := renombrar[s]; v != "" {
			return v
		}
		return s
	}
	return []diff.Elemento{
		elm("tabla:public.pais", "tabla", "", "pais"),
		elm("pais.id", "columna", "tabla:public.pais", "id", "tipo", "integer", "posicion", "1"),
		elm("clave:tabla:public.pais", "clave", "tabla:public.pais", "clave", "columnas", "id"),
		elm("tabla:public.cliente", "tabla", "", "cliente"),
		elm("cliente.id", "columna", "tabla:public.cliente", "id", "tipo", "integer", "posicion", "1"),
		elm("cliente."+n("nombre"), "columna", "tabla:public.cliente", n("nombre"), "tipo", "text", "posicion", "2"),
		elm("cliente."+n("pais"), "columna", "tabla:public.cliente", n("pais"), "tipo", "integer", "posicion", "3"),
		elm("clave:tabla:public.cliente", "clave", "tabla:public.cliente", "clave", "columnas", "id"),
		elm("foranea:r1", "foranea", "tabla:public.cliente", "r1", "columnas", n("pais"), "referencia", "tabla:public.pais(id)"),
	}
}

func compararModelo(t *testing.T, modelo []diff.Elemento) (*entorno002, *DependenciasMigraciones, string, ComparacionDTO) {
	t.Helper()
	e, dm, pid := entornoMig(t)
	dm.Origen = func(_ context.Context, _ string, o OrigenDTO) (OrigenLeido, error) {
		if o.Tipo == "conexion" {
			return OrigenLeido{Instantanea: diff.Instantanea{Elementos: catalogoRico()}, Motor: "postgres", Etiqueta: "pg"}, nil
		}
		return OrigenLeido{Instantanea: diff.Instantanea{Elementos: modelo}, Etiqueta: "m", Modelo: true}, nil
	}
	c, err := e.c.Comparacion.Comparar(CompararDTO{ProyectoID: pid, Origen: OrigenDTO{Tipo: "documento", DocumentoID: "d"}, Destino: OrigenDTO{Tipo: "conexion", ConexionID: "c"}})
	if err != nil {
		t.Fatal(err)
	}
	return e, dm, pid, c
}

func operaciones(t *testing.T, e *entorno002, pid, comparacion string) MigracionDTO {
	t.Helper()
	m, err := e.c.Migraciones.Preparar(PrepararDTO{ProyectoID: pid, ComparacionID: comparacion, Motor: "postgres", Version: "16"})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCmpDbmlNoComparaLoQueNoExpresa(t *testing.T) {
	e, _, pid, c := compararModelo(t, modeloDeCatalogo(nil))
	if !c.SinDiferencias {
		t.Fatalf("diferencias: %+v", c.Diferencias)
	}
	for _, x := range []string{"vistas", "accionesForaneas", "indicesNoEscritos", "unicasNoEscritas", "nulosNoEscritos", "predeterminadosNoEscritos"} {
		if !slices.Contains(c.NoComparados, x) {
			t.Fatalf("falta declarar %q: %v", x, c.NoComparados)
		}
	}
	if m := operaciones(t, e, pid, c.ID); len(m.Operaciones) != 0 {
		t.Fatalf("operaciones: %+v", m.Operaciones)
	}
}

func TestCmpDbmlCambioDeTipoConservaNuloYPredeterminado(t *testing.T) {
	modelo := modeloDeCatalogo(nil)
	modelo[5].Propiedades["tipo"] = "varchar(200)"
	e, dm, pid, c := compararModelo(t, modelo)
	if len(c.Diferencias) != 1 || c.Diferencias[0].Aspecto != "tipo" {
		t.Fatalf("diferencias: %+v", c.Diferencias)
	}
	m := operaciones(t, e, pid, c.ID)
	if len(m.Operaciones) != 1 {
		t.Fatalf("operaciones: %+v", m.Operaciones)
	}
	v := dm.migraciones[m.ID]
	col := v.Objetivo.Tablas[1].Columnas[1]
	if col.Nula || col.Predeterminado != "'x'::text" || v.Operaciones[0].Detalle.Nula {
		t.Fatalf("columna objetivo: %+v, detalle: %+v", col, v.Operaciones[0].Detalle)
	}
	if len(v.Objetivo.Tablas[1].Restricciones) != 2 || len(v.Objetivo.Tablas[1].Foraneas) != 1 {
		t.Fatalf("restricciones perdidas: %+v", v.Objetivo.Tablas[1])
	}
	// Recalcular contra el mismo modelo no marca la migración como anterior.
	r, err := e.c.Migraciones.Obtener(RefMigracionDTO{ProyectoID: pid, MigracionID: m.ID})
	if err != nil || v.OperacionesAnteriores {
		t.Fatalf("anterior = %+v, %v", r, err)
	}
}

func TestCmpDbmlRenombradoConIndiceYForanea(t *testing.T) {
	e, _, pid, c := compararModelo(t, modeloDeCatalogo(map[string]string{"nombre": "razon", "pais": "pais_id"}))
	var tipos []string
	for _, d := range c.Diferencias {
		tipos = append(tipos, d.Tipo+" "+d.ElementoTipo)
	}
	if strings.Join(tipos, ",") != "renombrado columna,renombrado columna" {
		t.Fatalf("diferencias: %v %+v", tipos, c.Diferencias)
	}
	for _, o := range operaciones(t, e, pid, c.ID).Operaciones {
		t.Fatalf("sin confirmar no hay operaciones: %+v", o)
	}
}

// El informe de la migración dice qué no se comparó.
func TestCmpDbmlInformeDeclaraLoNoComparado(t *testing.T) {
	modelo := modeloDeCatalogo(nil)
	modelo = append(modelo, elm("cliente.alta", "columna", "tabla:public.cliente", "alta", "tipo", "integer", "nula", "true", "posicion", "4"))
	e, _, pid, c := compararModelo(t, modelo)
	m := operaciones(t, e, pid, c.ID)
	g, err := e.c.Migraciones.Generar(GenerarDTO{ProyectoID: pid, MigracionID: m.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range g.Archivos {
		if a.Tipo == "informe" {
			if !strings.Contains(a.Contenido, "No comparado") {
				t.Fatalf("informe: %s", a.Contenido)
			}
			return
		}
	}
	t.Fatalf("sin informe: %+v", g.Archivos)
}

// Con un documento y un catálogo reales (corpus de 014), recién importado.
func TestCmpDbmlDosLadosReales(t *testing.T) {
	x := nuevoTresBandas(t)
	r, err := x.cmp.Comparar(CompararDTO{ProyectoID: x.proyecto, Origen: OrigenDTO{Tipo: "documento", DocumentoID: x.doc.ID},
		Destino: OrigenDTO{Tipo: "conexion", ConexionID: "c1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !r.SinDiferencias {
		t.Fatalf("diferencias: %+v", r.Diferencias)
	}
}

func tipos(c ComparacionDTO) string {
	var r []string
	for _, d := range c.Diferencias {
		r = append(r, strings.Join(strings.Fields(d.Tipo+" "+d.ElementoTipo+" "+d.Aspecto), " "))
	}
	slices.Sort(r)
	return strings.Join(r, ",")
}

// Paso 2: lo escrito en el modelo sí se compara.
func TestCmpDbmlComparaLoEscrito(t *testing.T) {
	modelo := modeloDeCatalogo(nil)
	modelo[5].Propiedades["nula"] = "true"          // [null] escrito
	modelo[5].Propiedades["predeterminado"] = "'y'" // default: 'y'
	modelo = append(modelo,
		elm("indice:public.cliente.ix_nombre", "indice", "tabla:public.cliente", "ix_nombre", "columnas", "nombre,pais", "unico", "false"),
		elm("unica:public.cliente.pais", "unica", "tabla:public.cliente", "uq_cliente_pais", "columnas", "pais"))
	e, _, pid, c := compararModelo(t, modelo)
	if got := tipos(c); got != "alta indice,alta unica,cambio columna nula,cambio columna predeterminado" {
		t.Fatalf("diferencias: %s", got)
	}
	m := operaciones(t, e, pid, c.ID)
	for _, o := range m.Operaciones {
		if o.Destructiva {
			t.Fatalf("destructiva: %+v", o)
		}
	}
	if len(m.Operaciones) != 4 {
		t.Fatalf("operaciones: %+v", m.Operaciones)
	}
}

func TestCmpDbmlEquivalenteNoEsDiferencia(t *testing.T) {
	modelo := modeloDeCatalogo(nil)
	modelo[5].Propiedades["nula"] = "false"
	modelo[5].Propiedades["predeterminado"] = "'x'"
	modelo = append(modelo,
		// Mismo nombre que en la base y sin «unique».
		elm("indice:public.cliente.ix_pais", "indice", "tabla:public.cliente", "ix_pais", "columnas", "pais", "unico", "false"),
		elm("unica:public.cliente.nombre", "unica", "tabla:public.cliente", "uq_cliente_nombre", "columnas", "nombre"),
		// Otro nombre sobre columnas ya indexadas: no se repite.
		elm("indice:public.cliente.ix_otro", "indice", "tabla:public.cliente", "ix_otro", "columnas", "pais", "unico", "false"))
	_, _, _, c := compararModelo(t, modelo)
	if !c.SinDiferencias {
		t.Fatalf("diferencias: %+v", c.Diferencias)
	}
}

// Una columna quitada del modelo arrastra el índice que la usa.
func TestCmpDbmlColumnaQuitadaArrastraSuIndice(t *testing.T) {
	modelo := slices.DeleteFunc(modeloDeCatalogo(nil), func(x diff.Elemento) bool {
		return x.Nombre == "pais" && x.Tipo == "columna" || x.Tipo == "foranea"
	})
	_, _, _, c := compararModelo(t, modelo)
	if got := tipos(c); got != "baja columna,baja foranea,baja indice" {
		t.Fatalf("diferencias: %s", got)
	}
}

// Con el modelo como estado actual, lo que no escribe no se crea.
func TestCmpDbmlComoDestinoNoCreaNada(t *testing.T) {
	e, dm, pid := entornoMig(t)
	dm.Origen = func(_ context.Context, _ string, o OrigenDTO) (OrigenLeido, error) {
		if o.Tipo == "conexion" {
			return OrigenLeido{Instantanea: diff.Instantanea{Elementos: catalogoRico()}, Motor: "postgres"}, nil
		}
		return OrigenLeido{Instantanea: diff.Instantanea{Elementos: modeloDeCatalogo(nil)}, Modelo: true}, nil
	}
	c, err := e.c.Comparacion.Comparar(CompararDTO{ProyectoID: pid, Origen: OrigenDTO{Tipo: "conexion", ConexionID: "c"}, Destino: OrigenDTO{Tipo: "documento", DocumentoID: "d"}})
	if err != nil || !c.SinDiferencias {
		t.Fatalf("%+v %v", c.Diferencias, err)
	}
}

// Entre dos modelos, escribir es un cambio y dejar de escribir no lo es.
func TestCmpDbmlEntreModelos(t *testing.T) {
	for _, escribe := range []bool{true, false} {
		e, dm, pid := entornoMig(t)
		rico := modeloDeCatalogo(nil)
		rico[5].Propiedades["nula"] = "false"
		rico = append(rico, elm("indice:public.cliente.ix", "indice", "tabla:public.cliente", "ix", "columnas", "pais", "unico", "false"))
		nuevo, actual := rico, modeloDeCatalogo(nil)
		if !escribe {
			nuevo, actual = actual, nuevo
		}
		dm.Origen = func(_ context.Context, _ string, o OrigenDTO) (OrigenLeido, error) {
			x := actual
			if o.DocumentoID == "nuevo" {
				x = nuevo
			}
			return OrigenLeido{Instantanea: diff.Instantanea{Elementos: x}, Modelo: true}, nil
		}
		c, err := e.c.Comparacion.Comparar(CompararDTO{ProyectoID: pid, Origen: OrigenDTO{Tipo: "documento", DocumentoID: "nuevo"}, Destino: OrigenDTO{Tipo: "documento", DocumentoID: "actual"}})
		if err != nil {
			t.Fatal(err)
		}
		quiere := ""
		if escribe {
			quiere = "alta indice,cambio columna nula"
		}
		if got := tipos(c); got != quiere {
			t.Fatalf("escribe=%v: %q", escribe, got)
		}
	}
}

// Escribir algo en el modelo después de preparar deja la migración rehecha.
func TestCmpDbmlEscribirDespuesRehaceOperaciones(t *testing.T) {
	modelo := modeloDeCatalogo(nil)
	e, _, pid, c := compararModelo(t, modelo)
	m := operaciones(t, e, pid, c.ID)
	modelo[5].Propiedades["nula"] = "true"
	r, err := e.c.Migraciones.Obtener(RefMigracionDTO{ProyectoID: pid, MigracionID: m.ID})
	if err != nil || len(r.Operaciones) != 1 || r.Operaciones[0].Tipo != "cambiar-nulidad" {
		t.Fatalf("%+v %v", r.Operaciones, err)
	}
}

func TestMismoPredeterminado(t *testing.T) {
	for _, x := range [][2]string{{"'x'", "'x'::text"}, {"'x'", "x"}, {"'x'", "(N'x')"}, {"0", "((0))"}, {"1.5", "1.50"}, {"true", "((1))"},
		{"false", "b'0'"}, {"now()", "NOW()"}, {"current_timestamp", "current_timestamp()"}, {"'it''s'", "'it''s'::character varying(20)"},
		{"", "NULL::character varying"}, {"", ""}} {
		if !mismoPredeterminado(x[0], x[1]) {
			t.Errorf("%q y %q son equivalentes", x[0], x[1])
		}
	}
	for _, x := range [][2]string{{"'x'", "'X'::text"}, {"'x'", "'y'"}, {"0", "1"}, {"'x'", ""}, {"", "0"}, {"''", ""}, {"now()", "getdate()"}, {"1", "true_x"}} {
		if mismoPredeterminado(x[0], x[1]) {
			t.Errorf("%q y %q no son equivalentes", x[0], x[1])
		}
	}
}

// La instantánea de un DBML lleva solo lo escrito.
func TestInstantaneaDeDbmlSoloLoEscrito(t *testing.T) {
	m, _, err := analizadorDBML(t).Analizar(context.Background(), `Table t {
  id int [pk]
  a int
  b int [null]
  c varchar [not null, default: 'x']
  d bool [default: true, unique]
  e int [default: null]
  f timestamp [default: `+"`now()`"+`]

  indexes {
    (a, b) [unique]
    a [name: 'ix_a']
    (b, c)
    (a, `+"`lower(c)`"+`) [name: 'ix_expr']
  }
}
`)
	if err != nil || m == nil {
		t.Fatal(err)
	}
	var got []string
	for _, x := range InstantaneaDeEsquema(m.Esquema()).Elementos {
		if x.Tipo == "tabla" || x.Tipo == "clave" {
			continue
		}
		s := x.Tipo + " " + x.Nombre
		for _, k := range []string{"nula", "predeterminado", "columnas", "unico"} {
			if v, ok := x.Propiedades[k]; ok {
				s = strings.Join([]string{s, k + "=" + v}, " ")
			}
		}
		got = append(got, s)
	}
	quiere := []string{"columna id", "columna a", "columna b nula=true", "columna c nula=false predeterminado='x'",
		"columna d predeterminado=true", "columna e predeterminado=", "columna f predeterminado=now()",
		"unica uq_t_d columnas=d", "unica uq_t_a_b columnas=a,b", "indice ix_a columnas=a unico=false",
		"indice ix_t_b_c columnas=b,c unico=false", "indice ix_expr columnas=a,lower(c) unico=false"}
	if strings.Join(got, "|") != strings.Join(quiere, "|") {
		t.Fatalf("instantánea: %s", strings.Join(got, "|"))
	}
}

// Con un documento y un catálogo reales: dejar de escribir no es un cambio.
func TestCmpDbmlDosLadosRealesSinNotNull(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, " [not null]", "")
	r, err := x.cmp.Comparar(CompararDTO{ProyectoID: x.proyecto, Origen: OrigenDTO{Tipo: "documento", DocumentoID: x.doc.ID},
		Destino: OrigenDTO{Tipo: "conexion", ConexionID: "c1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !r.SinDiferencias {
		t.Fatalf("diferencias: %+v", r.Diferencias)
	}
}
