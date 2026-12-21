package migrations

// 015 · Las partes de una tabla nueva (índices, únicas y claves foráneas) no se
// duplican si la comparación ya las informa, y en SQLite nunca salen como SQL
// no válido ni se omiten en silencio.

import (
	"strings"
	"testing"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/schema/diff"
)

func instantaneaTablaNueva() diff.Instantanea {
	return diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.a", "tabla", "", "p", "a"),
		el("a1", "columna", "tabla:p.a", "p", "id", "tipo", "integer", "nula", "false", "posicion", "1"),
		el("a2", "columna", "tabla:p.a", "p", "mail", "tipo", "text", "nula", "true", "posicion", "2"),
		el("ai", "indice", "tabla:p.a", "p", "ix", "columnas", "mail"),
		el("au", "unica", "tabla:p.a", "p", "uq", "columnas", "mail"),
		el("af", "foranea", "tabla:p.a", "p", "fk", "columnas", "id", "referencia", "tabla:p.a(id)"),
	}}
}

func contar(c Construccion, id string) int {
	n := 0
	for _, o := range c.Operaciones {
		if o.ID == id {
			n++
		}
	}
	return n
}

func TestNoSeDuplicanLasPartesDeUnaTablaNuevaSiLaComparacionYaLasInforma(t *testing.T) {
	despues := instantaneaTablaNueva()
	base := diff.Comparar(diff.Instantanea{}, despues, diff.Cobertura{})
	// La comparación informa además, por su cuenta, el índice y la clave foránea.
	informadas := diff.Resultado{Diferencias: append([]diff.Diferencia{}, base.Diferencias...)}
	for _, id := range []string{"ai", "af"} {
		for _, e := range despues.Elementos {
			if e.ID == id {
				e := e
				informadas.Diferencias = append(informadas.Diferencias, diff.Diferencia{Tipo: diff.Alta, Objeto: e.ID, Despues: &e})
			}
		}
	}
	for nombre, res := range map[string]diff.Resultado{"comparar": base, "ya informadas": informadas} {
		c := Construir(res, Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: diff.Instantanea{}, Despues: despues})
		for _, id := range []string{"crear-indice:ai", "crear-unica:au", "crear-clave-foranea:af", "crear-tabla:tabla:p.a"} {
			if n := contar(c, id); n != 1 {
				t.Errorf("%s: %s aparece %d veces: %v", nombre, id, n, idsDeConstruccion(c))
			}
		}
	}
	// Con vínculos elegidos por la persona (tabla renombrada), no hay tabla nueva y no se añade nada.
	antes := diff.Instantanea{Elementos: []diff.Elemento{el("tabla:p.vieja", "tabla", "", "p", "vieja"), el("v1", "columna", "tabla:p.vieja", "p", "id", "tipo", "integer", "nula", "false")}}
	res := diff.CompararVinculado(antes, despues, diff.Cobertura{}, map[string]string{"tabla:p.vieja": "tabla:p.a"})
	c := Construir(res, Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: antes, Despues: despues, Confirmados: confirmados(res)})
	ids := map[string]int{}
	for _, o := range c.Operaciones {
		ids[o.ID]++
	}
	for id, n := range ids {
		if n != 1 {
			t.Errorf("vinculado: %s aparece %d veces", id, n)
		}
	}
	if _, nueva := ids["crear-tabla:tabla:p.a"]; nueva {
		t.Errorf("una tabla vinculada no se crea: %v", ids)
	}
	// Las vistas nuevas no generan operaciones de partes.
	conVista := diff.Instantanea{Elementos: append(instantaneaTablaNueva().Elementos, el("v:v", "vista", "", "p", "v", "definicion", "select 1"))}
	c = construirPg(diff.Instantanea{}, conVista, nil)
	for _, id := range idsDeConstruccion(c) {
		if contar(c, id) != 1 {
			t.Errorf("%s repetido", id)
		}
	}
}

func confirmados(res diff.Resultado) map[string]bool {
	r := map[string]bool{}
	for _, d := range res.Diferencias {
		if d.Tipo == diff.Renombrado {
			r[d.ID] = true
		}
	}
	return r
}

func TestSQLiteNuncaEmiteUnaRestriccionNoValidaDeUnaTablaNueva(t *testing.T) {
	despues := instantaneaTablaNueva()
	c := Construir(diff.Comparar(diff.Instantanea{}, despues, diff.Cobertura{}), Contexto{Origen: sql.SQLite, Destino: sql.SQLite, Antes: diff.Instantanea{}, Despues: despues})
	g, err := Generar(Solicitud{Documento: "d", Motor: sql.SQLite, Version: "3.46", Estrategia: EstrategiaNinguna, Modalidad: ModalidadUnico,
		Operaciones: c.Operaciones, Tablas: tablasReales(t), Instantanea: instante, Ahora: ahora, ConjuntoID: "c", Autorizacion: Autorizacion{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range g.Archivos {
		if a.Tipo == ArchivoPrincipal && (strings.Contains(a.Contenido, "ADD CONSTRAINT") || strings.Contains(a.Contenido, "FOREIGN KEY")) {
			t.Fatalf("SQLite no admite ALTER TABLE ADD CONSTRAINT:\n%s", a.Contenido)
		}
	}
	rm := archivo(g, ArchivoRevisionManual)
	if len(rm) != 1 || !strings.Contains(rm[0].Contenido, "sin-equivalente-directo") || !strings.Contains(rm[0].Contenido, "crear-unica:au") || !strings.Contains(rm[0].Contenido, "crear-clave-foranea:af") {
		t.Fatalf("la única y la clave foránea van a revisión manual con motivo: %+v", rm)
	}
	if p := archivo(g, ArchivoPrincipal); len(p) != 1 || !strings.Contains(p[0].Contenido, "CREATE TABLE") || !strings.Contains(p[0].Contenido, "CREATE INDEX") {
		t.Fatalf("la tabla y el índice sí van en el principal: %+v", p)
	}
}

func TestBorrarColumnaSoloEsperaARestriccionesDeSuMismaTablaYEsquema(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"), el("pa", "columna", "tabla:p.t", "p", "a", "tipo", "integer"), el("pi", "indice", "tabla:p.t", "p", "ixp", "columnas", "a"),
		el("tabla:q.t", "tabla", "", "q", "t"), el("qa", "columna", "tabla:q.t", "q", "a", "tipo", "integer"), el("qi", "indice", "tabla:q.t", "q", "ixq", "columnas", "a"),
		el("tabla:p.u", "tabla", "", "p", "u"), el("ua", "columna", "tabla:p.u", "p", "a", "tipo", "integer"), el("ui", "indice", "tabla:p.u", "p", "ixu", "columnas", "a"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("tabla:q.t", "tabla", "", "q", "t"), el("qa", "columna", "tabla:q.t", "q", "a", "tipo", "integer"),
		el("tabla:p.u", "tabla", "", "p", "u"), el("ua", "columna", "tabla:p.u", "p", "a", "tipo", "integer"),
	}}
	c := construirPg(antes, despues, nil)
	bc, ok := buscar(c, "borrar-columna:pa")
	if !ok || len(bc.Dependencias) != 1 || !tieneDep(bc, "borrar-indice:pi") {
		t.Fatalf("la columna de p.t espera solo a su índice: %+v (%v)", bc.Dependencias, idsDeConstruccion(c))
	}
}

func TestBorrarTablaSoloEsperaALasClavesForaneasQueApuntanAEsaTabla(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.padre", "tabla", "", "p", "padre"), el("pc", "columna", "tabla:p.padre", "p", "id", "tipo", "integer"),
		el("tabla:q.padre", "tabla", "", "q", "padre"), el("qc", "columna", "tabla:q.padre", "q", "id", "tipo", "integer"),
		el("tabla:p.otra", "tabla", "", "p", "otra"), el("oc", "columna", "tabla:p.otra", "p", "id", "tipo", "integer"),
		el("tabla:p.hija", "tabla", "", "p", "hija"), el("hc", "columna", "tabla:p.hija", "p", "h", "tipo", "integer"),
		el("f1", "foranea", "tabla:p.hija", "p", "f1", "columnas", "h", "referencia", "tabla:p.padre(id)"),
		el("f2", "foranea", "tabla:p.hija", "p", "f2", "columnas", "h", "referencia", "tabla:q.padre(id)"),
		el("f3", "foranea", "tabla:p.hija", "p", "f3", "columnas", "h", "referencia", "tabla:p.otra(id)"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:q.padre", "tabla", "", "q", "padre"), el("qc", "columna", "tabla:q.padre", "q", "id", "tipo", "integer"),
		el("tabla:p.otra", "tabla", "", "p", "otra"), el("oc", "columna", "tabla:p.otra", "p", "id", "tipo", "integer"),
		el("tabla:p.hija", "tabla", "", "p", "hija"), el("hc", "columna", "tabla:p.hija", "p", "h", "tipo", "integer"),
	}}
	c := construirPg(antes, despues, nil)
	bp, ok := buscar(c, "borrar-tabla:tabla:p.padre")
	if !ok || len(bp.Dependencias) != 1 || !tieneDep(bp, "borrar-clave-foranea:f1") {
		t.Fatalf("borrar p.padre espera solo a f1: %+v (%v)", bp.Dependencias, idsDeConstruccion(c))
	}
}
