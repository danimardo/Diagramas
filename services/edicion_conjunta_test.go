package services

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/editing"
	"diagramas/internal/history"
	"diagramas/internal/languages"
	"diagramas/internal/projects"
	"diagramas/internal/validation"
)

// renombradorServicio renombra la palabra «clientes» de fuentes ASCII.
type renombradorServicio struct{ editorServicio }

func (renombradorServicio) SimboloDe(context.Context, languages.Fuente, diagrams.ID) (editing.Simbolo, error) {
	return editing.Simbolo{Lenguaje: diagrams.LenguajeDBML, Tipo: "tabla", Nombre: "clientes", Clave: "public.clientes"}, nil
}

func (renombradorServicio) Ocurrencias(_ context.Context, f languages.Fuente, s editing.Simbolo) ([]editing.Ocurrencia, error) {
	var out []editing.Ocurrencia
	for desde := 0; ; {
		i := strings.Index(f.Texto[desde:], s.Nombre)
		if i < 0 {
			return out, nil
		}
		i += desde
		desde = i + len(s.Nombre)
		out = append(out, editing.Ocurrencia{Rango: diagrams.Rango{Desde: i, Hasta: desde}, Clase: editing.Inequivoca, Original: s.Nombre})
	}
}

func (renombradorServicio) Existe(_ context.Context, f languages.Fuente, _ editing.Simbolo, nombre string) (bool, error) {
	return strings.Contains(f.Texto, "Table "+nombre), nil
}

func (renombradorServicio) Sustituto(_ editing.Simbolo, _, nombre string) string { return nombre }

func (renombradorServicio) Verificar(context.Context, editing.Documento, string) error { return nil }

// proyectoConjunto abre un proyecto con tres documentos que usan «clientes»;
// solo el primero queda abierto.
func proyectoConjunto(t *testing.T) (*entorno002, *EdicionService, []string) {
	t.Helper()
	e := nuevo002(t)
	ruta := filepath.Join(e.carpeta, "manifest.json")
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	m, err := projects.LeerManifiesto(datos)
	if err != nil {
		t.Fatal(err)
	}
	docs := []string{idVentas}
	for _, x := range []string{"modelos/pedidos.dbml", "modelos/informes.dbml"} {
		id, errDoc := m.AgregarDocumento(x, "dbml", false)
		if errDoc != nil {
			t.Fatal(errDoc)
		}
		if err = os.WriteFile(filepath.Join(e.carpeta, filepath.FromSlash(x)), []byte("Ref: pedidos.c > clientes.id\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		docs = append(docs, id)
	}
	if datos, err = m.Serializar(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(ruta, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, "Table clientes { id int }\n", "inicio")
	reg := editing.NuevoRegistro()
	if err = reg.Registrar(diagrams.LenguajeDBML, renombradorServicio{}); err != nil {
		t.Fatal(err)
	}
	return e, NuevoEdicion(&Dependencias{Nucleo: e.n, Edicion: reg}), docs
}

func renombrarConjunto(t *testing.T, s *EdicionService) AplicacionDTO {
	t.Helper()
	p, err := s.Renombrar(RenombrarDTO{DocumentoID: idVentas, ElementoID: "tabla:public.clientes", Nombre: "personas", Ambito: AmbitoRenombrarProyecto})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Documentos) != 3 || !p.RequiereRevision || len(p.NoLeidos) != 0 {
		t.Fatalf("el ámbito proyecto incluye los documentos sin abrir: %+v", p)
	}
	r, err := s.Aplicar(AplicarEdicionDTO{PropuestaID: p.ID})
	if err != nil || len(r.Revisiones) != 3 {
		t.Fatalf("aplicar: %+v %v", r, err)
	}
	return r
}

func textosDe(e *entorno002, ids []string) string {
	var out []string
	for _, id := range ids {
		t, _ := e.n.docs.Texto(id)
		out = append(out, t)
	}
	return strings.Join(out, "|")
}

const (
	conjuntoAntes   = "Table clientes { id int }\n|Ref: pedidos.c > clientes.id\n|Ref: pedidos.c > clientes.id\n"
	conjuntoDespues = "Table personas { id int }\n|Ref: pedidos.c > personas.id\n|Ref: pedidos.c > personas.id\n"
)

// T010 · Renombrar en el proyecto cambia los tres documentos y un solo
// deshacer los revierte todos (RF-049, decisión del 21-12-2026).
func TestDeshacerConjunto(t *testing.T) {
	e, s, docs := proyectoConjunto(t)
	r := renombrarConjunto(t, s)
	if got := textosDe(e, docs); got != conjuntoDespues {
		t.Fatalf("renombrado: %q", got)
	}
	for _, id := range docs {
		ps, errP := e.c.Historial.Puntos(RefDocumentoDTO{DocumentoID: id})
		if errP != nil || len(ps) != 1 || ps[0].Etiqueta != EtiquetaPrevia {
			t.Fatalf("punto recuperable de %s: %+v %v", id, ps, errP)
		}
	}
	d, err := s.DeshacerOperacion(OperacionDTO{OperacionID: r.OperacionID})
	if err != nil || len(d.Revisiones) != 3 {
		t.Fatalf("deshacer: %+v %v", d, err)
	}
	if got := textosDe(e, docs); got != conjuntoAntes {
		t.Fatalf("un deshacer revierte los tres: %q", got)
	}
	if _, err = s.DeshacerOperacion(OperacionDTO{OperacionID: r.OperacionID}); !validation.Es(err, history.CodigoGrupoDivergente) {
		t.Fatalf("deshecha dos veces: %v", err)
	}
	if _, err = s.DeshacerOperacion(OperacionDTO{OperacionID: "no-existe"}); !validation.Es(err, history.CodigoSinHistorial) {
		t.Fatalf("desconocida: %v", err)
	}
}

// T010 · Si un documento cambió después, avisa de cuál y no pisa ninguno.
func TestDeshacerConjuntoNoPisaCambiosPosteriores(t *testing.T) {
	e, s, docs := proyectoConjunto(t)
	r := renombrarConjunto(t, s)
	inst, err := e.n.docs.Instantanea(docs[1])
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, DocumentoDTO{ID: inst.ID, Revision: inst.Revision, Texto: inst.Texto}, "// mío\n", "despues")
	antes := textosDe(e, docs)
	_, err = s.DeshacerOperacion(OperacionDTO{OperacionID: r.OperacionID})
	v, ok := errors.AsType[*validation.Error](err)
	if !ok || v.Codigo != history.CodigoGrupoDivergente || v.Parametros["documentoId"] != docs[1] {
		t.Fatalf("se informa del documento que cambió: %v", err)
	}
	if got := textosDe(e, docs); got != antes {
		t.Fatalf("nada cambia: %q", got)
	}
	// Recuperación: al deshacer ese cambio, la operación vuelve a poder deshacerse.
	if _, err = e.c.Documentos.Deshacer(RefDocumentoDTO{DocumentoID: docs[1]}); err != nil {
		t.Fatal(err)
	}
	if _, err = s.DeshacerOperacion(OperacionDTO{OperacionID: r.OperacionID}); err != nil {
		t.Fatal(err)
	}
	if got := textosDe(e, docs); got != conjuntoAntes {
		t.Fatalf("recuperado: %q", got)
	}
}

// T010 · Un documento en solo lectura impide el deshacer y el historial
// queda donde estaba.
func TestDeshacerConjuntoSoloLectura(t *testing.T) {
	e, s, docs := proyectoConjunto(t)
	r := renombrarConjunto(t, s)
	if err := e.n.docs.FijarSoloLectura(docs[2], true, "prueba"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeshacerOperacion(OperacionDTO{OperacionID: r.OperacionID}); !validation.Es(err, documents.CodigoSoloLectura) {
		t.Fatalf("solo lectura: %v", err)
	}
	if got := textosDe(e, docs); got != conjuntoDespues {
		t.Fatalf("nada cambia: %q", got)
	}
	if err := e.n.docs.FijarSoloLectura(docs[2], false, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeshacerOperacion(OperacionDTO{OperacionID: r.OperacionID}); err != nil {
		t.Fatalf("tras recuperar el permiso: %v", err)
	}
}

// T010 · Un documento del proyecto que no se puede leer se informa en la
// propuesta: no se omite en silencio.
func TestRenombrarInformaDeLosNoLeidos(t *testing.T) {
	e, s, docs := proyectoConjunto(t)
	if err := os.Remove(filepath.Join(e.carpeta, "modelos", "informes.dbml")); err != nil {
		t.Fatal(err)
	}
	p, err := s.Renombrar(RenombrarDTO{DocumentoID: idVentas, ElementoID: "tabla:public.clientes", Nombre: "personas", Ambito: AmbitoRenombrarProyecto})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Documentos) != 2 || !p.RequiereRevision || len(p.NoLeidos) != 1 || p.NoLeidos[0].DocumentoID != docs[2] || p.NoLeidos[0].Motivo == "" {
		t.Fatalf("no leídos: %+v", p)
	}
}
