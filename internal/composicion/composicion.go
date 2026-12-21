// Package composicion compone, sin Wails, los motores de lenguaje de 003 y 006
// a 009 con el anfitrión JS y el planificador de renderizado. Lo comparten la
// CLI de 012 y el binario de equivalencia de 003 (tests/equivalencia/sinwails),
// y registra los mismos cuatro motores que main.go. No importa Wails ni
// services.
package composicion

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
	"diagramas/internal/languages/bpmn"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/languages/mermaid"
	"diagramas/internal/languages/sequence/adaptador"
	"diagramas/internal/rendering"
)

// EsperaMaxima limita lo que se espera a una escena.
const EsperaMaxima = time.Minute

// Opciones de la composición.
type Opciones struct {
	// JS son las opciones del anfitrión (ruta de Node, etc.).
	JS js.Opciones
}

// Motores es el conjunto compuesto. Es seguro para uso concurrente en la
// medida en que lo es el planificador; la CLI lo usa de una en una.
type Motores struct {
	anf   *js.Anfitrion
	plan  *rendering.Planificador
	dbml  *dbml.Analizador
	mmd   *mermaid.Analizador
	listo chan string
	n     atomic.Int64
}

// Abrir crea el anfitrión JS y registra los motores de DBML, secuencias,
// Mermaid y BPMN. Un paquete JS no generado devuelve un error.
func Abrir(op Opciones) (*Motores, error) {
	anf := js.Nuevo(op.JS)
	cerrar := func() { _ = anf.Cerrar() }
	an, err := dbml.NuevoAnalizador(anf)
	if err != nil {
		cerrar()
		return nil, fmt.Errorf("analizador DBML: %w", err)
	}
	mm, err := mermaid.NuevoAnalizador(anf)
	if err != nil {
		cerrar()
		return nil, fmt.Errorf("analizador Mermaid: %w", err)
	}
	ab, err := bpmn.NuevoAnalizador(anf)
	if err != nil {
		cerrar()
		return nil, fmt.Errorf("analizador BPMN: %w", err)
	}
	plan := rendering.Nuevo(adaptador.NuevoMotor(), dbml.NuevoMotor(an), mermaid.NuevoMotor(mm), bpmn.NuevoMotor(ab))
	m := &Motores{anf: anf, plan: plan, dbml: an, mmd: mm, listo: make(chan string, 1)}
	plan.AlTerminar(func(_ string, _ int64, op string) {
		select {
		case m.listo <- op:
		default: // el bucle de espera también consulta periódicamente
		}
	})
	return m, nil
}

// Cerrar libera el planificador y el proceso de Node.
func (m *Motores) Cerrar() {
	m.plan.Cerrar()
	_ = m.anf.Cerrar()
}

// Escena calcula la escena de una fuente con un identificador de documento
// nuevo. sintaxis es la que fija el tipo del documento (secuencias: «diagrams»
// o «plantuml»); vacía solo si no hay tipo y se detecta por el contenido.
func (m *Motores) Escena(ctx context.Context, l diagrams.Lenguaje, sintaxis, fuente string) (diagrams.ResultadoEscena, error) {
	return m.EscenaDe(ctx, fmt.Sprintf("doc-%d", m.n.Add(1)-1), 0, l, sintaxis, fuente)
}

// EscenaDe es Escena con el documento y la revisión que fija quien llama.
func (m *Motores) EscenaDe(ctx context.Context, doc string, revision int64, l diagrams.Lenguaje, sintaxis, fuente string) (diagrams.ResultadoEscena, error) {
	m.plan.FijarRevision(doc, revision)
	id, err := m.plan.Solicitar(diagrams.SolicitudEscena{DocumentoID: doc, Revision: revision, Lenguaje: l, Sintaxis: sintaxis, Fuente: fuente}) //nolint:contextcheck // el planificador no recibe contexto: la cancelación va por Cancelar en esperar
	if err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	return m.esperar(ctx, id)
}

// DBML analiza una fuente DBML y devuelve su modelo y diagnósticos.
func (m *Motores) DBML(ctx context.Context, fuente string) (*dbml.Modelo, []diagrams.Diagnostico, error) {
	return m.dbml.Analizar(ctx, fuente)
}

// MermaidSVG dibuja una fuente Mermaid con el motor propio y devuelve su SVG
// (el que usan SVG, PDF y PNG de la exportación). Sin dibujo, devuelve los
// diagnósticos del análisis.
func (m *Motores) MermaidSVG(ctx context.Context, fuente string) (string, []diagrams.Diagnostico, error) {
	d, ds, err := m.mmd.Dibujar(ctx, fuente)
	if err != nil || d == nil {
		return "", ds, err
	}
	return d.SVG, ds, nil
}

// esperar al aviso de la operación. Un resultado sin escena (fuente no
// válida) no se aplica a la revisión vigente con escena y no avisa, así que
// también se consulta el resultado periódicamente.
func (m *Motores) esperar(ctx context.Context, id string) (diagrams.ResultadoEscena, error) {
	limite := time.After(EsperaMaxima)
	tic := time.NewTicker(20 * time.Millisecond)
	defer tic.Stop()
	for {
		select {
		case <-m.listo:
		case <-tic.C:
		case <-ctx.Done():
			m.plan.Cancelar(id)
			return diagrams.ResultadoEscena{}, ctx.Err()
		case <-limite:
			m.plan.Cancelar(id)
			return diagrams.ResultadoEscena{}, errors.New("la escena no llegó a tiempo")
		}
		r, terminada, err := m.plan.Resultado(id)
		if err != nil {
			return diagrams.ResultadoEscena{}, err
		}
		if terminada {
			return r, nil
		}
	}
}
