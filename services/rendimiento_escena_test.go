package services

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/performance"
)

// motorTablas dibuja tantas tablas como líneas «t» tenga la fuente.
type motorTablas struct{}

func (motorTablas) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: diagrams.MotorInfo{Nombre: "prueba", Version: "1"}, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeDBML}}
}

func (motorTablas) Renderizar(_ context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	esc := &diagrams.Escena{Estado: diagrams.Vigente}
	for i := range len(s.Fuente) {
		esc.Elementos = append(esc.Elementos, diagrams.Elemento{ID: diagrams.ID(fmt.Sprintf("tabla:t%d", i)), Tipo: "tabla", Geometria: diagrams.Rect{Ancho: 10, Alto: 10}, Estilo: "tabla"})
	}
	return diagrams.ResultadoEscena{Escena: esc}, nil
}

// 017 T009: la escena que se dibuja informa de su tamaño y activa el modo sin
// que intervenga la interfaz; cerrar el documento libera su monitor.
func TestLaEscenaInformaDelTamano(t *testing.T) {
	e := nuevo002(t, motorTablas{})
	abrir := func(n int) DocumentoDTO {
		t.Helper()
		doc, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
		if err != nil {
			t.Fatal(err)
		}
		reemplazarTodo(t, e, doc, string(slices.Repeat([]byte("t"), n)), "g")
		op, err := e.c.Renderizado.Solicitar(SolicitudEscenaDTO{DocumentoID: doc.ID, Revision: revision(1), Lenguaje: "dbml", Opciones: OpcionesEscenaDTO{Tema: "tema-claro"}})
		if err != nil {
			t.Fatal(err)
		}
		esperarEscena(t, e, op.OperacionID)
		return doc
	}
	modo := func(id string) ModoRendimientoDTO {
		t.Helper()
		m, err := e.c.Rendimiento.Estado(id)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	// El tope de distribución (RNF-072a) queda por debajo del tamaño de RNF-071.
	limite, grande := abrir(200), abrir(201)
	for range 200 {
		if modo(grande.ID).Activo {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if m := modo(grande.ID); !m.Activo || m.Motivo != string(performance.MotivoTamano) {
		t.Fatalf("201 tablas: %+v", m)
	}
	if m := modo(limite.ID); m.Activo {
		t.Fatalf("200 tablas no superan el tope: %+v", m)
	}
	if !slices.Contains(e.em.nombres(), EventoRendimientoModo) {
		t.Fatal("no se emitió rendimiento:modo")
	}
	if _, err := e.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{grande.ID}, Decision: "descartar"}); err != nil {
		t.Fatal(err)
	}
	if modo(grande.ID).Activo {
		t.Fatal("cerrar el documento no liberó su modo")
	}
}

func TestTamanoDeEscena(t *testing.T) {
	el := func(ids ...string) []diagrams.Elemento {
		var r []diagrams.Elemento
		for _, id := range ids {
			r = append(r, diagrams.Elemento{ID: diagrams.ID(id), Tipo: diagrams.ID(id).Tipo()})
		}
		return r
	}
	rel := func(ids ...string) []diagrams.Relacion {
		var r []diagrams.Relacion
		for _, id := range ids {
			r = append(r, diagrams.Relacion{ID: diagrams.ID(id)})
		}
		return r
	}
	for _, c := range []struct {
		l      diagrams.Lenguaje
		escena diagrams.Escena
		quiere performance.Tamano
	}{
		{diagrams.LenguajeDBML, diagrams.Escena{Elementos: el("tabla:a", "columna:a.x", "columna:a.y", "nota:n", "grupo:g"), Relaciones: rel("relacion:1")}, performance.Tamano{Tablas: 1, Columnas: 2, Relaciones: 1}},
		{diagrams.LenguajeSecuencias, diagrams.Escena{Elementos: el("participante:a", "linea-de-vida:a", "etiqueta-mensaje:1", "fragmento:1", "rama:1:1"), Relaciones: rel("mensaje:1", "mensaje:2")}, performance.Tamano{Participantes: 1, Mensajes: 2, Fragmentos: 1}},
		{diagrams.LenguajeBPMN, diagrams.Escena{Elementos: el("proceso:p", "carril:c", "participante:q", "elemento:a", "elemento:b"), Relaciones: rel("flujo:1")}, performance.Tamano{Carriles: 1, Elementos: 2, Flujos: 1}},
		{diagrams.LenguajeMermaid, diagrams.Escena{Elementos: el("nodo:a", "nodo:b"), Relaciones: rel("arista:1")}, performance.Tamano{Nodos: 2, Aristas: 1}},
	} {
		if got := tamanoDeEscena(&c.escena, c.l); got != c.quiere {
			t.Errorf("%s: %+v, se esperaba %+v", c.l, got, c.quiere)
		}
	}
}
