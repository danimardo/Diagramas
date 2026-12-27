package composicion

import (
	"context"
	"strings"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/documents/ejemplos"
)

// 002 CA-020d: todos los ejemplos se analizan y se dibujan sin diagnósticos.
func TestEjemplosDeTodosLosLenguajesSeDibujan(t *testing.T) {
	m := abrir(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancelar()
	lenguajes := map[string]diagrams.Lenguaje{"dbml": diagrams.LenguajeDBML, "mermaid": diagrams.LenguajeMermaid,
		"plantuml": diagrams.LenguajeSecuencias, "diagrams": diagrams.LenguajeSecuencias, "bpmn": diagrams.LenguajeBPMN}
	for tipo := range documents.TiposAdmitidos {
		vistos := map[string]bool{}
		for _, idioma := range []string{"es", "en", "pt", "fr"} {
			texto, ok := ejemplos.Texto(tipo, idioma)
			if !ok || strings.Contains(texto, "{{") {
				t.Fatalf("%s %s: sin ejemplo o con huecos:\n%s", tipo, idioma, texto)
			}
			if vistos[texto] {
				t.Errorf("%s %s repite el texto de otro idioma", tipo, idioma)
			}
			vistos[texto] = true
			sintaxis := ""
			if lenguajes[tipo] == diagrams.LenguajeSecuencias {
				sintaxis = tipo
			}
			r, err := m.Escena(ctx, lenguajes[tipo], sintaxis, texto)
			if err != nil || r.Escena == nil || len(r.Diagnosticos) != 0 {
				t.Errorf("%s %s: %v %+v\n%s", tipo, idioma, err, r.Diagnosticos, texto)
				continue
			}
			if len(r.Escena.Elementos) < 3 {
				t.Errorf("%s %s: solo %d elementos", tipo, idioma, len(r.Escena.Elementos))
			}
		}
	}
	for _, c := range [][2]string{{"dbml", "de"}, {"dbml", ""}, {"otro", "es"}, {"../ejemplos", "es"}} {
		if _, ok := ejemplos.Texto(c[0], c[1]); ok {
			t.Errorf("%v no debe tener ejemplo", c)
		}
	}
}
