package services

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/editing"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// editorServicio es un adaptador de prueba: «poner» sustituye la primera
// letra, «mover» solo toca el complemento y «quitar» regenera todo.
type editorServicio struct{}

func (editorServicio) Capacidades() []editing.Capacidad {
	return []editing.Capacidad{
		{Lenguaje: diagrams.LenguajeDBML, Operacion: "poner", Estado: editing.Admitida},
		{Lenguaje: diagrams.LenguajeDBML, Operacion: "mover", Estado: editing.Admitida},
		{Lenguaje: diagrams.LenguajeDBML, Operacion: "quitar", Estado: editing.ConDiferencias},
		{Lenguaje: diagrams.LenguajeDBML, Operacion: "mover-columna", Estado: editing.NoAdmitida, Motivo: "ambigua"},
	}
}

func (editorServicio) Proponer(_ context.Context, f languages.Fuente, _ *diagrams.Escena, op editing.OperacionGrafica) (editing.CambiosDocumento, error) {
	switch op.Tipo {
	case "mover":
		return editing.CambiosDocumento{SoloComplemento: true}, nil
	case "quitar":
		return editing.CambiosDocumento{Cambios: []languages.Cambio{{Desde: 0, Hasta: len([]rune(f.Texto))}}, Regeneracion: true}, nil
	}
	return editing.CambiosDocumento{Cambios: []languages.Cambio{{Desde: 0, Hasta: 1, Texto: op.Parametros["texto"]}}}, nil
}

func (editorServicio) Fragmentos(context.Context, languages.Fuente) ([]editing.Fragmento, error) {
	return []editing.Fragmento{{ElementoID: "tabla:a"}}, nil
}

func entornoEdicion(t *testing.T) (*entorno002, *EdicionService, DocumentoDTO) {
	t.Helper()
	e := nuevo002(t)
	reg := editing.NuevoRegistro()
	if err := reg.Registrar(diagrams.LenguajeDBML, editorServicio{}); err != nil {
		t.Fatal(err)
	}
	s := NuevoEdicion(&Dependencias{Nucleo: e.n, Edicion: reg})
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	rev := reemplazarTodo(t, e, doc, "abc // comentario", "inicio")
	doc.Revision, doc.Texto = rev.Revision, "abc // comentario"
	return e, s, doc
}

// T018 · Superficie de EdicionService según contracts/servicios.md de 010.
func TestEdicionSuperficie(t *testing.T) {
	want := []string{"Aplicar", "Capacidades", "Descartar", "DeshacerOperacion", "Proponer", "Renombrar"}
	if got := metodos(NuevoEdicion(nil)); !reflect.DeepEqual(got, want) {
		t.Fatalf("EdicionService expone %v; el contrato dice %v", got, want)
	}
}

// T018 · Las entradas rechazan campos desconocidos (VAL-002) y respetan sus
// topes (VAL-003).
func TestEdicionDTOEstrictos(t *testing.T) {
	var op OperacionGraficaDTO
	if err := json.Unmarshal([]byte(`{"tipo":"poner","documentoId":"d","revision":1,"extra":1}`), &op); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
	var ap AplicarEdicionDTO
	if err := json.Unmarshal([]byte(`{"propuestaId":"p","otro":true}`), &ap); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
	var rn RenombrarDTO
	if err := json.Unmarshal([]byte(`{"documentoId":"d","elementoId":"e","nombre":"n","ambito":"documento","x":0}`), &rn); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
	_, s, doc := entornoEdicion(t)
	muchos := map[string]string{}
	for i := range maxParametrosEdicion + 1 {
		muchos[strings.Repeat("k", i+1)] = "v"
	}
	if _, err := s.Proponer(OperacionGraficaDTO{Tipo: "poner", DocumentoID: doc.ID, Revision: doc.Revision, Parametros: muchos}); !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("tope de parámetros: %v", err)
	}
	largo := map[string]string{"texto": strings.Repeat("x", diagrams.MaxParametro+1)}
	if _, err := s.Proponer(OperacionGraficaDTO{Tipo: "poner", DocumentoID: doc.ID, Revision: doc.Revision, Parametros: largo}); !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("tope de valor: %v", err)
	}
}

// T018 · Proponer no cambia nada; Aplicar crea una revisión y un solo paso
// de deshacer; Deshacer devuelve el texto original (recuperación).
func TestEdicionProponerAplicarDeshacer(t *testing.T) {
	e, s, doc := entornoEdicion(t)
	caps, err := s.Capacidades(RefDocumentoDTO{DocumentoID: doc.ID})
	if err != nil || len(caps) != 4 || caps[3].Estado != "no-admitida" || caps[3].Motivo != "ambigua" {
		t.Fatalf("capacidades: %+v %v", caps, err)
	}
	p, err := s.Proponer(OperacionGraficaDTO{Tipo: "poner", DocumentoID: doc.ID, Revision: doc.Revision, ElementoID: "tabla:a", Parametros: map[string]string{"texto": "X"}})
	if err != nil {
		t.Fatal(err)
	}
	if texto, rev := e.n.docs.Texto(doc.ID); texto != doc.Texto || rev != doc.Revision {
		t.Fatalf("Proponer no debe cambiar la fuente: %q", texto)
	}
	if p.RequiereRevision || len(p.Documentos) != 1 || p.Documentos[0].Diferencias[0].Despues != "X" {
		t.Fatalf("propuesta: %+v", p)
	}
	r, err := s.Aplicar(AplicarEdicionDTO{PropuestaID: p.ID})
	if err != nil {
		t.Fatal(err)
	}
	if texto, rev := e.n.docs.Texto(doc.ID); texto != "Xbc // comentario" || r.Revisiones[doc.ID] != rev || r.OperacionID != p.ID {
		t.Fatalf("aplicada: %q %+v", texto, r)
	}
	if _, err = e.c.Documentos.Deshacer(RefDocumentoDTO{DocumentoID: doc.ID}); err != nil {
		t.Fatal(err)
	}
	if texto, _ := e.n.docs.Texto(doc.ID); texto != doc.Texto {
		t.Fatalf("un Ctrl+Z revierte la edición gráfica: %q", texto)
	}
}

// T018 · Fallos: operación no admitida, revisión obsoleta, propuesta
// caducada y regeneración cancelada con los bytes intactos.
func TestEdicionFallos(t *testing.T) {
	e, s, doc := entornoEdicion(t)
	if _, err := s.Proponer(OperacionGraficaDTO{Tipo: "mover-columna", DocumentoID: doc.ID, Revision: doc.Revision, ElementoID: "tabla:a"}); !validation.Es(err, editing.CodigoNoAdmitida) {
		t.Fatalf("no admitida: %v", err)
	}
	if _, err := s.Proponer(OperacionGraficaDTO{Tipo: "poner", DocumentoID: doc.ID, Revision: doc.Revision + 5}); !validation.Es(err, "DOC-REVISION-OBSOLETA") {
		t.Fatalf("revisión: %v", err)
	}
	p, err := s.Proponer(OperacionGraficaDTO{Tipo: "poner", DocumentoID: doc.ID, Revision: doc.Revision, ElementoID: "tabla:a", Parametros: map[string]string{"texto": "X"}})
	if err != nil {
		t.Fatal(err)
	}
	nueva := reemplazarTodo(t, e, doc, "editado", "codigo")
	if _, err = s.Aplicar(AplicarEdicionDTO{PropuestaID: p.ID}); !validation.Es(err, editing.CodigoPropuestaCaducada) {
		t.Fatalf("caducada: %v", err)
	}
	q, err := s.Proponer(OperacionGraficaDTO{Tipo: "quitar", DocumentoID: doc.ID, Revision: nueva.Revision, ElementoID: "tabla:a"})
	if err != nil || !q.RequiereRevision || !q.Documentos[0].Regeneracion {
		t.Fatalf("regeneración: %+v %v", q, err)
	}
	if err = s.Descartar(PropuestaRefDTO{PropuestaID: q.ID}); err != nil {
		t.Fatal(err)
	}
	if texto, rev := e.n.docs.Texto(doc.ID); texto != "editado" || rev != nueva.Revision {
		t.Fatalf("cancelar conserva los bytes: %q", texto)
	}
	// Sin registro de editores: nada se admite.
	vacio := NuevoEdicion(&Dependencias{Nucleo: e.n})
	caps, err := vacio.Capacidades(RefDocumentoDTO{DocumentoID: doc.ID})
	if err != nil || len(caps) != 0 {
		t.Fatalf("sin editores: %+v %v", caps, err)
	}
	if _, err = vacio.Proponer(OperacionGraficaDTO{Tipo: "poner", DocumentoID: doc.ID, Revision: nueva.Revision}); !validation.Es(err, editing.CodigoNoAdmitida) {
		t.Fatalf("sin editores: %v", err)
	}
}

// editorCompartido anuncia que el cambio afecta a otra tabla (RF-055f de 006).
type editorCompartido struct{ editorServicio }

func (e editorCompartido) Proponer(ctx context.Context, f languages.Fuente, esc *diagrams.Escena, op editing.OperacionGrafica) (editing.CambiosDocumento, error) {
	cd, err := e.editorServicio.Proponer(ctx, f, esc, op)
	cd.TablasAfectadas = []string{"b"}
	return cd, err
}

// T021 de 006 · La frontera publica las tablas afectadas y Go no aplica sin
// la confirmación.
func TestEdicionTablasAfectadasExigenConfirmacion(t *testing.T) {
	e := nuevo002(t)
	reg := editing.NuevoRegistro()
	if err := reg.Registrar(diagrams.LenguajeDBML, editorCompartido{}); err != nil {
		t.Fatal(err)
	}
	s := NuevoEdicion(&Dependencias{Nucleo: e.n, Edicion: reg})
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	rev := reemplazarTodo(t, e, doc, "abc", "inicio")
	p, err := s.Proponer(OperacionGraficaDTO{Tipo: "poner", DocumentoID: doc.ID, Revision: rev.Revision, ElementoID: "tabla:a", Parametros: map[string]string{"texto": "X"}})
	if err != nil || !reflect.DeepEqual(p.TablasAfectadas, []string{"b"}) || !p.RequiereRevision {
		t.Fatalf("propuesta: %+v %v", p, err)
	}
	if _, err = s.Aplicar(AplicarEdicionDTO{PropuestaID: p.ID}); !validation.Es(err, editing.CodigoConfirmacionFaltan) {
		t.Fatalf("sin confirmar: %v", err)
	}
	if texto, _ := e.n.docs.Texto(doc.ID); texto != "abc" {
		t.Fatalf("fuente: %q", texto)
	}
	var a AplicarEdicionDTO
	if err = json.Unmarshal([]byte(`{"propuestaId":"`+p.ID+`","confirmarAfectadas":true}`), &a); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Aplicar(a); err != nil {
		t.Fatal(err)
	}
	if texto, _ := e.n.docs.Texto(doc.ID); texto != "Xbc" {
		t.Fatalf("fuente: %q", texto)
	}
}
