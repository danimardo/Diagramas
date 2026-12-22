package adaptador

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/sequence"
	"diagramas/internal/text"
)

func corpus(t *testing.T, nombre string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "tests", "corpus", "secuencias", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func solicitud(fuente string) diagrams.SolicitudEscena {
	return diagrams.SolicitudEscena{DocumentoID: "doc", Revision: 3, Lenguaje: diagrams.LenguajeSecuencias, Fuente: fuente, OperacionID: "op"}
}

func TestDetectar(t *testing.T) {
	t.Parallel()
	casos := map[string]sequence.Sintaxis{
		"@startuml\nA -> B\n@enduml": sequence.SintaxisPlantUML,
		"' c\n\n  @startuml\nA -> B": sequence.SintaxisPlantUML,
		"sequenceDiagram\nA->>B: x":  sequence.SintaxisDiagrams,
		"participant A\nA->>B: x":    sequence.SintaxisDiagrams,
		"":                           sequence.SintaxisDiagrams,
	}
	for fuente, want := range casos {
		if got := Detectar(fuente); got != want {
			t.Errorf("Detectar(%q) = %s, quiero %s", fuente, got, want)
		}
	}
}

func TestMotorCapacidadesYEscena(t *testing.T) {
	t.Parallel()
	m := NuevoMotor()
	c := m.Capacidades()
	if c.Motor.Nombre == "" || len(c.Lenguajes) != 1 || c.Lenguajes[0] != diagrams.LenguajeSecuencias {
		t.Fatalf("capacidades %+v", c)
	}
	for _, archivo := range []string{"pedido.puml", "opt-par.seq", "grupo-ref.puml", "notas.seq", "hostil-include.puml"} {
		r, err := m.Renderizar(t.Context(), solicitud(corpus(t, archivo)))
		if err != nil || r.Escena == nil {
			t.Fatalf("%s: %+v %v", archivo, r, err)
		}
		e := *r.Escena
		if e.DocumentoID != "doc" || e.Revision != 3 || e.Estado != diagrams.Vigente || e.Motor != c.Motor || r.OperacionID != "op" {
			t.Fatalf("%s: cabecera %+v", archivo, e)
		}
		if err := e.Validar(); err != nil {
			t.Fatalf("%s: %v", archivo, err)
		}
		for _, d := range r.Diagnosticos {
			if d.DocumentoID != "doc" || d.Validar() != nil {
				t.Fatalf("%s: diagnóstico %+v", archivo, d)
			}
		}
	}
}

// PAR-032 (T023): opt y par se distinguen en la escena en las tres
// sintaxis y se conservan al reabrir.
func TestOptYParEnLasTresSintaxis(t *testing.T) {
	t.Parallel()
	for _, archivo := range []string{"opt-par.seq", "opt-par.mmd", "opt-par.puml"} {
		s := sintaxisDe(archivo)
		r, err := RenderizarSintaxis(t.Context(), solicitud(corpus(t, archivo)), s)
		if err != nil || r.Escena == nil {
			t.Fatalf("%s: %v", archivo, err)
		}
		var tipos []string
		for _, el := range r.Escena.Elementos {
			if strings.HasPrefix(el.Tipo, "fragmento-") {
				tipos = append(tipos, el.Tipo)
			}
		}
		if strings.Join(tipos, ",") != "fragmento-opt,fragmento-par" {
			t.Fatalf("%s: fragmentos %v", archivo, tipos)
		}
		// Reabrir: emitir y volver a analizar conserva opt y par.
		res := Analizar(corpus(t, archivo), s)
		texto, _ := Emitir(res.Secuencia, s)
		if sequence.Resumen(Analizar(texto, s).Secuencia) != sequence.Resumen(res.Secuencia) {
			t.Fatalf("%s: no se conserva al reabrir:\n%s", archivo, texto)
		}
	}
}

func sintaxisDe(archivo string) sequence.Sintaxis {
	switch filepath.Ext(archivo) {
	case ".mmd":
		return sequence.SintaxisMermaid
	case ".puml":
		return sequence.SintaxisPlantUML
	}
	return sequence.SintaxisDiagrams
}

func TestMotorSinEscenaAnteErrorDeSintaxisOTipo(t *testing.T) {
	t.Parallel()
	m := NuevoMotor()
	for _, archivo := range []string{"error-linea.seq", "tipo-clases.puml"} {
		r, err := m.Renderizar(t.Context(), solicitud(corpus(t, archivo)))
		if err != nil || r.Escena != nil || len(r.Diagnosticos) == 0 {
			t.Fatalf("%s: %+v %v", archivo, r, err)
		}
	}
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	if _, err := m.Renderizar(ctx, solicitud("A->>B: x")); err == nil {
		t.Fatal("contexto cancelado sin error")
	}
	if _, err := RenderizarSintaxis(t.Context(), solicitud("x"), "otra"); err == nil {
		t.Fatal("sintaxis desconocida sin error")
	}
}

func TestLenguajeCumpleElContrato(t *testing.T) {
	t.Parallel()
	l := Lenguaje{}
	for _, archivo := range []string{"pedido.puml", "participantes.seq", "notas.puml"} {
		fuente := corpus(t, archivo)
		f := languages.Fuente{DocumentoID: "doc", Revision: 1, Texto: fuente}
		if err := languages.Verificar(l, f, nil); err != nil {
			t.Fatalf("%s: %v", archivo, err)
		}
		simbolos := l.Simbolos(f)
		def := 0
		for _, s := range simbolos {
			if s.Definicion {
				def++
			}
		}
		if def == 0 || len(simbolos) <= def {
			t.Fatalf("%s: símbolos %+v", archivo, simbolos)
		}
	}
	// Corrección determinista: falta @enduml.
	fuente := "@startuml\nA -> B : x\n"
	f := languages.Fuente{DocumentoID: "doc", Revision: 2, Texto: fuente}
	diags := Analizar(fuente, sequence.SintaxisPlantUML).Diagnosticos
	cs := l.Correcciones(f, diags)
	if len(cs) != 1 {
		t.Fatalf("correcciones %+v", cs)
	}
	if err := languages.Verificar(l, f, diags); err != nil {
		t.Fatal(err)
	}
	c := cs[0].Cambios[0]
	nuevo, err := text.Reemplazar(fuente, c.Desde, c.Hasta, c.Texto)
	if err != nil {
		t.Fatal(err)
	}
	if r := Analizar(nuevo, sequence.SintaxisPlantUML); len(r.Diagnosticos) != 0 {
		t.Fatalf("tras corregir: %q %+v", nuevo, r.Diagnosticos)
	}
	if len(l.Reglas()) == 0 {
		t.Fatal("sin reglas")
	}
}

// 007 H-1: la sintaxis la fija el tipo del documento; Detectar solo decide
// cuando no hay tipo.
func TestSintaxisFijadaPorElTipoDelDocumento(t *testing.T) {
	t.Parallel()
	m := NuevoMotor()
	conTipo := func(fuente, sintaxis string) diagrams.SolicitudEscena {
		s := solicitud(fuente)
		s.Sintaxis = sintaxis
		return s
	}
	// Un .puml sin @startuml es PlantUML: diagnóstico y sin escena, sin inventar.
	sinInicio := "A -> B : pedir\n"
	if r, err := m.Renderizar(t.Context(), conTipo(sinInicio, "plantuml")); err != nil || r.Escena != nil || len(r.Diagnosticos) == 0 {
		t.Fatalf(".puml sin @startuml: %+v %v", r, err)
	}
	// Sin tipo (sin pista), la misma fuente se detecta como Diagrams y se dibuja.
	if r, err := m.Renderizar(t.Context(), conTipo(sinInicio, "")); err != nil || r.Escena == nil {
		t.Fatalf("sin tipo: %+v %v", r, err)
	}
	// Un .seq que empieza por @startuml se trata como Diagrams, no como PlantUML.
	plantuml := "@startuml\nA -> B : pedir\n@enduml\n"
	esperado, err := RenderizarSintaxis(t.Context(), solicitud(plantuml), sequence.SintaxisDiagrams)
	if err != nil {
		t.Fatal(err)
	}
	r, err := m.Renderizar(t.Context(), conTipo(plantuml, "diagrams"))
	if err != nil || (r.Escena == nil) != (esperado.Escena == nil) || len(r.Diagnosticos) != len(esperado.Diagnosticos) {
		t.Fatalf(".seq con @startuml: %+v / %+v %v", r, esperado, err)
	}
	if r2, _ := m.Renderizar(t.Context(), conTipo(plantuml, "plantuml")); r2.Escena == nil {
		t.Fatal("el mismo texto como plantuml sí se dibuja")
	}
	if r.Escena != nil {
		t.Fatal("el mismo texto como diagrams no debe dibujarse como PlantUML")
	}
}

func TestLenguajeUsaLaSintaxisDeLaFuente(t *testing.T) {
	t.Parallel()
	l := Lenguaje{}
	texto := "participant A\nparticipant B\nA -> B : pedir\n"
	conTipo := func(s string) languages.Fuente {
		return languages.Fuente{DocumentoID: "doc", Revision: 1, Texto: texto, Sintaxis: s}
	}
	// Con el tipo plantuml se aplica el analizador de PlantUML, sea cual sea el contenido.
	r := Analizar(texto, sequence.SintaxisPlantUML)
	quiere := 0
	if r.Secuencia != nil {
		quiere = len(r.Secuencia.Participantes)
	}
	definiciones := 0
	for _, x := range l.Simbolos(conTipo("plantuml")) {
		if x.Definicion {
			definiciones++
		}
	}
	if definiciones != quiere {
		t.Fatalf("símbolos con tipo plantuml: %d definiciones, el analizador de PlantUML da %d", definiciones, quiere)
	}
	if len(l.Simbolos(conTipo("diagrams"))) == 0 || len(l.Simbolos(conTipo(""))) == 0 {
		t.Fatal("con sintaxis Diagrams o sin tipo se publican los símbolos")
	}
}

func TestSolicitudRechazaUnaSintaxisDesconocida(t *testing.T) {
	t.Parallel()
	s := solicitud("A -> B")
	s.Sintaxis = "otra"
	if err := s.Validar([]diagrams.Lenguaje{diagrams.LenguajeSecuencias}); err == nil {
		t.Fatal("sintaxis desconocida sin error")
	}
	for _, ok := range []string{"", "diagrams", "plantuml"} {
		s.Sintaxis = ok
		if err := s.Validar([]diagrams.Lenguaje{diagrams.LenguajeSecuencias}); err != nil {
			t.Fatalf("%q: %v", ok, err)
		}
	}
	if diagrams.SintaxisDeTipo("plantuml") != "plantuml" || diagrams.SintaxisDeTipo("diagrams") != "diagrams" || diagrams.SintaxisDeTipo("dbml") != "" || diagrams.SintaxisDeTipo("mermaid") != "" {
		t.Fatal("SintaxisDeTipo")
	}
}
