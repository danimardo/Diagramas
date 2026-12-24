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

// modeloDeCatalogo es lo que InstantaneaDeEsquema sabe decir de esa base.
func modeloDeCatalogo(renombrar map[string]string) []diff.Elemento {
	n := func(s string) string {
		if v := renombrar[s]; v != "" {
			return v
		}
		return s
	}
	return []diff.Elemento{
		elm("tabla:public.pais", "tabla", "", "pais"),
		elm("pais.id", "columna", "tabla:public.pais", "id", "tipo", "integer", "nula", "false", "posicion", "1"),
		elm("clave:tabla:public.pais", "clave", "tabla:public.pais", "clave", "columnas", "id"),
		elm("tabla:public.cliente", "tabla", "", "cliente"),
		elm("cliente.id", "columna", "tabla:public.cliente", "id", "tipo", "integer", "nula", "false", "posicion", "1"),
		elm("cliente."+n("nombre"), "columna", "tabla:public.cliente", n("nombre"), "tipo", "text", "nula", "true", "posicion", "2"),
		elm("cliente."+n("pais"), "columna", "tabla:public.cliente", n("pais"), "tipo", "integer", "nula", "true", "posicion", "3"),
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
	for _, x := range []string{"vistas", "indices", "unicas", "nulabilidad", "predeterminados", "accionesForaneas"} {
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
