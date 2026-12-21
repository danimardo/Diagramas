package editing

import (
	"errors"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/dbml"
	"diagramas/internal/validation"
)

// T003 · Los cuatro adaptadores se registran con su matriz aprobada, que
// cumple RF-116 (toda operación no admitida lleva motivo).
func TestRegistroConLosCuatroAdaptadores(t *testing.T) {
	r := reales(t)
	for _, l := range []diagrams.Lenguaje{diagrams.LenguajeDBML, diagrams.LenguajeSecuencias, diagrams.LenguajeBPMN, diagrams.LenguajeMermaid} {
		e, ok := r.Obtener(l)
		if !ok {
			t.Fatalf("falta el editor de %s", l)
		}
		cs := e.Capacidades()
		if len(cs) == 0 {
			t.Fatalf("%s sin matriz", l)
		}
		for _, c := range cs {
			if c.Lenguaje != l {
				t.Errorf("%s publica una fila de %s", l, c.Lenguaje)
			}
		}
	}
	// Mermaid publica una matriz por familia: flowchart y sequence difieren.
	flujo := r.Capacidades(diagrams.LenguajeMermaid, corpus(t, "flujo.mmd"))
	sec := r.Capacidades(diagrams.LenguajeMermaid, corpus(t, "secuencia.mmd"))
	if estadoDeOp(flujo, "mover") != NoAdmitida || estadoDeOp(sec, "mover-redimensionar") != Admitida {
		t.Fatalf("matrices de Mermaid: flujo %+v; secuencia %+v", flujo, sec)
	}
}

func estadoDeOp(cs []Capacidad, op string) Estado {
	for _, c := range cs {
		if c.Operacion == op {
			return c.Estado
		}
	}
	return ""
}

func motivoDeOp(cs []Capacidad, op string) string {
	for _, c := range cs {
		if c.Operacion == op {
			return c.Motivo
		}
	}
	return ""
}

type casoMatriz struct {
	nombre    string
	lenguaje  diagrams.Lenguaje
	archivo   string
	op        OperacionGrafica
	etiqueta  string // si no hay ElementoID, se busca por etiqueta
	esperado  string // subcadena que debe aparecer tras aplicar; vacío = complemento
	noAdmite  string // motivo esperado si la operación no se admite
	quitarAnt string // subcadena que debe desaparecer
}

// T014 · CA-116: en cada lenguaje, el mínimo común cambia solo lo que toca y
// conserva comentarios; una operación no admitida aparece deshabilitada con
// su motivo y la fuente no cambia. En Mermaid (salvo secuencias) mover y
// redimensionar están deshabilitados con su motivo.
func TestMatricesMinimoComun(t *testing.T) {
	r := reales(t)
	casos := []casoMatriz{
		// DBML (D-006-2)
		{nombre: "dbml mover", lenguaje: diagrams.LenguajeDBML, archivo: "tienda.dbml", op: OperacionGrafica{Tipo: "mover", ElementoID: dbml.IDTabla("public", "clientes")}},
		{nombre: "dbml estilo", lenguaje: diagrams.LenguajeDBML, archivo: "tienda.dbml", op: OperacionGrafica{Tipo: "estilo", ElementoID: dbml.IDTabla("public", "clientes")}},
		{nombre: "dbml renombrar columna", lenguaje: diagrams.LenguajeDBML, archivo: "tienda.dbml",
			op:       OperacionGrafica{Tipo: "renombrar-columna", ElementoID: dbml.IDColumna("public", "clientes", "email"), Parametros: map[string]string{"nombre": "correo"}},
			esperado: "  correo varchar\n", quitarAnt: "email"},
		{nombre: "dbml cambiar tipo", lenguaje: diagrams.LenguajeDBML, archivo: "tienda.dbml",
			op:       OperacionGrafica{Tipo: "cambiar-tipo", ElementoID: dbml.IDColumna("public", "clientes", "nombre"), Parametros: map[string]string{"tipo": "text"}},
			esperado: "  nombre   text   [not null]\n"},
		{nombre: "dbml no admitida", lenguaje: diagrams.LenguajeDBML, archivo: "tienda.dbml",
			op: OperacionGrafica{Tipo: "mover-columna", ElementoID: dbml.IDColumna("public", "clientes", "email")}, noAdmite: "ambigua"},
		// Secuencias (D-007-3)
		{nombre: "secuencias mover", lenguaje: diagrams.LenguajeSecuencias, archivo: "secuencia.seq", op: OperacionGrafica{Tipo: "mover-redimensionar", ElementoID: "participante:A"}},
		{nombre: "secuencias estilos", lenguaje: diagrams.LenguajeSecuencias, archivo: "secuencia.seq", op: OperacionGrafica{Tipo: "estilos", ElementoID: "participante:A"}},
		{nombre: "secuencias etiqueta", lenguaje: diagrams.LenguajeSecuencias, archivo: "secuencia.seq",
			op:       OperacionGrafica{Tipo: "cambiar-etiqueta", ElementoID: "participante:A", Parametros: map[string]string{"etiqueta": "Comprador"}},
			esperado: "participant A as Comprador\n", quitarAnt: "Cliente"},
		{nombre: "secuencias no admitida", lenguaje: diagrams.LenguajeSecuencias, archivo: "secuencia.seq",
			op: OperacionGrafica{Tipo: "mover-entre-fragmentos", ElementoID: "participante:A"}, noAdmite: "SEQ-EDICION-CAMBIA-ESTRUCTURA"},
		// BPMN (D-008-1)
		{nombre: "bpmn mover", lenguaje: diagrams.LenguajeBPMN, archivo: "pedido.bpmn", etiqueta: "Revisar pedido",
			op: OperacionGrafica{Tipo: "mover", Parametros: map[string]string{"x": "10", "y": "20", "ancho": "100", "alto": "80"}}},
		{nombre: "bpmn estilo", lenguaje: diagrams.LenguajeBPMN, archivo: "pedido.bpmn", etiqueta: "Revisar pedido", op: OperacionGrafica{Tipo: "estilo"}},
		{nombre: "bpmn renombrar", lenguaje: diagrams.LenguajeBPMN, archivo: "pedido.bpmn", etiqueta: "Revisar pedido",
			op:       OperacionGrafica{Tipo: "renombrar", Parametros: map[string]string{"nombre": "Revisar el pedido"}},
			esperado: `<bpmn:userTask   id="Revisar"   name="Revisar el pedido" />`},
		{nombre: "bpmn no admitida", lenguaje: diagrams.LenguajeBPMN, archivo: "pedido.bpmn", etiqueta: "Revisar pedido",
			op: OperacionGrafica{Tipo: "editar-ejecutable"}, noAdmite: "contenido-ejecutable"},
		// Mermaid (D-009-2): estilos y etiquetas; mover y redimensionar no.
		{nombre: "mermaid estilos", lenguaje: diagrams.LenguajeMermaid, archivo: "flujo.mmd", etiqueta: "Revisar pedido", op: OperacionGrafica{Tipo: "estilos"}},
		{nombre: "mermaid etiqueta", lenguaje: diagrams.LenguajeMermaid, archivo: "flujo.mmd", etiqueta: "Revisar pedido",
			op:       OperacionGrafica{Tipo: "cambiar-etiqueta", Parametros: map[string]string{"etiqueta": "Comprobar pedido"}},
			esperado: "revisar[Comprobar pedido]", quitarAnt: "Revisar pedido"},
		{nombre: "mermaid mover", lenguaje: diagrams.LenguajeMermaid, archivo: "flujo.mmd", etiqueta: "Revisar pedido",
			op: OperacionGrafica{Tipo: "mover"}, noAdmite: "MMD-EDICION-DISTRIBUCION-AUTOMATICA"},
		{nombre: "mermaid redimensionar", lenguaje: diagrams.LenguajeMermaid, archivo: "flujo.mmd", etiqueta: "Revisar pedido",
			op: OperacionGrafica{Tipo: "redimensionar"}, noAdmite: "MMD-EDICION-DISTRIBUCION-AUTOMATICA"},
		{nombre: "mermaid secuencia mover", lenguaje: diagrams.LenguajeMermaid, archivo: "secuencia.mmd", op: OperacionGrafica{Tipo: "mover-redimensionar", ElementoID: "participante:A"}},
		{nombre: "mermaid secuencia etiqueta", lenguaje: diagrams.LenguajeMermaid, archivo: "secuencia.mmd",
			op:       OperacionGrafica{Tipo: "cambiar-etiqueta", ElementoID: "participante:A", Parametros: map[string]string{"etiqueta": "Comprador"}},
			esperado: "  participant A as Comprador\n", quitarAnt: "Cliente"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			texto := corpus(t, c.archivo)
			original := texto
			op := c.op
			if c.etiqueta != "" {
				op.ElementoID = idPorEtiqueta(t, c.lenguaje, texto, c.etiqueta)
			}
			e, _ := r.Obtener(c.lenguaje)
			caps := r.Capacidades(c.lenguaje, texto)
			res, err := e.Proponer(t.Context(), fuente(texto), nil, op)
			if texto != original {
				t.Fatal("Proponer no debe modificar la fuente")
			}
			if c.noAdmite != "" {
				v, ok := errors.AsType[*validation.Error](err)
				if !ok || v.Codigo != CodigoNoAdmitida || v.Parametros["motivo"] != c.noAdmite {
					t.Fatalf("se esperaba EDI-NO-ADMITIDA (%s): %v", c.noAdmite, err)
				}
				if estadoDeOp(caps, op.Tipo) != NoAdmitida || motivoDeOp(caps, op.Tipo) != c.noAdmite {
					t.Fatalf("la matriz debe deshabilitarla con su motivo: %+v", caps)
				}
				return
			}
			if err != nil {
				t.Fatalf("Proponer: %v", err)
			}
			if estadoDeOp(caps, op.Tipo) == NoAdmitida {
				t.Fatalf("la matriz la deshabilita: %+v", caps)
			}
			if c.esperado == "" {
				if !res.SoloComplemento || len(res.Cambios) != 0 {
					t.Fatalf("se esperaba solo complemento: %+v", res)
				}
				return
			}
			if res.SoloComplemento || res.Regeneracion || len(res.Cambios) != 1 {
				t.Fatalf("se esperaba un único cambio mínimo: %+v", res)
			}
			despues := comprobarPreservacion(t, texto, res)
			if !strings.Contains(despues, c.esperado) {
				t.Fatalf("falta %q en:\n%s", c.esperado, despues)
			}
			if c.quitarAnt != "" && strings.Count(despues, c.quitarAnt) != strings.Count(texto, c.quitarAnt)-1 {
				t.Fatalf("debe desaparecer una sola aparición de %q:\n%s", c.quitarAnt, despues)
			}
		})
	}
}

// CA-116 · Las operaciones de la matriz de 007 sin edición mínima en 007 se
// publican deshabilitadas con motivo, nunca admitidas sin poder aplicarse.
func TestSecuenciasOperacionesPendientes(t *testing.T) {
	cs := NuevoEditorSecuencias().Capacidades()
	for _, op := range []string{"reordenar-participantes", "cambiar-tipo-mensaje", "crear", "borrar"} {
		if estadoDeOp(cs, op) != NoAdmitida || motivoDeOp(cs, op) != MotivoPendiente {
			t.Errorf("%s: %s %s", op, estadoDeOp(cs, op), motivoDeOp(cs, op))
		}
	}
	_, err := NuevoEditorSecuencias().Proponer(t.Context(), fuente("participant A\n"), nil, OperacionGrafica{Tipo: "crear"})
	if !validation.Es(err, CodigoNoAdmitida) {
		t.Fatalf("crear: %v", err)
	}
}

// 007 H-1: el editor de secuencias usa la sintaxis del tipo del documento, no la del contenido.
func TestEditorSecuenciasUsaLaSintaxisDelTipo(t *testing.T) {
	t.Parallel()
	texto := "participant A\nparticipant B\nA -> B : pedir\n"
	f := languages.Fuente{DocumentoID: "d", Revision: 1, Texto: texto}
	e := NuevoEditorSecuencias()
	f.Sintaxis = "diagrams"
	delTipo, err := e.Fragmentos(t.Context(), f)
	if err != nil || len(delTipo) == 0 {
		t.Fatalf("diagrams: %+v %v", delTipo, err)
	}
	f.Sintaxis = "plantuml" // un .puml sin @startuml: el analizador de PlantUML lo rechaza, no se edita
	if fr, err := e.Fragmentos(t.Context(), f); err != nil || len(fr) != 0 {
		t.Fatalf("plantuml sin @startuml no debe editarse como Diagrams: %+v %v", fr, err)
	}
	f.Sintaxis = ""
	if fr, _ := e.Fragmentos(t.Context(), f); len(fr) == 0 {
		t.Fatal("sin tipo se detecta por el contenido")
	}
}
