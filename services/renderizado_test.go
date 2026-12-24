package services

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/validation"
)

// motorServicio dibuja una tabla por documento; «error» en la fuente es un
// error de sintaxis.
type motorServicio struct{}

func (motorServicio) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: diagrams.MotorInfo{Nombre: "prueba", Version: "1"}, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeDBML}}
}

func (motorServicio) Renderizar(_ context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	if strings.Contains(s.Fuente, "error") {
		return diagrams.ResultadoEscena{Diagnosticos: []diagrams.Diagnostico{{Codigo: "DBML-SINTAXIS", Gravedad: diagrams.Error, Clase: diagrams.Sintaxis, Rango: &diagrams.Rango{Desde: 0, Hasta: 5}}}}, nil
	}
	return diagrams.ResultadoEscena{Escena: &diagrams.Escena{Estado: diagrams.Vigente, Elementos: []diagrams.Elemento{
		{ID: "tabla:a", Tipo: "tabla", Geometria: diagrams.Rect{Ancho: 100, Alto: 40}, Estilo: "superficie", Etiqueta: s.Fuente, Rango: &diagrams.Rango{Desde: 0, Hasta: 3}},
	}}}, nil
}

func revision(n int64) *int64 { return new(n) }

func esperarEscena(t *testing.T, e *entorno002, op string) ResultadoEscenaDTO {
	t.Helper()
	for range 200 {
		r, err := e.c.Renderizado.Resultado(OperacionDTO{OperacionID: op})
		if err != nil {
			t.Fatal(err)
		}
		if r.Terminada {
			return r
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("la escena no terminó")
	return ResultadoEscenaDTO{}
}

// T013: Solicitar toma el texto de la revisión indicada en 002, Resultado
// devuelve la escena y escena:lista avisa.
func TestRenderizadoSolicitarYResultado(t *testing.T) {
	e := nuevo002(t, motorServicio{})
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, "Table a {}", "g")
	op, err := e.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(1), Lenguaje: "dbml", Opciones: OpcionesEscenaDTO{Tema: "tema-claro"}})
	if err != nil {
		t.Fatal(err)
	}
	r := esperarEscena(t, e, op.OperacionID)
	if r.Estado != "terminada" || r.Escena == nil || r.Escena.Revision != 1 || r.Escena.Estado != "vigente" || r.Escena.Elementos[0].Etiqueta != "Table a {}" {
		t.Fatalf("%+v", r)
	}
	if r.Escena.Elementos[0].Rango == nil || r.Escena.Elementos[0].Rango.Hasta != 3 {
		t.Fatalf("rango: %+v", r.Escena.Elementos[0])
	}
	i := slices.Index(e.em.nombres(), EventoEscenaLista)
	if i < 0 {
		t.Fatalf("sin escena:lista: %v", e.em.nombres())
	}
	if ev := e.em.datos[i].(EscenaListaEventoDTO); ev.DocumentoID != doc.ID || ev.Revision != 1 || ev.OperacionID != op.OperacionID {
		t.Fatalf("evento %+v", ev)
	}

	// Un error de sintaxis deja la escena anterior como obsoleta, con su diagnóstico.
	doc.Revision, doc.Texto = 1, "Table a {}"
	reemplazarTodo(t, e, doc, "error", "g2")
	op, err = e.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(2), Lenguaje: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	r = esperarEscena(t, e, op.OperacionID)
	if r.Escena == nil || r.Escena.Estado != "obsoleta" || r.Escena.Revision != 1 || len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Clase != "sintaxis" || r.Diagnosticos[0].DocumentoID != doc.ID {
		t.Fatalf("obsoleta: %+v", r)
	}
}

// CA-099 y contrato: rechazos antes del motor y operaciones desconocidas.
func TestRenderizadoRechazos(t *testing.T) {
	e := nuevo002(t, motorServicio{})
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	casos := map[string]struct {
		s      SolicitudEscenaDTO
		codigo string
	}{
		"sin revisión":       {SolicitudEscenaDTO{DocumentoID: doc.ID, Lenguaje: "dbml"}, diagrams.CodigoRevisionDesconocida},
		"revisión distinta":  {SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(5), Lenguaje: "dbml"}, diagrams.CodigoRevisionDesconocida},
		"documento ajeno":    {SolicitudEscenaDTO{DocumentoID: "7b1d2c3e-4f50-4a6b-8c7d-9e0f1a2b3c44", Revision: revision(0), Lenguaje: "dbml"}, diagrams.CodigoRevisionDesconocida},
		"lenguaje sin motor": {SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(0), Lenguaje: "bpmn"}, diagrams.CodigoLenguajeNoAdmitido},
		"tema literal":       {SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(0), Lenguaje: "dbml", Opciones: OpcionesEscenaDTO{Tema: "#fff"}}, diagrams.CodigoSolicitudNoValida},
	}
	for nombre, c := range casos {
		if _, err := e.c.Renderizado.Solicitar(c.s); !validation.Es(err, c.codigo) {
			t.Fatalf("%s: %v", nombre, err)
		}
	}
	if _, err := e.c.Renderizado.Resultado(OperacionDTO{OperacionID: "no-existe"}); !validation.Es(err, diagrams.CodigoOperacionDesconocida) {
		t.Fatalf("resultado: %v", err)
	}
	if err := e.c.Renderizado.Cancelar(OperacionDTO{OperacionID: "no-existe"}); err != nil {
		t.Fatalf("cancelar desconocida: %v", err)
	}
	var s SolicitudEscenaDTO
	if err := json.Unmarshal([]byte(`{"documentoId":"x","revision":0,"lenguaje":"dbml","fuente":"Table a {}"}`), &s); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("la fuente no viaja desde la vista: %v", err)
	}
}

// Sin motores registrados, todo lenguaje es no admitido (hasta T004 y T011).
func TestRenderizadoSinMotores(t *testing.T) {
	e := nuevo002(t)
	doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(0), Lenguaje: "dbml"}); !validation.Es(err, diagrams.CodigoLenguajeNoAdmitido) {
		t.Fatalf("%v", err)
	}
}

// motorRetenido no dibuja hasta que se libera o se cancela su solicitud.
type motorRetenido struct {
	motorServicio
	llamado, liberar chan struct{}
}

func (m motorRetenido) Renderizar(ctx context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	m.llamado <- struct{}{}
	select {
	case <-m.liberar:
		return m.motorServicio.Renderizar(ctx, s)
	case <-ctx.Done():
		return diagrams.ResultadoEscena{}, ctx.Err()
	}
}

// Abrir «Exportar» mientras la ventana dibuja no cancela su escena: una
// operación cancelada no avisa y la ventana se quedaría en «Dibujando…».
func TestExportarNoCancelaLaEscenaEnCursoDeLaVentana(t *testing.T) {
	m := motorRetenido{llamado: make(chan struct{}, 8), liberar: make(chan struct{})}
	e := nuevo002(t, m)
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	op, err := e.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(doc.Revision), Lenguaje: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	<-m.llamado
	fin := make(chan error, 1)
	go func() {
		_, err := NuevoExportacion(&Dependencias{Nucleo: e.n}).Dimensiones(DimensionesDTO{ProyectoID: p.ID, DocumentoID: idVentas})
		fin <- err
	}()
	select { // margen para que la exportación llegue a pedir su escena
	case <-m.llamado:
	case <-time.After(500 * time.Millisecond):
	}
	close(m.liberar)
	if err := <-fin; err != nil {
		t.Fatal(err)
	}
	if r := esperarEscena(t, e, op.OperacionID); r.Estado != "terminada" || r.Escena == nil {
		t.Fatalf("la escena de la ventana: %+v", r)
	}
}
