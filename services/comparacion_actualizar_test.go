package services

import (
	"strings"
	"testing"

	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

func (x *tresBandas) texto() string { s, _ := x.n.docs.Texto(x.doc.ID); return s }

func (x *tresBandas) proponerModelo(t *testing.T) (ComparacionDTO, PropuestaModeloDTO) {
	t.Helper()
	c, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	p, err := x.cmp.ProponerModelo(ProponerModeloDTO{ComparacionID: c.ID})
	if err != nil {
		t.Fatal(err)
	}
	return c, p
}

func objetoCatalogo(m map[string]any, tabla string) map[string]any {
	for _, o := range m["objetos"].([]any) {
		if obj := o.(map[string]any); obj["nombre"] == tabla {
			return obj
		}
	}
	return nil
}

// CA-060b: antes y después, sin escribir al proponer, escribir al confirmar,
// conservar comentarios y deshacer. La clave cambiada va a la lista manual.
func TestActualizarModeloAplicaYDeshace(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, `"importe" numeric(10,2)`, "// revisar con contabilidad\n  \"importe\" numeric(10,2) // con IVA")
	x.cambiar = func(m map[string]any) {
		columnaCatalogo(m, "pedidos", "importe")["tipo"] = "numeric(12,2)"
		o := objetoCatalogo(m, "lineas")
		o["columnas"] = append(o["columnas"].([]any), map[string]any{"nombre": "descuento", "tipo": "integer", "nula": true})
		o["clave"] = []any{"pedido_id"}
	}
	original := x.texto()
	_, p := x.proponerModelo(t)
	if p.PropuestaID == "" || len(p.Cambios) != 2 || len(p.Manuales) != 1 {
		t.Fatalf("propuesta: %+v", p)
	}
	if p.Manuales[0].Motivo != "clave-primaria" {
		t.Fatalf("manual: %+v", p.Manuales)
	}
	for _, y := range p.Cambios {
		if y.Despues == "" || y.Antes == y.Despues {
			t.Fatalf("sin diferencia: %+v", y)
		}
	}
	if x.texto() != original {
		t.Fatal("proponer no debe escribir")
	}
	r, err := x.cmp.AplicarModelo(PropuestaRefDTO{PropuestaID: p.PropuestaID})
	if err != nil || r.OperacionID == "" {
		t.Fatalf("aplicar: %+v %v", r, err)
	}
	nuevo := x.texto()
	for _, s := range []string{"// revisar con contabilidad\n  \"importe\" numeric(12,2) // con IVA", `descuento integer`} {
		if !strings.Contains(nuevo, s) {
			t.Fatalf("falta %q:\n%s", s, nuevo)
		}
	}
	// Ya no queda nada del catálogo por escribir salvo lo manual.
	_, p2 := x.proponerModelo(t)
	if p2.PropuestaID != "" || len(p2.Cambios) != 0 {
		t.Fatalf("segunda propuesta: %+v", p2)
	}
	if err = x.cmp.DeshacerModelo(OperacionDTO(r)); err != nil {
		t.Fatal(err)
	}
	if x.texto() != original {
		t.Fatalf("deshacer:\n%s", x.texto())
	}
}

// Solo lo resuelto con el valor de la base de datos se escribe.
func TestActualizarModeloSoloLoResueltoComoRemoto(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, `"character varying(80)"`, `"character varying(150)"`)
	x.cambiar = func(m map[string]any) { columnaCatalogo(m, "clientes", "nombre")["tipo"] = "character varying(200)" }
	c, p := x.proponerModelo(t)
	if p.PropuestaID != "" || len(p.Cambios) != 0 {
		t.Fatalf("pendiente no se escribe: %+v", p)
	}
	c, err := x.cmp.Resolver(ResolverConflictosDTO{ComparacionID: c.ID, Conflictos: []string{c.Conflictos[0].ID}, Resolucion: "remoto"})
	if err != nil {
		t.Fatal(err)
	}
	p, err = x.cmp.ProponerModelo(ProponerModeloDTO{ComparacionID: c.ID})
	if err != nil || len(p.Cambios) != 1 {
		t.Fatalf("remoto: %+v %v", p, err)
	}
	if _, err = x.cmp.AplicarModelo(PropuestaRefDTO{PropuestaID: p.PropuestaID}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(x.texto(), `"nombre" "character varying(200)" [not null]`) {
		t.Fatal(x.texto())
	}
}

// Fallos y recuperación: modelo cambiado, propuesta caducada, modo
// restringido, comparación de dos lados.
func TestActualizarModeloRechazos(t *testing.T) {
	x := nuevoTresBandas(t)
	x.cambiar = func(m map[string]any) { columnaCatalogo(m, "lineas", "cantidad")["tipo"] = "bigint" }
	c, p := x.proponerModelo(t)
	x.editar(t, `"importe" numeric(10,2)`, `"importe" numeric(14,2)`)
	editado := x.texto()
	if _, err := x.cmp.AplicarModelo(PropuestaRefDTO{PropuestaID: p.PropuestaID}); !validation.Es(err, "EDI-PROPUESTA-CADUCADA") {
		t.Fatalf("caducada: %v", err)
	}
	if _, err := x.cmp.ProponerModelo(ProponerModeloDTO{ComparacionID: c.ID}); !validation.Es(err, CodigoCmpModeloCambiado) {
		t.Fatalf("cambiado: %v", err)
	}
	if x.texto() != editado {
		t.Fatal("no debe escribir")
	}
	// Recuperación: comparar de nuevo permite proponer.
	c, p = x.proponerModelo(t)
	if p.PropuestaID == "" {
		t.Fatalf("propuesta: %+v", p)
	}
	g := policy.NuevaGuarda("1.0.0")
	g.FijarMinima("9.0.0")
	x.n.FijarGuarda(g)
	if _, err := x.cmp.AplicarModelo(PropuestaRefDTO{PropuestaID: p.PropuestaID}); !validation.Es(err, policy.CodigoRestringido) {
		t.Fatalf("restringido: %v", err)
	}
	x.n.FijarGuarda(policy.NuevaGuarda("1.0.0"))
	dos, err := x.cmp.Comparar(CompararDTO{ProyectoID: x.proyecto, Origen: OrigenDTO{Tipo: "documento", DocumentoID: x.doc.ID},
		Destino: OrigenDTO{Tipo: "conexion", ConexionID: "c1"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = x.cmp.ProponerModelo(ProponerModeloDTO{ComparacionID: dos.ID}); !validation.Es(err, CodigoCmpOrigenNoAdmitido) {
		t.Fatalf("dos lados: %v", err)
	}
}

// Sobre un catálogo real del corpus: tabla, índice y relación; al comparar de
// nuevo ya no queda nada de la base por escribir.
func TestActualizarModeloTablaIndiceYRelacion(t *testing.T) {
	x := nuevoTresBandas(t)
	x.cambiar = func(m map[string]any) {
		m["objetos"] = append(m["objetos"].([]any), map[string]any{"categoria": "tabla", "esquema": "ventas", "nombre": "pagos",
			"columnas": []any{map[string]any{"nombre": "id", "tipo": "integer", "nula": false}, map[string]any{"nombre": "pedido_id", "tipo": "integer", "nula": false}},
			"clave":    []any{"id"},
			"foraneas": []any{map[string]any{"nombre": "fk_pagos", "columnas": []any{"pedido_id"}, "esquemaReferido": "ventas", "tablaReferida": "pedidos", "referidas": []any{"id"}}}})
		o := objetoCatalogo(m, "clientes")
		o["indices"] = []any{map[string]any{"nombre": "ix_alta", "columnas": []any{"alta"}}}
		objetoCatalogo(m, "fac_detalle")["foraneas"] = []any{}
	}
	_, p := x.proponerModelo(t)
	if len(p.Manuales) != 0 || len(p.Cambios) != 4 {
		t.Fatalf("propuesta: %+v", p)
	}
	if _, err := x.cmp.AplicarModelo(PropuestaRefDTO{PropuestaID: p.PropuestaID}); err != nil {
		t.Fatal(err)
	}
	c, p := x.proponerModelo(t)
	if len(p.Cambios)+len(p.Manuales) != 0 {
		t.Fatalf("queda: %+v\n%+v", p, c.ResumenMigracion)
	}
}
