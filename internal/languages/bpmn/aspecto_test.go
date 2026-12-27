package bpmn

// 008 RF-113b a RF-113e: rótulos fuera del símbolo, bandas, marcadores, puntas
// y recorridos que la escena describe.

import (
	"os"
	"testing"

	"diagramas/internal/diagrams"
)

func completa(t *testing.T, nombre string) diagrams.Escena {
	t.Helper()
	b, err := os.ReadFile("../../../tests/fixtures/bpmn/" + nombre)
	if err != nil {
		t.Fatal(err)
	}
	return escenaDe(t, string(b))
}

func TestAspectoMarcadoresEIconos(t *testing.T) {
	e := completa(t, "colaboracion-completa.bpmn")
	for id, quiere := range map[diagrams.ID]struct {
		marcador string
		lanza    bool
	}{
		"nodo:Inicio": {"mensaje", false}, "nodo:Plazo": {"temporizador", false}, "nodo:Rechazado": {"error", true},
		"nodo:Fin": {"mensaje", true}, "nodo:Caducado": {"", true}, "nodo:Envio": {"plegado", false},
	} {
		x := elementoDe(t, e, id)
		if x.Marcador != quiere.marcador || x.Lanza != quiere.lanza {
			t.Errorf("%s: marcador %q lanza %v", id, x.Marcador, x.Lanza)
		}
	}
	for id, icono := range map[diagrams.ID]string{
		"nodo:Revisar": "user-round", "nodo:Reservar": "settings", "nodo:Avisar": "mail-lleno", "nodo:Confirmar": "mail",
		"nodo:Embalar": "hand", "nodo:Caduca": "scroll-text", "nodo:Descuento": "table", "nodo:Hay": "",
	} {
		if x := elementoDe(t, e, id); x.Icono != icono {
			t.Errorf("%s: icono %q, quería %q", id, x.Icono, icono)
		}
	}
}

func TestAspectoRotulosFueraDelSimbolo(t *testing.T) {
	e := completa(t, "colaboracion-completa.bpmn")
	// Los límites de BPMNLabel mandan.
	if r := elementoDe(t, e, "nodo:Hay").Rotulo; r == nil || *r != (diagrams.Rect{X: 455, Y: 100, Ancho: 100, Alto: 27}) {
		t.Errorf("rótulo de la compuerta: %+v", r)
	}
	// Sin ellos, fuera del símbolo.
	x := elementoDe(t, e, "nodo:Caducado")
	if x.Rotulo == nil || cruzan(*x.Rotulo, x.Geometria) {
		t.Errorf("rótulo sin DI: %+v sobre %+v", x.Rotulo, x.Geometria)
	}
	// Sin nombre no hay rótulo; una tarea lleva el suyo dentro.
	for _, id := range []diagrams.ID{"nodo:Partir", "nodo:Revisar"} {
		if r := elementoDe(t, e, id).Rotulo; r != nil {
			t.Errorf("%s: rótulo sobrante %+v", id, r)
		}
	}
	// Un dataObject es un dato: se dibuja su referencia, no él.
	for _, x := range e.Elementos {
		if x.ID == "nodo:Datos" {
			t.Error("se dibuja el dataObject")
		}
	}
	if x := elementoDe(t, e, "nodo:Nota"); x.Etiqueta != "Revisar el plazo cada día" {
		t.Errorf("anotación: %q", x.Etiqueta)
	}
}

func cruzan(a, b diagrams.Rect) bool {
	return a.X < b.X+b.Ancho && b.X < a.X+a.Ancho && a.Y < b.Y+b.Alto && b.Y < a.Y+a.Alto
}

func TestAspectoRotuloSinDIEvitaLosFlujos(t *testing.T) {
	e := completa(t, "colaboracion-sin-di.bpmn")
	for _, x := range e.Elementos {
		if x.Rotulo != nil && cruzan(*x.Rotulo, x.Geometria) {
			t.Errorf("%s: %+v sobre %+v", x.ID, x.Rotulo, x.Geometria)
		}
	}
	// Sin DI no se inventan puntos: la pantalla y la exportación trazan el recorrido.
	for _, r := range e.Relaciones {
		if len(r.Puntos) != 0 {
			t.Errorf("%s: puntos inventados %v", r.ID, r.Puntos)
		}
	}
}

func TestAspectoFlujos(t *testing.T) {
	e := completa(t, "colaboracion-completa.bpmn")
	for id, quiere := range map[diagrams.ID]diagrams.Relacion{
		"flujo:F2": {PuntaDestino: "flecha"},
		"flujo:F4": {PuntaOrigen: "defecto", PuntaDestino: "flecha", Etiqueta: "no"},
		// Una compuerta no lleva rombo condicional.
		"flujo:F3": {PuntaDestino: "flecha", Etiqueta: "sí"},
		"flujo:F5": {PuntaOrigen: "rombo-hueco", PuntaDestino: "flecha", Etiqueta: "urgente"},
		"flujo:M1": {PuntaOrigen: "circulo", PuntaDestino: "triangulo", Trazo: "discontinuo", Etiqueta: "pedido"},
		"flujo:A1": {Trazo: "punteado"},
	} {
		r, ok := relacionDe(e, id)
		if !ok || r.PuntaOrigen != quiere.PuntaOrigen || r.PuntaDestino != quiere.PuntaDestino || r.Trazo != quiere.Trazo || r.Etiqueta != quiere.Etiqueta {
			t.Errorf("%s: %+v", id, r)
		}
	}
	if r, _ := relacionDe(e, "flujo:F4"); r.Rotulo == nil || r.Rotulo.X != 550 {
		t.Errorf("rótulo del flujo: %+v", r.Rotulo)
	}
}

func TestAspectoBandaVertical(t *testing.T) {
	e := completa(t, "colaboracion-completa.bpmn")
	if elementoDe(t, e, "participante:Tienda").Vertical {
		t.Error("participante horizontal dibujado como vertical")
	}
	v := escenaDe(t, `<?xml version="1.0"?><definitions xmlns="http://www.omg.org/spec/BPMN/20100524/MODEL" xmlns:bpmndi="http://www.omg.org/spec/BPMN/20100524/DI" xmlns:dc="http://www.omg.org/spec/DD/20100524/DC" id="D" targetNamespace="x"><collaboration id="C"><participant id="P" name="P"/></collaboration><bpmndi:BPMNDiagram id="d"><bpmndi:BPMNPlane id="pl" bpmnElement="C"><bpmndi:BPMNShape id="s" bpmnElement="P" isHorizontal="false"><dc:Bounds x="0" y="0" width="100" height="400"/></bpmndi:BPMNShape></bpmndi:BPMNPlane></bpmndi:BPMNDiagram></definitions>`)
	if !elementoDe(t, v, "participante:P").Vertical {
		t.Error("participante vertical no marcado")
	}
}
