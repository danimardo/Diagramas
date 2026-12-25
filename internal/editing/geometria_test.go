package editing

import (
	"context"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
)

const fuenteDI = `<?xml version="1.0" encoding="UTF-8"?>
<!-- comentario intacto -->
<bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:bpmndi="http://www.omg.org/spec/BPMN/20100524/DI" xmlns:dc="http://www.omg.org/spec/DD/20100524/DC" xmlns:di="http://www.omg.org/spec/DD/20100524/DI" id="D" targetNamespace="urn:x">
  <bpmn:process id="P" isExecutable="false">
    <bpmn:startEvent id="A" name="Inicio" />
    <bpmn:task id="B" name="Tarea" />
    <bpmn:task id="C" name="Sin forma" />
  </bpmn:process>
  <bpmndi:BPMNDiagram id="Dg">
    <bpmndi:BPMNPlane id="Pl" bpmnElement="P">
      <bpmndi:BPMNShape id="A_di" bpmnElement="A">
        <dc:Bounds x="10" y="20" width="36" height="36" />
      </bpmndi:BPMNShape>
      <bpmndi:BPMNShape id="B_di" bpmnElement="B">
        <dc:Bounds x="100" y="10" width="100" height="80" />
      </bpmndi:BPMNShape>
    </bpmndi:BPMNPlane>
  </bpmndi:BPMNDiagram>
</bpmn:definitions>
`

// 010 T023 · Una sola propuesta escribe varias formas, pide confirmación y
// devuelve lo que solo puede ir al complemento.
func TestEditorBPMNGeometrias(t *testing.T) {
	reales(t)
	e := NuevoEditorBPMN(compartido.bpmn)
	geo := func(id string, x float64) Geometria {
		return Geometria{ElementoID: diagrams.ID("nodo:" + id), Rect: diagrams.Rect{X: x, Y: 50, Ancho: 36, Alto: 36}}
	}
	op := OperacionGrafica{Tipo: "mover", DocumentoID: "d", Geometrias: []Geometria{geo("A", 200), geo("B", 300), geo("C", 1)}}
	cd, err := e.Proponer(context.Background(), languages.Fuente{Texto: fuenteDI}, nil, op)
	if err != nil {
		t.Fatal(err)
	}
	if cd.SoloComplemento || !cd.Regeneracion || len(cd.Cambios) != 2 || len(cd.SinForma) != 1 || cd.SinForma[0] != "nodo:C" {
		t.Fatalf("%+v", cd)
	}
	nuevo, err := AplicarCambios(fuenteDI, cd.Cambios)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`x="200" y="50" width="36" height="36"`, `x="300" y="50" width="36" height="36"`, "<!-- comentario intacto -->"} {
		if !strings.Contains(nuevo, s) {
			t.Errorf("falta %s en\n%s", s, nuevo)
		}
	}
	// Solo elementos sin forma: la fuente no cambia.
	op.Geometrias = []Geometria{geo("C", 1)}
	cd, err = e.Proponer(context.Background(), languages.Fuente{Texto: fuenteDI}, nil, op)
	if err != nil || !cd.SoloComplemento || len(cd.SinForma) != 1 {
		t.Errorf("%+v %v", cd, err)
	}
	// Un elemento desconocido no cambia nada.
	op.Geometrias = []Geometria{geo("Z", 1)}
	if cd, err = e.Proponer(context.Background(), languages.Fuente{Texto: fuenteDI}, nil, op); err == nil || len(cd.Cambios) != 0 {
		t.Errorf("%+v %v", cd, err)
	}
}
