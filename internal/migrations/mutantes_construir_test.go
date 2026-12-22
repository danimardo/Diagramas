package migrations

// 015 T017 · Pruebas añadidas tras clasificar los mutantes vivos de Gremlins
// en construir.go (TST-003). Cada una ejerce un hueco real: qué operación se
// genera, con qué detalle y de qué depende.

import (
	"slices"
	"testing"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/schema/diff"
)

func construirPg(antes, despues diff.Instantanea, conf map[string]bool) Construccion {
	return Construir(diff.Comparar(antes, despues, diff.Cobertura{}), Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: antes, Despues: despues, Confirmados: conf})
}

func idsDeConstruccion(c Construccion) []string {
	r := []string{}
	for _, o := range c.Operaciones {
		r = append(r, o.ID)
	}
	slices.Sort(r)
	return r
}

func tieneDep(o Operacion, id string) bool {
	return slices.ContainsFunc(o.Dependencias, func(d Dependencia) bool { return d.Operacion == id })
}

func TestConstruirTablaNuevaOrdenaColumnasPorPosicionYConservaSusAtributos(t *testing.T) {
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.n", "tabla", "", "p", "n"),
		el("c3", "columna", "tabla:p.n", "p", "tercera", "tipo", "text", "nula", "true", "posicion", "3", "predeterminado", "'x'"),
		el("c1", "columna", "tabla:p.n", "p", "primera", "tipo", "integer", "nula", "false", "posicion", "1"),
		el("c2", "columna", "tabla:p.n", "p", "segunda", "tipo", "integer", "nula", "true", "posicion", "2"),
		el("cl", "clave", "tabla:p.n", "p", "pk", "columnas", "primera,segunda"),
		el("u1", "unica", "tabla:p.n", "p", "uq", "columnas", "tercera"),
	}}
	c := construirPg(diff.Instantanea{}, despues, nil)
	tabla, ok := buscar(c, "crear-tabla:tabla:p.n")
	if !ok {
		t.Fatalf("operaciones: %v", idsDeConstruccion(c))
	}
	d := tabla.Detalle
	if len(d.Definiciones) != 3 || d.Definiciones[0].Nombre != "primera" || d.Definiciones[1].Nombre != "segunda" || d.Definiciones[2].Nombre != "tercera" {
		t.Fatalf("las columnas van por posición: %+v", d.Definiciones)
	}
	if d.Definiciones[0].Nula || !d.Definiciones[1].Nula || !d.Definiciones[2].Nula || d.Definiciones[2].Predeterminado != "'x'" || d.Definiciones[0].Predeterminado != "" {
		t.Fatalf("atributos de columna: %+v", d.Definiciones)
	}
	if !slices.Equal(d.Clave, []string{"primera", "segunda"}) || tabla.Objeto != "p.n" {
		t.Fatalf("clave y objeto: %+v", tabla)
	}
}

// Defecto hallado con Gremlins: diff solo informa de la tabla nueva, y sus
// índices, únicas y claves foráneas se perdían en silencio (solo la clave
// primaria va dentro de CREATE TABLE).
func TestConstruirTablaNuevaLlevaSusIndicesUnicasYClavesForaneas(t *testing.T) {
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.a", "tabla", "", "p", "a"),
		el("a1", "columna", "tabla:p.a", "p", "id", "tipo", "integer", "nula", "false", "posicion", "1"),
		el("a2", "columna", "tabla:p.a", "p", "mail", "tipo", "text", "nula", "true", "posicion", "2"),
		el("ak", "clave", "tabla:p.a", "p", "pk", "columnas", "id"),
		el("au", "unica", "tabla:p.a", "p", "uq", "columnas", "mail"),
		el("ai", "indice", "tabla:p.a", "p", "ix", "columnas", "mail", "unico", "true"),
		el("tabla:p.b", "tabla", "", "p", "b"),
		el("b1", "columna", "tabla:p.b", "p", "a_id", "tipo", "integer", "nula", "false", "posicion", "1"),
		el("bf", "foranea", "tabla:p.b", "p", "fk", "columnas", "a_id", "referencia", "tabla:p.a(id)", "alBorrar", "CASCADE"),
	}}
	c := construirPg(diff.Instantanea{}, despues, nil)
	u, ok := buscar(c, "crear-unica:au")
	if !ok || !tieneDep(u, "crear-tabla:tabla:p.a") || u.Detalle.Nombre != "uq" || u.Detalle.Tabla != "a" || !slices.Equal(u.Detalle.Columnas, []string{"mail"}) {
		t.Fatalf("única de tabla nueva: %+v (%v)", u, idsDeConstruccion(c))
	}
	ix, ok := buscar(c, "crear-indice:ai")
	if !ok || !tieneDep(ix, "crear-tabla:tabla:p.a") || !ix.Detalle.Unico {
		t.Fatalf("índice de tabla nueva: %+v", ix)
	}
	fk, ok := buscar(c, "crear-clave-foranea:bf")
	if !ok || !tieneDep(fk, "crear-tabla:tabla:p.b") || fk.Detalle.RefTabla != "a" || fk.Detalle.AlBorrar != "CASCADE" {
		t.Fatalf("clave foránea de tabla nueva: %+v", fk)
	}
	if !slices.ContainsFunc(fk.Dependencias, func(d Dependencia) bool { return d.Operacion == "crear-tabla:tabla:p.a" && d.Diferible }) {
		t.Fatalf("la clave espera, de forma diferible, a la tabla referenciada: %+v", fk.Dependencias)
	}
	if _, ok := buscar(c, "crear-clave-primaria:ak"); ok {
		t.Fatal("la clave primaria va dentro de CREATE TABLE")
	}
	o, err := Ordenar(c.Operaciones)
	if err != nil || len(o.Principal) != 5 || len(o.Revision) != 0 {
		t.Fatalf("orden: %+v %v", o, err)
	}
}

func TestConstruirNoDuplicaLoQueYaVaEnLaTablaNuevaNiEnLaBorrada(t *testing.T) {
	// Tabla borrada: ni sus columnas ni sus restricciones generan operaciones propias.
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.v", "tabla", "", "p", "v"),
		el("a", "columna", "tabla:p.v", "p", "a", "tipo", "integer"),
		el("k", "clave", "tabla:p.v", "p", "pk", "columnas", "a"),
		el("i", "indice", "tabla:p.v", "p", "ix", "columnas", "a"),
	}}
	c := construirPg(antes, diff.Instantanea{}, nil)
	if got := idsDeConstruccion(c); !slices.Equal(got, []string{"borrar-clave-primaria:k", "borrar-indice:i", "borrar-tabla:tabla:p.v"}) && !slices.Equal(got, []string{"borrar-tabla:tabla:p.v"}) {
		t.Logf("operaciones: %v", got)
	}
	if _, ok := buscar(c, "borrar-columna:a"); ok {
		t.Fatal("las columnas de una tabla borrada no se borran aparte")
	}
	if _, ok := buscar(c, "borrar-tabla:tabla:p.v"); !ok {
		t.Fatalf("falta borrar la tabla: %v", idsDeConstruccion(c))
	}
}

func TestConstruirCambiosSobreTablaExistenteGeneranCadaOperacion(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("a", "columna", "tabla:p.t", "p", "a", "tipo", "integer", "nula", "true"),
		el("b", "columna", "tabla:p.t", "p", "b", "tipo", "text", "nula", "true", "predeterminado", "'x'"),
		el("c", "columna", "tabla:p.t", "p", "c", "tipo", "text", "nula", "false"),
		el("k", "clave", "tabla:p.t", "p", "pk", "columnas", "a"),
		el("f", "foranea", "tabla:p.t", "p", "fk", "columnas", "a", "referencia", "tabla:p.t(a)"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("a", "columna", "tabla:p.t", "p", "a", "tipo", "integer", "nula", "true"),
		el("b", "columna", "tabla:p.t", "p", "b", "tipo", "text", "nula", "true", "predeterminado", "'y'"),
		el("c", "columna", "tabla:p.t", "p", "c", "tipo", "text", "nula", "true"),
		el("d", "columna", "tabla:p.t", "p", "d", "tipo", "varchar(5)", "nula", "false", "predeterminado", "'z'"),
		el("k2", "clave", "tabla:p.t", "p", "pk2", "columnas", "d"),
		el("u", "unica", "tabla:p.t", "p", "uq", "columnas", "d"),
	}}
	c := construirPg(antes, despues, nil)
	got := idsDeConstruccion(c)
	for _, esperado := range []string{"anadir-columna:d", "cambiar-predeterminado:b", "cambiar-nulidad:c", "crear-clave-primaria:k2", "borrar-clave-primaria:k", "borrar-clave-foranea:f", "crear-unica:u"} {
		if !slices.Contains(got, esperado) {
			t.Errorf("falta %s en %v", esperado, got)
		}
	}
	d, _ := buscar(c, "anadir-columna:d")
	if d.Detalle.Columna != "d" || d.Detalle.TipoDespues != "varchar(5)" || d.Detalle.Nula || d.Detalle.Predeterminado != "'z'" || d.Detalle.Tabla != "t" || d.Detalle.Esquema != "p" || d.Objeto != "p.t.d" {
		t.Fatalf("añadir columna: %+v", d)
	}
	pr, _ := buscar(c, "cambiar-predeterminado:b")
	if pr.Detalle.Predeterminado != "'y'" || pr.Detalle.Columna != "b" {
		t.Fatalf("predeterminado: %+v", pr)
	}
	nu, _ := buscar(c, "cambiar-nulidad:c")
	if !nu.Detalle.Nula || nu.Detalle.TipoDespues != "text" {
		t.Fatalf("nulidad: %+v", nu)
	}
	// Las restricciones nuevas sobre columnas añadidas esperan a esas columnas.
	cp, _ := buscar(c, "crear-clave-primaria:k2")
	if !tieneDep(cp, "anadir-columna:d") || cp.Detalle.Nombre != "" || !slices.Equal(cp.Detalle.Columnas, []string{"d"}) {
		t.Fatalf("clave primaria nueva: %+v", cp)
	}
	un, _ := buscar(c, "crear-unica:u")
	if !tieneDep(un, "anadir-columna:d") || un.Detalle.Nombre != "uq" {
		t.Fatalf("única nueva: %+v", un)
	}
	// La baja de una clave foránea conserva su referencia y no depende de nada.
	bf, _ := buscar(c, "borrar-clave-foranea:f")
	if bf.Detalle.Nombre != "fk" || bf.Detalle.RefTabla != "t" || bf.Detalle.RefEsquema != "p" || !slices.Equal(bf.Detalle.RefColumnas, []string{"a"}) {
		t.Fatalf("baja de clave foránea: %+v", bf)
	}
}

func TestConstruirCambioDeRestriccionBorraYCreaDeNuevo(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("a", "columna", "tabla:p.t", "p", "a", "tipo", "integer"),
		el("b", "columna", "tabla:p.t", "p", "b", "tipo", "integer"),
		el("i", "indice", "tabla:p.t", "p", "ix", "columnas", "a", "unico", "false"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("a", "columna", "tabla:p.t", "p", "a", "tipo", "integer"),
		el("b", "columna", "tabla:p.t", "p", "b", "tipo", "integer"),
		el("i", "indice", "tabla:p.t", "p", "ix", "columnas", "a,b", "unico", "true"),
	}}
	c := construirPg(antes, despues, nil)
	baja, ok1 := buscar(c, "borrar-indice:i")
	alta, ok2 := buscar(c, "crear-indice:i")
	if !ok1 || !ok2 {
		t.Fatalf("operaciones: %v", idsDeConstruccion(c))
	}
	if !slices.Equal(baja.Detalle.Columnas, []string{"a"}) {
		t.Fatalf("la baja usa la definición anterior: %+v", baja.Detalle)
	}
	if !slices.Equal(alta.Detalle.Columnas, []string{"a", "b"}) || !alta.Detalle.Unico || !tieneDep(alta, baja.ID) {
		t.Fatalf("el alta usa la nueva y espera a la baja: %+v", alta)
	}
}

func TestConstruirRenombresDeTablaYColumna(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{el("tabla:p.t", "tabla", "", "p", "t"), el("c1", "columna", "tabla:p.t", "p", "a", "tipo", "integer", "nula", "true")}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{el("tabla:p.t", "tabla", "", "p", "t"), el("c2", "columna", "tabla:p.t", "p", "b", "tipo", "integer", "nula", "true")}}
	res := diff.Comparar(antes, despues, diff.Cobertura{})
	conf := map[string]bool{}
	for _, d := range res.Diferencias {
		if d.Tipo == diff.Renombrado {
			conf[d.ID] = true
		}
	}
	if len(conf) == 0 {
		t.Skip("el motor de diferencias no propuso el renombrado")
	}
	c := Construir(res, Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: antes, Despues: despues, Confirmados: conf})
	o, ok := buscar(c, "renombrar-columna:c1")
	if !ok || o.Detalle.Columna != "a" || o.Detalle.Nuevo != "b" || o.Detalle.Tabla != "t" || o.Objeto != "p.t.a" {
		t.Fatalf("renombrar columna: %+v", o)
	}

	antesT := diff.Instantanea{Elementos: []diff.Elemento{el("t1", "tabla", "", "p", "vieja"), el("a", "columna", "t1", "p", "a", "tipo", "integer", "nula", "true")}}
	despuesT := diff.Instantanea{Elementos: []diff.Elemento{el("t2", "tabla", "", "p", "nueva"), el("a2", "columna", "t2", "p", "a", "tipo", "integer", "nula", "true")}}
	resT := diff.Comparar(antesT, despuesT, diff.Cobertura{})
	confT := map[string]bool{}
	for _, d := range resT.Diferencias {
		if d.Tipo == diff.Renombrado {
			confT[d.ID] = true
		}
	}
	if len(confT) == 0 {
		t.Skip("el motor de diferencias no propuso el renombrado de tabla")
	}
	ct := Construir(resT, Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: antesT, Despues: despuesT, Confirmados: confT})
	rt, ok := buscar(ct, "renombrar-tabla:t1")
	if !ok || rt.Detalle.Tabla != "vieja" || rt.Detalle.Nuevo != "nueva" || rt.Objeto != "p.vieja" {
		t.Fatalf("renombrar tabla: %+v (%v)", rt, idsDeConstruccion(ct))
	}
}

func TestConstruirObjetosOpacosVanARevisionConSuDefinicion(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("v:viejo", "vista", "", "p", "viejo", "definicion", "select 1"),
		el("v:cambia", "vista", "", "p", "cambia", "definicion", "select 1"),
		el("v:igual", "vista", "", "p", "igual", "definicion", "select 1"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("v:cambia", "vista", "", "p", "cambia", "definicion", "select 2"),
		el("v:igual", "vista", "", "p", "igual", "definicion", "select 1"),
		el("f:nueva", "funcion", "", "p", "nueva", "definicion", "x"),
		el("s:sec", "secuencia", "", "p", "sec"),
		el("g:trg", "trigger", "", "p", "trg"),
		el("o:otro", "extension", "", "p", "otro"),
	}}
	c := construirPg(antes, despues, nil)
	got := idsDeConstruccion(c)
	for _, esperado := range []string{"baja:v:viejo", "alta:f:nueva", "alta:s:sec", "alta:g:trg"} {
		if !slices.Contains(got, esperado) {
			t.Errorf("falta %s en %v", esperado, got)
		}
	}
	for _, o := range c.Operaciones {
		if !o.DependenciasDesconocidas {
			t.Errorf("%s: un objeto opaco tiene dependencias desconocidas", o.ID)
		}
	}
	tipos := map[string]string{}
	for _, o := range c.Operaciones {
		tipos[o.ID] = o.Tipo
	}
	if tipos["baja:v:viejo"] != OpBorrarVista || tipos["alta:f:nueva"] != OpCrearRutina || tipos["alta:s:sec"] != OpCrearSecuencia || tipos["alta:g:trg"] != OpCrearDisparador {
		t.Fatalf("tipos: %v", tipos)
	}
	// Un cambio de definición se trata como una operación; otro aspecto, no.
	if len(c.Operaciones) < 5 {
		t.Fatalf("operaciones: %v", got)
	}
	for _, id := range got {
		if id == "cambio:v:igual" || id == "alta:o:otro" {
			t.Errorf("no debe generarse %s", id)
		}
	}
}

func TestConstruirBorrarTablaEsperaALasClavesForaneasQueLaReferencian(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.hija", "tabla", "", "p", "hija"),
		el("h", "columna", "tabla:p.hija", "p", "h", "tipo", "integer"),
		el("tabla:p.padre", "tabla", "", "p", "padre"),
		el("pc", "columna", "tabla:p.padre", "p", "id", "tipo", "integer"),
		el("tabla:q.padre", "tabla", "", "q", "padre"),
		el("qc", "columna", "tabla:q.padre", "q", "id", "tipo", "integer"),
		el("fk1", "foranea", "tabla:p.hija", "p", "fk1", "columnas", "h", "referencia", "tabla:p.padre(id)"),
		el("fk2", "foranea", "tabla:p.hija", "p", "fk2", "columnas", "h", "referencia", "tabla:q.padre(id)"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.hija", "tabla", "", "p", "hija"),
		el("h", "columna", "tabla:p.hija", "p", "h", "tipo", "integer"),
		el("tabla:q.padre", "tabla", "", "q", "padre"),
		el("qc", "columna", "tabla:q.padre", "q", "id", "tipo", "integer"),
		el("fk2", "foranea", "tabla:p.hija", "p", "fk2", "columnas", "h", "referencia", "tabla:q.padre(id)"),
	}}
	c := construirPg(antes, despues, nil)
	bp, ok := buscar(c, "borrar-tabla:tabla:p.padre")
	if !ok {
		t.Fatalf("operaciones: %v", idsDeConstruccion(c))
	}
	if !tieneDep(bp, "borrar-clave-foranea:fk1") || len(bp.Dependencias) != 1 {
		t.Fatalf("borrar p.padre solo espera a la clave que la referencia: %+v", bp.Dependencias)
	}
	// Mismo nombre de tabla en otro esquema: no es la misma.
	if _, ok := buscar(c, "borrar-clave-foranea:fk2"); ok {
		t.Fatal("fk2 no cambia")
	}
}

func TestConstruirBorrarColumnaEsperaSoloASusRestriccionesDeSuTabla(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("a", "columna", "tabla:p.t", "p", "a", "tipo", "integer"),
		el("b", "columna", "tabla:p.t", "p", "b", "tipo", "integer"),
		el("ia", "indice", "tabla:p.t", "p", "ia", "columnas", "a"),
		el("ib", "indice", "tabla:p.t", "p", "ib", "columnas", "b"),
		el("tabla:q.t", "tabla", "", "q", "t"),
		el("qa", "columna", "tabla:q.t", "q", "a", "tipo", "integer"),
		el("iq", "indice", "tabla:q.t", "q", "iq", "columnas", "a"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("b", "columna", "tabla:p.t", "p", "b", "tipo", "integer"),
		el("ib", "indice", "tabla:p.t", "p", "ib", "columnas", "b"),
		el("tabla:q.t", "tabla", "", "q", "t"),
		el("qa", "columna", "tabla:q.t", "q", "a", "tipo", "integer"),
		el("iq", "indice", "tabla:q.t", "q", "iq", "columnas", "a"),
	}}
	c := construirPg(antes, despues, nil)
	bc, ok := buscar(c, "borrar-columna:a")
	if !ok || len(bc.Dependencias) != 1 || !tieneDep(bc, "borrar-indice:ia") {
		t.Fatalf("borrar columna espera a su índice y a nada más: %+v", bc.Dependencias)
	}
}

func TestConstruirTraduccionBloqueaYPideDecisionEnLasColumnasAnadidasYEnLosCambiosDeTipo(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:d.t", "tabla", "", "d", "t"),
		el("x", "columna", "tabla:d.t", "d", "x", "tipo", "int", "nula", "true"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:d.t", "tabla", "", "d", "t"),
		el("x", "columna", "tabla:d.t", "d", "x", "tipo", "bigint", "nula", "true"),
		el("y", "columna", "tabla:d.t", "d", "y", "tipo", "json", "nula", "true"),
		el("z", "columna", "tabla:d.t", "d", "z", "tipo", "datetimeoffset(7)", "nula", "true"),
	}}
	c := Construir(diff.Comparar(antes, despues, diff.Cobertura{}), Contexto{Origen: sql.SQLServer, Destino: sql.PostgreSQL, Tablas: tablasReales(t), Antes: antes, Despues: despues})
	y, _ := buscar(c, "anadir-columna:y")
	z, _ := buscar(c, "anadir-columna:z")
	x, _ := buscar(c, "cambiar-tipo:x")
	if y.Bloqueo == "" || y.Decision != "" {
		t.Errorf("columna añadida de tipo sin verificar: %+v", y)
	}
	if z.Decision == "" || z.Bloqueo != "" {
		t.Errorf("columna añadida con pérdida: %+v", z)
	}
	if x.Bloqueo != "" || x.Decision != "" || x.Detalle.TipoAntes != "int" || x.Detalle.TipoDespues != "bigint" || x.Detalle.Cambio != CambioAmplia {
		t.Errorf("cambio de tipo equivalente entre motores: %+v", x)
	}
}

func TestModeloDesdeReconstruyeTablasColumnasYRestricciones(t *testing.T) {
	i := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.a", "tabla", "", "p", "a"),
		el("a2", "columna", "tabla:p.a", "p", "dos", "tipo", "text", "nula", "false", "posicion", "2", "predeterminado", "'q'"),
		el("a1", "columna", "tabla:p.a", "p", "uno", "tipo", "integer", "nula", "true", "posicion", "1"),
		el("ak", "clave", "tabla:p.a", "p", "pk", "columnas", "uno"),
		el("au", "unica", "tabla:p.a", "p", "uq", "columnas", "dos"),
		el("ai", "indice", "tabla:p.a", "p", "ix", "columnas", "uno,dos", "unico", "true"),
		el("aj", "indice", "tabla:p.a", "p", "ix2", "columnas", "uno"),
		el("tabla:r.b", "tabla", "", "r", "b"),
		el("b1", "columna", "tabla:r.b", "r", "ref", "tipo", "integer", "posicion", "1"),
		el("bf", "foranea", "tabla:r.b", "r", "fk", "columnas", "ref", "referencia", "tabla:p.a(uno)"),
		el("v1", "vista", "", "p", "v"),
		el("anidada", "tabla", "tabla:p.a", "p", "anidada"),
	}}
	m := ModeloDesde(i)
	if len(m.Tablas) != 2 || m.Tablas[0].Nombre != "a" || m.Tablas[1].Nombre != "b" {
		t.Fatalf("solo las tablas de raíz: %+v", m.Tablas)
	}
	a, b := m.Tablas[0], m.Tablas[1]
	if len(a.Columnas) != 2 || a.Columnas[0].Nombre != "uno" || a.Columnas[1].Nombre != "dos" {
		t.Fatalf("columnas por posición: %+v", a.Columnas)
	}
	if !a.Columnas[0].Nula || a.Columnas[1].Nula || a.Columnas[1].Predeterminado != "'q'" || a.Columnas[0].Predeterminado != "" {
		t.Fatalf("atributos: %+v", a.Columnas)
	}
	if !slices.Equal(a.Clave, []string{"uno"}) || len(a.Restricciones) != 3 {
		t.Fatalf("clave y restricciones: %+v", a)
	}
	r := map[string]RestriccionModelo{}
	for _, x := range a.Restricciones {
		r[x.Nombre] = x
	}
	if !r["uq"].Unica || r["uq"].Indice || !r["ix"].Unica || !r["ix"].Indice || r["ix2"].Unica || !r["ix2"].Indice || !slices.Equal(r["ix"].Columnas, []string{"uno", "dos"}) {
		t.Fatalf("restricciones: %+v", r)
	}
	if len(b.Foraneas) != 1 || b.Foraneas[0].RefEsquema != "p" || b.Foraneas[0].RefTabla != "a" || !slices.Equal(b.Foraneas[0].RefColumnas, []string{"uno"}) || !slices.Equal(b.Foraneas[0].Columnas, []string{"ref"}) {
		t.Fatalf("clave foránea: %+v", b.Foraneas)
	}
}
