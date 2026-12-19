package bpmn

import (
	"context"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

func solicitud(fuente string) diagrams.SolicitudEscena {
	return diagrams.SolicitudEscena{DocumentoID: "doc", Revision: 3, Lenguaje: diagrams.LenguajeBPMN, Fuente: fuente, OperacionID: "op"}
}

func renderizar(t *testing.T, fuente string) diagrams.ResultadoEscena {
	t.Helper()
	m := NuevoMotor(analizadorDePrueba(t))
	r, err := m.Renderizar(t.Context(), solicitud(fuente))
	if err != nil {
		t.Fatal(err)
	}
	if r.Estado != diagrams.Terminada || r.OperacionID != "op" {
		t.Fatalf("resultado: %+v", r)
	}
	for _, d := range r.Diagnosticos {
		if d.DocumentoID != "doc" || d.Validar() != nil {
			t.Fatalf("diagnóstico: %+v", d)
		}
	}
	if r.Escena != nil {
		if err := r.Escena.Validar(); err != nil {
			t.Fatal(err)
		}
		if r.Escena.DocumentoID != "doc" || r.Escena.Revision != 3 || r.Escena.Estado != diagrams.Vigente || r.Escena.Motor.Nombre != "bpmn-moddle" || r.Escena.Motor.Version != VersionBPMN {
			t.Fatalf("escena: %+v", r.Escena)
		}
	}
	return r
}

func TestMotorCapacidades(t *testing.T) {
	c := NuevoMotor(nil).Capacidades()
	if !slices.Equal(c.Lenguajes, []diagrams.Lenguaje{diagrams.LenguajeBPMN}) || c.Motor.Version != VersionBPMN {
		t.Errorf("capacidades: %+v", c)
	}
}

func TestMotorCorpus(t *testing.T) {
	for _, n := range []string{"pedido.bpmn", "di.bpmn", "colaboracion.bpmn", "texto/pedido.bpmn"} {
		r := renderizar(t, corpus(t, n))
		if r.Escena == nil || len(r.Diagnosticos) != 0 {
			t.Errorf("%s: %v", n, codigos(r.Diagnosticos))
		}
	}
}

func TestMotorEjecutableSeMarcaSinEjecutar(t *testing.T) {
	r := renderizar(t, corpus(t, "ejecutable.bpmn"))
	if r.Escena == nil {
		t.Fatal("sin escena")
	}
	for _, d := range r.Diagnosticos {
		if d.Codigo != CodigoNoSeEjecuta || d.Gravedad != diagrams.Informacion || d.SuspendeGuardado() {
			t.Errorf("diagnóstico: %+v", d)
		}
	}
	if len(r.Diagnosticos) != 5 {
		t.Errorf("diagnósticos: %v", codigos(r.Diagnosticos))
	}
	// La sintaxis textual también marca las tareas script.
	r = renderizar(t, "script s \"Calcular\"\n")
	if len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != CodigoNoSeEjecuta {
		t.Errorf("textual: %v", codigos(r.Diagnosticos))
	}
}

func TestMotorErroresYRecuperacion(t *testing.T) {
	// Rechazo previo: sin escena y con el diagnóstico de sintaxis.
	r := renderizar(t, corpus(t, "hostil/entidad-externa.bpmn"))
	if r.Escena != nil || len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != CodigoDTDRechazada || !r.Diagnosticos[0].SuspendeGuardado() {
		t.Fatalf("XXE: %+v", r)
	}
	// Rama sin destino: hay escena y un error semántico localizado.
	r = renderizar(t, corpus(t, "rama-sin-destino.bpmn"))
	if r.Escena == nil || !slices.Equal(codigos(r.Diagnosticos), []string{CodigoRamaSinDestino}) || r.Diagnosticos[0].SuspendeGuardado() {
		t.Fatalf("rama: %+v", r.Diagnosticos)
	}
	r = renderizar(t, corpus(t, "texto/rama-sin-destino.bpmn"))
	if r.Escena == nil || !slices.Equal(codigos(r.Diagnosticos), []string{CodigoRamaSinDestino}) {
		t.Fatalf("rama textual: %+v", r.Diagnosticos)
	}
	// Línea textual no reconocida: error de sintaxis con su línea.
	r = renderizar(t, "start a\nesto no vale\n")
	if len(r.Diagnosticos) != 1 || r.Diagnosticos[0].Codigo != CodigoTextoNoReconocido || r.Diagnosticos[0].Parametros["linea"] != "2" {
		t.Fatalf("textual: %+v", r.Diagnosticos)
	}
	// XML que bpmn-moddle no lee: sin escena.
	r = renderizar(t, `<bpmn:definitions xmlns:bpmn="http://www.omg.org/spec/BPMN/20100524/MODEL"><bpmn:process id="P"><bpmn:task id="T" name="x"/></bpmn:proces></bpmn:definitions>`)
	if r.Escena != nil || r.Diagnosticos[0].Codigo != CodigoXMLNoValido {
		t.Fatalf("roto: %+v", r)
	}
	// Recuperación: la siguiente fuente válida se dibuja.
	r = renderizar(t, corpus(t, "pedido.bpmn"))
	if r.Escena == nil || len(r.Diagnosticos) != 0 {
		t.Fatalf("recuperación: %+v", r.Diagnosticos)
	}
}

func TestMotorCancelado(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	// Una fuente nueva (no está en caché) llega al anfitrión, que respeta la
	// cancelación.
	_, err := m.Renderizar(ctx, solicitud(strings.Replace(corpus(t, "di.bpmn"), "Hacer algo", "Hacer otra cosa", 1)))
	if !validation.Es(err, diagrams.CodigoCancelada) {
		t.Errorf("error = %v", err)
	}
}

func TestLenguajeContrato(t *testing.T) {
	l := NuevoLenguaje(analizadorDePrueba(t))
	for _, n := range []string{"pedido.bpmn", "colaboracion.bpmn", "ejecutable.bpmn", "rama-sin-destino.bpmn", "texto/pedido.bpmn", "texto/rama-sin-destino.bpmn", "hostil/dtd.bpmn"} {
		f := languages.Fuente{DocumentoID: "doc", Revision: 2, Texto: corpus(t, n)}
		r := renderizar(t, f.Texto)
		if err := languages.Verificar(l, f, r.Diagnosticos); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
	if l.Correcciones(languages.Fuente{}, nil) != nil {
		t.Error("BPMN no propone correcciones deterministas")
	}
}

func TestLenguajeSimbolos(t *testing.T) {
	l := NuevoLenguaje(analizadorDePrueba(t))
	f := corpus(t, "pedido.bpmn")
	s := l.Simbolos(languages.Fuente{DocumentoID: "doc", Texto: f})
	var defs, refs []string
	for _, x := range s {
		if x.Definicion {
			defs = append(defs, x.Tipo+":"+x.Nombre)
		} else {
			refs = append(refs, x.Tipo+":"+x.Nombre+"@"+fragmento(t, f, x.Rango))
		}
	}
	for _, d := range []string{"proceso:Proceso_Pedido", "participante:Tienda", "carril:Ventas", "compuerta:¿Hay existencias?", "evento:Pedido recibido", "tarea:Revisar pedido", "flujo:F3"} {
		if !slices.Contains(defs, d) {
			t.Errorf("falta la definición %s en %v", d, defs)
		}
	}
	// Las referencias señalan el valor del atributo (sourceRef, targetRef,
	// flowNodeRef y processRef).
	for _, r := range []string{"compuerta:¿Hay existencias?@Decision", "tarea:Enviar pedido@Enviar", "proceso:Proceso_Pedido@Proceso_Pedido"} {
		if !slices.Contains(refs, r) {
			t.Errorf("falta la referencia %s en %v", r, refs)
		}
	}
	// Textual: referencias exactas a los extremos de los flujos.
	ft := corpus(t, "texto/pedido.bpmn")
	n := 0
	for _, x := range l.Simbolos(languages.Fuente{DocumentoID: "doc", Texto: ft}) {
		if !x.Definicion && x.Nombre == "¿Hay existencias?" && fragmento(t, ft, x.Rango) == "gw" {
			n++
		}
	}
	if n != 3 {
		t.Errorf("referencias a gw: %d", n)
	}
	if l.Simbolos(languages.Fuente{Texto: corpus(t, "hostil/dtd.bpmn")}) != nil {
		t.Error("una fuente rechazada no tiene símbolos")
	}
	if NuevoLenguaje(nil).Simbolos(languages.Fuente{Texto: f}) != nil {
		t.Error("sin analizador no hay símbolos")
	}
}
