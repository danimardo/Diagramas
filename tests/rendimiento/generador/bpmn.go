package generador

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

// bpmn genera un proceso con carriles. El elemento 0 es un evento de inicio,
// el último uno de fin y los demás tareas, con una pasarela cada diez. Los
// flujos forman primero una cadena y después saltos hacia delante al azar,
// así que el grafo es acíclico y conexo.
func bpmn(t Tamanos, rng *rand.Rand) ([]byte, error) {
	if t.Carriles < 1 || t.Elementos < 2 || t.Carriles > t.Elementos {
		return nil, invalido("bpmn con %d carriles y %d elementos", t.Carriles, t.Elementos)
	}
	if t.Flujos < t.Elementos-1 || t.Flujos > t.Elementos*(t.Elementos-1)/2 {
		return nil, invalido("bpmn con %d flujos para %d elementos (entre %d y %d)", t.Flujos, t.Elementos, t.Elementos-1, t.Elementos*(t.Elementos-1)/2)
	}
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL" id="Definiciones" targetNamespace="http://diagramas.local/rendimiento">` + "\n")
	b.WriteString(`  <bpmn:process id="Proceso" isExecutable="false">` + "\n")
	b.WriteString(`    <bpmn:laneSet id="Carriles">` + "\n")
	for c := range t.Carriles {
		fmt.Fprintf(&b, "      <bpmn:lane id=\"Carril_%02d\" name=\"Carril %d\">\n", c, c)
		for e := c * t.Elementos / t.Carriles; e < (c+1)*t.Elementos/t.Carriles; e++ {
			fmt.Fprintf(&b, "        <bpmn:flowNodeRef>E%04d</bpmn:flowNodeRef>\n", e)
		}
		b.WriteString("      </bpmn:lane>\n")
	}
	b.WriteString("    </bpmn:laneSet>\n")
	for e := range t.Elementos {
		tipo := "task"
		switch {
		case e == 0:
			tipo = "startEvent"
		case e == t.Elementos-1:
			tipo = "endEvent"
		case e%10 == 0:
			tipo = "exclusiveGateway"
		}
		fmt.Fprintf(&b, "    <bpmn:%s id=\"E%04d\" name=\"Elemento %d\" />\n", tipo, e, e)
	}
	n := 0
	flujo := func(o, d int) {
		fmt.Fprintf(&b, "    <bpmn:sequenceFlow id=\"F%05d\" sourceRef=\"E%04d\" targetRef=\"E%04d\" />\n", n, o, d)
		n++
	}
	vistos := map[[2]int]bool{}
	for e := range t.Elementos - 1 {
		flujo(e, e+1)
		vistos[[2]int{e, e + 1}] = true
	}
	for n < t.Flujos {
		o := rng.IntN(t.Elementos - 1)
		d := o + 1 + rng.IntN(t.Elementos-1-o)
		if vistos[[2]int{o, d}] {
			continue
		}
		vistos[[2]int{o, d}] = true
		flujo(o, d)
	}
	b.WriteString("  </bpmn:process>\n</bpmn:definitions>\n")
	return []byte(b.String()), nil
}
