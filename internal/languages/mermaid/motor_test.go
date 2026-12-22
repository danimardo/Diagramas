package mermaid

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/diagrams/canonico"
	"diagramas/internal/languages"
	"diagramas/internal/languages/sequence"
	"diagramas/internal/languages/sequence/adaptador"
	"diagramas/internal/validation"
)

func solicitud(fuente string) diagrams.SolicitudEscena {
	return diagrams.SolicitudEscena{DocumentoID: "doc-1", Revision: 3, Lenguaje: diagrams.LenguajeMermaid, Fuente: fuente, OperacionID: "op-1"}
}

// T010 · CA-114: cada familia admitida del corpus produce una escena válida
// sin diagnósticos de error; las de solo visualización (R-006) no tienen
// elementos y las demás los tienen con rango.
func TestCorpusFamiliasRenderizan(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	dir := filepath.Join("..", "..", "..", "tests", "corpus", "mermaid", "familias")
	archivos, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range archivos {
		id := strings.TrimSuffix(a.Name(), ".mmd")
		t.Run(id, func(t *testing.T) {
			fuente := corpus(t, "familias", a.Name())
			r, err := m.Renderizar(context.Background(), solicitud(fuente))
			if err != nil {
				t.Fatal(err)
			}
			if r.Estado != diagrams.Terminada || r.OperacionID != "op-1" || r.Escena == nil {
				t.Fatalf("resultado %+v", r)
			}
			for _, d := range r.Diagnosticos {
				if d.Gravedad == diagrams.Error {
					t.Errorf("diagnóstico de error %s", d.Codigo)
				}
				if d.DocumentoID != "doc-1" {
					t.Errorf("%s sin documento", d.Codigo)
				}
			}
			e := r.Escena
			if err := e.Validar(); err != nil {
				t.Fatal(err)
			}
			if e.DocumentoID != "doc-1" || e.Revision != 3 || e.Estado != diagrams.Vigente {
				t.Errorf("cabecera de la escena %+v", e)
			}
			f, _ := FamiliaPorID(id)
			if f.Estado == Delegada {
				if e.Motor != adaptador.Info {
					t.Errorf("sequence no se delega en 007: %+v", e.Motor)
				}
				return
			}
			if e.Motor != (diagrams.MotorInfo{Nombre: "mermaid", Version: VersionMermaid}) {
				t.Errorf("motor %+v", e.Motor)
			}
			if f.SoloVisualizacion != (len(e.Elementos) == 0) {
				t.Errorf("solo visualización %v con %d elementos", f.SoloVisualizacion, len(e.Elementos))
			}
			if e.Limites.Ancho <= 0 || e.Limites.Alto <= 0 {
				t.Errorf("límites %+v", e.Limites)
			}
			for _, el := range e.Elementos {
				if el.Rango == nil {
					t.Errorf("%s sin rango", el.ID)
				}
			}
		})
	}
}

// T010 · La escena de un flujo enlaza elementos y relaciones con la fuente y
// es determinista en su forma canónica.
func TestEscenaFlujo(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	fuente := "flowchart LR\n  subgraph g [Grupo]\n    a[Año] --> b{¿Sí?}\n  end\n  b -->|no| c\n"
	r, err := m.Renderizar(context.Background(), solicitud(fuente))
	if err != nil || r.Escena == nil {
		t.Fatalf("%v %+v", err, r)
	}
	e := r.Escena
	porID := map[diagrams.ID]diagrams.Elemento{}
	for _, el := range e.Elementos {
		porID[el.ID] = el
	}
	a, ok := porID["n:a"]
	if !ok {
		t.Fatalf("sin n:a: %+v", e.Elementos)
	}
	if a.Etiqueta != "Año" || a.Padre != "s:g" || a.Geometria.Ancho <= 0 || a.Geometria.Alto <= 0 {
		t.Errorf("elemento a %+v", a)
	}
	if a.Rango == nil || fuente[a.Rango.Desde:a.Rango.Desde+1] != "a" {
		t.Errorf("rango de a %v", a.Rango)
	}
	if len(e.Relaciones) != 2 {
		t.Fatalf("relaciones %+v", e.Relaciones)
	}
	for _, rel := range e.Relaciones {
		if rel.Rango == nil || len(rel.Puntos) == 0 {
			t.Errorf("relación %+v", rel)
		}
	}
	r2, err := m.Renderizar(context.Background(), solicitud(fuente))
	if err != nil {
		t.Fatal(err)
	}
	c1, err1 := canonico.Serializar(*e)
	c2, err2 := canonico.Serializar(*r2.Escena)
	if err1 != nil || err2 != nil || !bytes.Equal(c1, c2) {
		t.Error("la escena no es determinista")
	}
}

// T010 · Identificadores con espacios o caracteres especiales se escapan sin
// colisiones.
func TestIdentificadoresEscapados(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	r, err := m.Renderizar(context.Background(), solicitud("sankey\nA B,C%D,1\nA_B,C,2\n"))
	if err != nil || r.Escena == nil {
		t.Fatalf("%v %+v", err, r)
	}
	if err := r.Escena.Validar(); err != nil {
		t.Fatal(err)
	}
	if len(r.Escena.Elementos) != 4 {
		t.Errorf("elementos %+v", r.Escena.Elementos)
	}
}

// T010 · RF-114: una familia excluida o desconocida recibe su diagnóstico,
// no tiene escena y la fuente no cambia.
func TestExcluidaYDesconocida(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	casos := map[string]string{
		corpus(t, "excluidas", "zenuml.mmd"): CodigoFamiliaNoAdmitida,
		"diagramaRaro\n  a --> b\n":          CodigoFamiliaDesconocida,
	}
	for fuente, codigo := range casos {
		s := solicitud(fuente)
		r, err := m.Renderizar(context.Background(), s)
		if err != nil {
			t.Fatal(err)
		}
		if r.Escena != nil || len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != codigo || r.Diagnosticos[0].DocumentoID != "doc-1" {
			t.Errorf("%s: %+v", codigo, r)
		}
		if s.Fuente != fuente {
			t.Error("la fuente cambió")
		}
	}
}

// T010 · sequenceDiagram se delega en 007 con la sintaxis Mermaid: la escena
// es la del modelo de secuencias.
func TestSecuenciaDelegadaEn007(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	s := solicitud(corpus(t, "familias", "sequence.mmd"))
	r, err := m.Renderizar(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	esperado, err := adaptador.RenderizarSintaxis(context.Background(), s, sequence.SintaxisMermaid)
	if err != nil {
		t.Fatal(err)
	}
	a, err1 := canonico.Serializar(*r.Escena)
	b, err2 := canonico.Serializar(*esperado.Escena)
	if err1 != nil || err2 != nil || !bytes.Equal(a, b) {
		t.Error("la escena de sequence no es la de 007")
	}
	rota := solicitud("sequenceDiagram\n  A->>\n")
	r, err = m.Renderizar(context.Background(), rota)
	if err != nil || r.Escena != nil || len(r.Diagnosticos) == 0 || !strings.HasPrefix(r.Diagnosticos[0].Codigo, "SEQ-") {
		t.Errorf("secuencia rota: %v %+v", err, r)
	}
}

// T010 · Fallo y recuperación: una sintaxis rota no da escena (el
// planificador conserva la anterior como obsoleta); la cancelación es
// REN-CANCELADA y la operación siguiente funciona.
func TestSintaxisCancelacionYRecuperacion(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	r, err := m.Renderizar(context.Background(), solicitud("flowchart LR\n  A[\"x --> B\n"))
	if err != nil || r.Escena != nil || buscarCodigo(r.Diagnosticos, CodigoSintaxis) == nil {
		t.Fatalf("%v %+v", err, r)
	}
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	if _, err = m.Renderizar(ctx, solicitud("pie\n  \"x\": 1\n")); !validation.Es(err, diagrams.CodigoCancelada) {
		t.Errorf("cancelada: %v", err)
	}
	r, err = m.Renderizar(context.Background(), solicitud("pie\n  \"x\": 1\n"))
	if err != nil || r.Escena == nil {
		t.Fatalf("recuperación: %v %+v", err, r)
	}
	if _, err = m.Renderizar(context.Background(), solicitud(strings.Repeat("a\n", MaxLineas+1))); !validation.Es(err, diagrams.CodigoTopeSuperado) {
		t.Errorf("tope previo: %v", err)
	}
}

// T010 · Los detectores de Go siguen el orden y las familias del paquete JS.
func TestCoherenciaDetectoresConPaquete(t *testing.T) {
	filas, err := analizadorDePrueba(t).Familias(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(filas) != len(detectores) {
		t.Fatalf("paquete con %d detectores, Go con %d", len(filas), len(detectores))
	}
	for i, f := range filas {
		if f[0] != detectores[i].tipo || f[1] != detectores[i].familia {
			t.Errorf("detector %d: paquete %v, Go %s/%s", i, f, detectores[i].tipo, detectores[i].familia)
		}
	}
}

// T010 · Contrato Lenguaje de 004 sobre el corpus y símbolos con rango.
func TestLenguajeContrato(t *testing.T) {
	an := analizadorDePrueba(t)
	l := NuevoLenguaje(an)
	m := NuevoMotor(an)
	dir := filepath.Join("..", "..", "..", "tests", "corpus", "mermaid", "familias")
	archivos, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range archivos {
		fuente := corpus(t, "familias", a.Name())
		r, err := m.Renderizar(context.Background(), solicitud(fuente))
		if err != nil {
			t.Fatal(err)
		}
		f := languages.Fuente{DocumentoID: "doc-1", Revision: 3, Texto: fuente}
		if err := languages.Verificar(l, f, r.Diagnosticos); err != nil {
			t.Errorf("%s: %v", a.Name(), err)
		}
	}
	f := languages.Fuente{DocumentoID: "doc-1", Revision: 3, Texto: "flowchart LR\n  a --> b\n  b --> c\n"}
	ss := l.Simbolos(f)
	defs := 0
	for _, s := range ss {
		if s.Definicion {
			defs++
		}
	}
	if defs != 3 || len(ss) < 4 {
		t.Errorf("símbolos %+v", ss)
	}
	if l.Simbolos(languages.Fuente{DocumentoID: "doc-1", Texto: "zenuml\n"}) != nil {
		t.Error("símbolos de una familia excluida")
	}
}
