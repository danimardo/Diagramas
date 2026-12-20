package bpmn

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/xmlsafe"
)

// canonica reduce un documento a su forma semántica: cada elemento con su
// profundidad, nombre resuelto, atributos ordenados (sin declaraciones de
// espacios de nombres, que el escritor puede reordenar o renombrar) y texto.
// Los comentarios y el formato no cuentan.
func canonica(t *testing.T, fuente string) []string {
	t.Helper()
	doc, err := xmlsafe.Revisar(fuente, xmlsafe.TopesPorOmision)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(doc.Nodos))
	for _, n := range doc.Nodos {
		var attrs []string
		for _, a := range n.Atributos {
			if a.Espacio == "xmlns" || (a.Espacio == "" && a.Local == "xmlns") {
				continue
			}
			v := a.Valor
			if a.Espacio == "http://www.w3.org/2001/XMLSchema-instance" && a.Local == "type" {
				// xsi:type lleva un prefijo que el escritor puede cambiar.
				_, v, _ = strings.Cut(v, ":")
			}
			attrs = append(attrs, a.Espacio+"|"+a.Local+"="+v)
		}
		slices.Sort(attrs)
		out = append(out, strings.Repeat(" ", n.Profundidad)+"{"+n.Espacio+"}"+n.Local+" "+strings.Join(attrs, " ")+" «"+n.Texto+"»")
	}
	return out
}

// TestPilotoFormato: con otro formato (tabuladores, comillas simples, orden
// de atributos y prefijo «semantic»), bpmn-moddle conserva el XML semántico
// pero no el formato: reescribir con él cambiaría la fuente de la persona.
func TestPilotoFormato(t *testing.T) {
	an := analizadorDePrueba(t)
	fuente := "<?xml version='1.0' encoding='UTF-8'?>\n<semantic:definitions targetNamespace='urn:x' id='D' xmlns:semantic='http://www.omg.org/spec/BPMN/20100524/MODEL'>\n\t<!-- nota -->\n\t<semantic:process isExecutable='false' id='P'>\n\t\t<semantic:task name='T' id='T'></semantic:task>\n\t</semantic:process>\n</semantic:definitions>\n"
	entrada, _ := json.Marshal(map[string]string{"fuente": fuente})
	salida, err := an.anf.Ejecutar(t.Context(), paqueteJS, "idaYVueltaBpmn", entrada)
	if err != nil {
		t.Fatal(err)
	}
	var r struct {
		XML string `json:"xml"`
	}
	if err := json.Unmarshal(salida, &r); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(canonica(t, fuente), canonica(t, r.XML)) {
		t.Errorf("XML semántico distinto:\n%s", r.XML)
	}
	if r.XML == fuente || strings.Contains(r.XML, "<!--") || strings.Contains(r.XML, "\t") {
		t.Errorf("se esperaba perder comentarios y formato:\n%s", r.XML)
	}
}

// TestPilotoIdaYVuelta (T005, R1-09 y R2-36): bpmn-moddle lee y vuelve a
// escribir cada documento del corpus sin cambios. Se mide si conserva el XML
// semántico, los comentarios y el formato. El resultado se registra en
// research.md; Diagramas no reescribe la fuente con bpmn-moddle.
func TestPilotoIdaYVuelta(t *testing.T) {
	an := analizadorDePrueba(t)
	casos := map[string]bool{ // nombre → se espera el mismo XML semántico
		"pedido.bpmn":           true,
		"di.bpmn":               true,
		"colaboracion.bpmn":     true,
		"ejecutable.bpmn":       true,
		"rama-sin-destino.bpmn": true,
		"extensiones.bpmn":      false, // el elemento BPMN desconocido se pierde
	}
	for nombre, igual := range casos {
		fuente := corpus(t, nombre)
		entrada, _ := json.Marshal(map[string]string{"fuente": fuente})
		salida, err := an.anf.Ejecutar(t.Context(), paqueteJS, "idaYVueltaBpmn", entrada)
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		var r struct {
			XML string `json:"xml"`
		}
		if err := json.Unmarshal(salida, &r); err != nil {
			t.Fatal(err)
		}
		a, b := canonica(t, fuente), canonica(t, r.XML)
		if slices.Equal(a, b) != igual {
			t.Errorf("%s: mismo XML semántico = %v; se esperaba %v\nantes:\n%s\ndespués:\n%s", nombre, !igual, igual, strings.Join(a, "\n"), strings.Join(b, "\n"))
		}
		if strings.Contains(fuente, "<!--") && strings.Contains(r.XML, "<!--") {
			t.Errorf("%s: bpmn-moddle conserva los comentarios; revisar la conclusión de R-006", nombre)
		}
	}
}
