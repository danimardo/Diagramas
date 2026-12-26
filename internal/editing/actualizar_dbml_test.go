package editing

import (
	"context"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/schema/diff"
)

// Reglas de «Actualizar el modelo» (015 RF-060b): qué se escribe, con qué
// forma, y qué queda para hacerlo a mano.

const fuenteModelo = `// Modelo de ventas
Table clientes {
  id integer [pk]
  nombre varchar(80) [not null] // nombre fiscal
  apodo varchar(20)
}

Table pedidos {
  id integer [pk]
  cliente_id integer
  estado text

  indexes {
    estado [name: 'ix_estado']
  }
}

Table viejo {
  id integer
}

Ref fk_pedidos: pedidos.cliente_id > clientes.id
`

func objetoE(nombre string) diff.Elemento {
	return diff.Elemento{ID: "tabla:public." + nombre, Tipo: "tabla", Esquema: "public", Nombre: nombre, Propiedades: map[string]string{}}
}

func parteE(tipo, tabla, nombre string, p ...string) diff.Elemento {
	x := diff.Elemento{ID: tipo + ":public." + tabla + "." + nombre, Tipo: tipo, Padre: "tabla:public." + tabla, Esquema: "public", Nombre: nombre, Propiedades: map[string]string{}}
	for i := 0; i+1 < len(p); i += 2 {
		x.Propiedades[p[i]] = p[i+1]
	}
	return x
}

func cambioE(tipo diff.TipoDiferencia, tabla string, e diff.Elemento) CambioCatalogo {
	return CambioCatalogo{ID: string(tipo) + "|" + e.ID, Objeto: e.ID, Tipo: tipo, Elemento: e, Tabla: objetoE(tabla)}
}

func propiedadE(tabla, columna, aspecto, valor string) CambioCatalogo {
	c := cambioE(diff.Cambio, tabla, parteE("columna", tabla, columna))
	c.Aspecto, c.Valor = aspecto, valor
	return c
}

func actualizar(t *testing.T, fuente string, cs ...CambioCatalogo) (string, ActualizacionModelo) {
	t.Helper()
	e, _ := reales(t).Obtener(diagrams.LenguajeDBML)
	r, err := e.(*EditorDBML).ActualizarModelo(context.Background(), fuente, cs)
	if err != nil {
		t.Fatal(err)
	}
	nuevo, err := AplicarCambios(fuente, r.Cambios)
	if err != nil {
		t.Fatal(err)
	}
	return nuevo, r
}

func TestActualizarModeloEscribeCadaCambio(t *testing.T) {
	foranea := parteE("foranea", "pedidos", "fk_pedidos", "columnas", "cliente_id", "referencia", "tabla:public.clientes(id)")
	quitarRef := cambioE(diff.Baja, "pedidos", foranea)
	quitarRef.Referida = objetoE("clientes")
	nueva := cambioE(diff.Alta, "pagos", objetoE("pagos"))
	nueva.Partes = []diff.Elemento{
		parteE("columna", "pagos", "id", "tipo", "integer", "nula", "false", "posicion", "1"),
		parteE("columna", "pagos", "pedido_id", "tipo", "integer", "nula", "true", "posicion", "2"),
		parteE("clave", "pagos", "clave", "columnas", "id"),
		parteE("foranea", "pagos", "fk_pago", "columnas", "pedido_id", "referencia", "tabla:public.pedidos(id)", "alBorrar", "cascada"),
	}
	nueva.Referidas = map[string]diff.Elemento{"tabla:public.pedidos": objetoE("pedidos")}
	baja := cambioE(diff.Baja, "viejo", objetoE("viejo"))
	baja.Partes = []diff.Elemento{parteE("columna", "viejo", "id")}

	nuevo, r := actualizar(t, fuenteModelo,
		nueva, baja, quitarRef,
		cambioE(diff.Baja, "pedidos", parteE("indice", "pedidos", "ix_estado", "columnas", "estado", "unico", "false")),
		cambioE(diff.Alta, "pedidos", parteE("indice", "pedidos", "ix_cliente", "columnas", "cliente_id", "unico", "false")),
		cambioE(diff.Alta, "clientes", parteE("unica", "clientes", "nombre", "columnas", "nombre")),
		cambioE(diff.Alta, "clientes", parteE("columna", "clientes", "alta", "tipo", "date", "nula", "false", "predeterminado", "CURRENT_DATE")),
		cambioE(diff.Baja, "clientes", parteE("columna", "clientes", "apodo")),
		propiedadE("clientes", "nombre", "tipo", "character varying(120)"),
		propiedadE("clientes", "nombre", "nula", "true"),
		propiedadE("pedidos", "estado", "predeterminado", "'abierto'"),
	)
	if len(r.Manuales) != 0 {
		t.Fatalf("manuales: %+v", r.Manuales)
	}
	for _, s := range []string{
		"// Modelo de ventas",
		`nombre "character varying(120)" [null] // nombre fiscal`,
		"  alta date [not null, default: `CURRENT_DATE`]",
		"estado text [default: `'abierto'`]",
		"(cliente_id) [name: 'ix_cliente']",
		"indexes {\n    (nombre) [unique]",
		`Table "public"."pagos"`,
		`Ref fk_pago: pagos.pedido_id > pedidos.id [delete: cascade]`,
	} {
		if !strings.Contains(nuevo, s) {
			t.Errorf("falta %q", s)
		}
	}
	for _, s := range []string{"apodo", "ix_estado", "Table viejo", "fk_pedidos"} {
		if strings.Contains(nuevo, s) {
			t.Errorf("sobra %q", s)
		}
	}
	if t.Failed() {
		t.Log(nuevo)
	}
	if len(r.Aplicados) != 12 {
		t.Fatalf("aplicados %d: %+v", len(r.Aplicados), r.Aplicados)
	}
	for _, a := range r.Aplicados {
		if a.Antes == a.Despues {
			t.Errorf("sin diferencia: %+v", a)
		}
	}
}

func TestActualizarModeloLoDudosoQuedaAMano(t *testing.T) {
	const f = `TablePartial auditoria {
  creado timestamp
}

Enum estado_t {
  abierto
}

Table a {
  id integer [pk]
  e estado_t
  c integer [
    not null
  ]
  d integer [not null /* desde 2020 */]
  x integer
  ~auditoria

  indexes {
    x
  }
}

Table b {
  id integer
  a_id integer [ref: > a.id]
}

Table comentada {
  // no perder
  id integer
}

Table local {
  id integer
  propia integer
}
`
	baja := func(tabla string, columnas ...string) CambioCatalogo {
		c := cambioE(diff.Baja, tabla, objetoE(tabla))
		for _, k := range columnas {
			c.Partes = append(c.Partes, parteE("columna", tabla, k))
		}
		return c
	}
	casos := []struct {
		c      CambioCatalogo
		motivo string
	}{
		{propiedadE("a", "e", "tipo", "text"), ManualEnumeracion},
		{propiedadE("a", "c", "nula", "true"), ManualAjustesEnLineas},
		{propiedadE("a", "d", "nula", "true"), ManualComentarios},
		{propiedadE("a", "id", "nula", "true"), ManualClavePrimaria},
		{propiedadE("a", "creado", "tipo", "date"), ManualTablaParcial},
		{propiedadE("a", "x", "predeterminado", "`"), ManualValorNoEscribible},
		{propiedadE("a", "nada", "tipo", "text"), ManualNoEsta},
		{cambioE(diff.Baja, "a", parteE("columna", "a", "x")), ManualEnUso},
		{baja("a", "id", "e", "c", "d", "x", "creado"), ManualEnUso},
		{baja("comentada", "id"), ManualComentarios},
		{baja("local", "id"), ManualCambiosLocales},
		{cambioE(diff.Renombrado, "a", parteE("columna", "a", "x")), ManualRenombrado},
		{cambioE(diff.Alta, "a", parteE("clave", "a", "clave", "columnas", "x")), ManualClavePrimaria},
		{cambioE(diff.Alta, "v", diff.Elemento{ID: "vista:public.v", Tipo: "vista", Esquema: "public", Nombre: "v"}), ManualNoSeEscribe},
	}
	for _, c := range casos {
		nuevo, r := actualizar(t, f, c.c)
		if nuevo != f || len(r.Cambios) != 0 {
			t.Errorf("%s: escribió\n%s", c.c.ID, nuevo)
		}
		if len(r.Manuales) != 1 || r.Manuales[0].Motivo != c.motivo {
			t.Errorf("%s %s: %+v, quiero %s", c.c.ID, c.c.Aspecto, r.Manuales, c.motivo)
		}
	}
}

// Los finales de línea y los caracteres fuera del plano básico se conservan.
func TestActualizarModeloConservaFinDeLinea(t *testing.T) {
	f := "// 😀 notas\r\nTable t {\r\n  id integer [pk]\r\n}\r\n"
	nuevo, r := actualizar(t, f, cambioE(diff.Alta, "t", parteE("columna", "t", "n", "tipo", "text", "nula", "true")))
	if want := "// 😀 notas\r\nTable t {\r\n  id integer [pk]\r\n  n text\r\n}\r\n"; nuevo != want {
		t.Fatalf("%q %+v", nuevo, r.Manuales)
	}
}

// Una fuente que no compila no se toca.
func TestActualizarModeloConErrores(t *testing.T) {
	e, _ := reales(t).Obtener(diagrams.LenguajeDBML)
	if _, err := e.(*EditorDBML).ActualizarModelo(context.Background(), "Table t {", nil); err == nil {
		t.Fatal("debía fallar")
	}
}
