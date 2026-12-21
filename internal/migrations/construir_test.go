package migrations

import (
	"slices"
	"testing"

	"diagramas/internal/interchange/sql"
	"diagramas/internal/schema/diff"
)

func el(id, tipo, padre, esq, nombre string, p ...string) diff.Elemento {
	m := map[string]string{}
	for i := 0; i+1 < len(p); i += 2 {
		m[p[i]] = p[i+1]
	}
	return diff.Elemento{ID: id, Tipo: tipo, Padre: padre, Esquema: esq, Nombre: nombre, Propiedades: m}
}

func buscar(c Construccion, id string) (Operacion, bool) {
	for _, o := range c.Operaciones {
		if o.ID == id {
			return o, true
		}
	}
	return Operacion{}, false
}

func TestConstruirTablaNuevaConClaveForaneaDependiente(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.pedidos", "tabla", "", "p", "pedidos"),
		el("col:p.pedidos.id", "columna", "tabla:p.pedidos", "p", "id", "tipo", "integer", "nula", "false"),
		el("col:p.pedidos.c", "columna", "tabla:p.pedidos", "p", "c", "tipo", "integer", "nula", "true"),
	}}
	despues := diff.Instantanea{Elementos: append(slices.Clone(antes.Elementos),
		el("tabla:p.clientes", "tabla", "", "p", "clientes"),
		el("col:p.clientes.id", "columna", "tabla:p.clientes", "p", "id", "tipo", "integer", "nula", "false", "posicion", "1"),
		el("clave:p.clientes.clave", "clave", "tabla:p.clientes", "p", "clave", "columnas", "id"),
		el("foranea:p.pedidos.fk", "foranea", "tabla:p.pedidos", "p", "fk", "columnas", "c", "referencia", "tabla:p.clientes(id)", "alBorrar", "CASCADE"),
	)}
	res := diff.Comparar(antes, despues, diff.Cobertura{})
	c := Construir(res, Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: antes, Despues: despues})
	tabla, ok1 := buscar(c, "crear-tabla:tabla:p.clientes")
	fk, ok2 := buscar(c, "crear-clave-foranea:foranea:p.pedidos.fk")
	if !ok1 || !ok2 {
		t.Fatalf("operaciones = %+v", c.Operaciones)
	}
	if len(tabla.Detalle.Definiciones) != 1 || !slices.Equal(tabla.Detalle.Clave, []string{"id"}) || tabla.Riesgo != RiesgoBajo {
		t.Fatalf("tabla = %+v", tabla)
	}
	if fk.Detalle.RefTabla != "clientes" || fk.Detalle.AlBorrar != "CASCADE" || len(fk.Dependencias) != 1 || !fk.Dependencias[0].Diferible {
		t.Fatalf("fk = %+v", fk)
	}
	if _, ok := buscar(c, "anadir-columna:col:p.clientes.id"); ok {
		t.Fatal("las columnas de una tabla nueva van en su CREATE TABLE")
	}
	// El orden las deja bien colocadas.
	o, err := Ordenar(c.Operaciones)
	if err != nil || len(o.Principal) != 2 || o.Principal[0].Tipo != OpCrearTabla {
		t.Fatalf("orden = %+v, %v", o, err)
	}
}

func TestConstruirBajasYCambios(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("col:t.a", "columna", "tabla:p.t", "p", "a", "tipo", "varchar(10)", "nula", "true"),
		el("col:t.b", "columna", "tabla:p.t", "p", "b", "tipo", "integer", "nula", "true"),
		el("indice:t.ix", "indice", "tabla:p.t", "p", "ix", "columnas", "b", "unico", "false"),
		el("tabla:p.vieja", "tabla", "", "p", "vieja"),
		el("col:v.a", "columna", "tabla:p.vieja", "p", "a", "tipo", "integer"),
	}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:p.t", "tabla", "", "p", "t"),
		el("col:t.a", "columna", "tabla:p.t", "p", "a", "tipo", "varchar(20)", "nula", "false"),
	}}
	c := Construir(diff.Comparar(antes, despues, diff.Cobertura{}), Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: antes, Despues: despues})
	tipo, ok := buscar(c, "cambiar-tipo:col:t.a")
	if !ok || tipo.Detalle.Cambio != CambioAmplia || tipo.Riesgo != RiesgoMedio {
		t.Fatalf("cambiar-tipo = %+v", tipo)
	}
	if nul, ok2 := buscar(c, "cambiar-nulidad:col:t.a"); !ok2 || nul.Riesgo != RiesgoAlto {
		t.Fatalf("cambiar-nulidad = %+v", nul)
	}
	bc, ok := buscar(c, "borrar-columna:col:t.b")
	if !ok || !bc.Destructiva || !slices.ContainsFunc(bc.Dependencias, func(d Dependencia) bool { return d.Operacion == "borrar-indice:indice:t.ix" }) {
		t.Fatalf("borrar columna debe esperar a su índice: %+v", bc)
	}
	if bt, ok := buscar(c, "borrar-tabla:tabla:p.vieja"); !ok || !bt.Destructiva {
		t.Fatalf("borrar-tabla = %+v", bt)
	}
	if _, ok := buscar(c, "borrar-columna:col:v.a"); ok {
		t.Fatal("las columnas de una tabla borrada no generan operaciones propias")
	}
}

func TestConstruirTraduccionEntreMotores(t *testing.T) {
	antes := diff.Instantanea{}
	despues := diff.Instantanea{Elementos: []diff.Elemento{
		el("tabla:d.a", "tabla", "", "d", "a"),
		el("col:a.id", "columna", "tabla:d.a", "d", "id", "tipo", "bigint", "nula", "false", "posicion", "1"),
		el("tabla:d.b", "tabla", "", "d", "b"),
		el("col:b.x", "columna", "tabla:d.b", "d", "x", "tipo", "tinyint", "nula", "false", "posicion", "1"),
		el("tabla:d.c", "tabla", "", "d", "c"),
		el("col:c.x", "columna", "tabla:d.c", "d", "x", "tipo", "datetimeoffset(7)", "nula", "false", "posicion", "1"),
	}}
	c := Construir(diff.Comparar(antes, despues, diff.Cobertura{}), Contexto{Origen: sql.SQLServer, Destino: sql.PostgreSQL, Tablas: tablasReales(t), Antes: antes, Despues: despues})
	a, _ := buscar(c, "crear-tabla:tabla:d.a")
	b, _ := buscar(c, "crear-tabla:tabla:d.b")
	cc, _ := buscar(c, "crear-tabla:tabla:d.c")
	if a.Bloqueo != "" || a.Decision != "" || a.Detalle.Definiciones[0].Tipo != "bigint" {
		t.Fatalf("verificada y equivalente se aplica sola: %+v", a)
	}
	if b.Bloqueo == "" {
		t.Fatalf("una fila sin verificar bloquea la operación: %+v", b)
	}
	if cc.Decision == "" || cc.Bloqueo != "" {
		t.Fatalf("con pérdida exige decisión explícita: %+v", cc)
	}
	sel := Seleccionar(c.Operaciones, Autorizacion{})
	e := map[string]Estado{}
	for _, x := range sel.Entradas {
		e[x.Operacion.ID] = x.Estado
	}
	if e[a.ID] != EstadoIncluida || e[b.ID] != EstadoRevision || e[cc.ID] != EstadoRevision {
		t.Fatalf("estados = %v", e)
	}
}

func TestConstruirRenombradoSinConfirmarQuedaPendiente(t *testing.T) {
	antes := diff.Instantanea{Elementos: []diff.Elemento{el("tabla:p.t", "tabla", "", "p", "t"), el("c1", "columna", "tabla:p.t", "p", "a", "tipo", "integer", "nula", "true")}}
	despues := diff.Instantanea{Elementos: []diff.Elemento{el("tabla:p.t", "tabla", "", "p", "t"), el("c2", "columna", "tabla:p.t", "p", "b", "tipo", "integer", "nula", "true")}}
	res := diff.Comparar(antes, despues, diff.Cobertura{})
	var ren string
	for _, d := range res.Diferencias {
		if d.Tipo == diff.Renombrado {
			ren = d.ID
		}
	}
	if ren == "" {
		t.Skip("el motor de diferencias no propuso el renombrado")
	}
	c := Construir(res, Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: antes, Despues: despues})
	if len(c.Pendientes) != 1 || len(c.Operaciones) != 0 {
		t.Fatalf("sin confirmar no se genera nada (ni una baja): %+v", c)
	}
	c = Construir(res, Contexto{Origen: sql.PostgreSQL, Destino: sql.PostgreSQL, Antes: antes, Despues: despues, Confirmados: map[string]bool{ren: true}})
	if o, ok := buscar(c, "renombrar-columna:c1"); !ok || o.Detalle.Nuevo != "b" {
		t.Fatalf("confirmado: %+v", c)
	}
}
