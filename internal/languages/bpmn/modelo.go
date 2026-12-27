// Package bpmn es el adaptador BPMN de 008: revisa el XML por tokens en Go
// (internal/xmlsafe) antes de entregarlo a bpmn-moddle en el anfitrión JS de
// 003, convierte su salida en un modelo propio con los rangos de la pasada de
// tokens, marca el contenido ejecutable sin ejecutarlo (RF-113), produce la
// escena de 003, implementa la interfaz Lenguaje de 004 y publica la matriz
// de edición D-008-1 para 010. La sintaxis textual de Diagrams v0.0.4
// (PAR-007) vive en el subpaquete textual. No depende de Wails.
package bpmn

import (
	"diagramas/internal/diagrams"
)

// Códigos de diagnóstico del modelo (contracts/adaptador.md).
const (
	// CodigoRamaSinDestino: un flujo sin origen o destino, o con uno que no
	// existe. Error con el rango del flujo.
	CodigoRamaSinDestino = "BPMN-RAMA-SIN-DESTINO"
	// CodigoNoSeEjecuta: contenido ejecutable conservado como texto
	// (información, RF-113).
	CodigoNoSeEjecuta = "BPMN-NO-SE-EJECUTA"
	// CodigoElementoNoAdmitido: elemento o atributo BPMN que bpmn-moddle no
	// reconoce; se conserva en la fuente (información).
	CodigoElementoNoAdmitido = "BPMN-ELEMENTO-NO-ADMITIDO"
	// CodigoTextoNoReconocido: línea de la sintaxis textual que no es un
	// carril, un nodo ni un flujo. Añadido por delegación (PAR-007).
	CodigoTextoNoReconocido = "BPMN-TEXTO-NO-RECONOCIDO"
)

// Formato de la fuente.
type Formato string

// Formatos: BPMN 2.0 en XML o la sintaxis textual de Diagrams (PAR-007).
const (
	FormatoXML   Formato = "xml"
	FormatoTexto Formato = "texto"
)

// Tipo de un elemento BPMN, distinguible por forma y nombre (ui-spec).
type Tipo string

// Tipos de elemento.
const (
	TipoEventoInicio       Tipo = "evento-inicio"
	TipoEventoFin          Tipo = "evento-fin"
	TipoEventoIntermedio   Tipo = "evento-intermedio"
	TipoEventoBorde        Tipo = "evento-borde"
	TipoTarea              Tipo = "tarea"
	TipoTareaUsuario       Tipo = "tarea-usuario"
	TipoTareaServicio      Tipo = "tarea-servicio"
	TipoTareaScript        Tipo = "tarea-script"
	TipoTareaEnvio         Tipo = "tarea-envio"
	TipoTareaRecepcion     Tipo = "tarea-recepcion"
	TipoTareaManual        Tipo = "tarea-manual"
	TipoTareaRegla         Tipo = "tarea-regla"
	TipoActividadLlamada   Tipo = "actividad-llamada"
	TipoSubproceso         Tipo = "subproceso"
	TipoCompuertaExclusiva Tipo = "compuerta-exclusiva"
	TipoCompuertaParalela  Tipo = "compuerta-paralela"
	TipoCompuertaInclusiva Tipo = "compuerta-inclusiva"
	TipoCompuertaCompleja  Tipo = "compuerta-compleja"
	TipoCompuertaEventos   Tipo = "compuerta-eventos"
	TipoObjetoDatos        Tipo = "objeto-datos"
	TipoAlmacenDatos       Tipo = "almacen-datos"
	TipoAnotacion          Tipo = "anotacion"
	TipoGrupo              Tipo = "grupo"
	TipoOtro               Tipo = "otro"
)

// tiposBPMN traduce el tipo de bpmn-moddle (sin prefijo).
var tiposBPMN = map[string]Tipo{
	"StartEvent": TipoEventoInicio, "EndEvent": TipoEventoFin,
	"IntermediateThrowEvent": TipoEventoIntermedio, "IntermediateCatchEvent": TipoEventoIntermedio,
	"BoundaryEvent": TipoEventoBorde,
	"Task":          TipoTarea, "UserTask": TipoTareaUsuario, "ServiceTask": TipoTareaServicio, "ScriptTask": TipoTareaScript,
	"SendTask": TipoTareaEnvio, "ReceiveTask": TipoTareaRecepcion, "ManualTask": TipoTareaManual, "BusinessRuleTask": TipoTareaRegla,
	"CallActivity": TipoActividadLlamada,
	"SubProcess":   TipoSubproceso, "Transaction": TipoSubproceso, "AdHocSubProcess": TipoSubproceso,
	"ExclusiveGateway": TipoCompuertaExclusiva, "ParallelGateway": TipoCompuertaParalela, "InclusiveGateway": TipoCompuertaInclusiva,
	"ComplexGateway": TipoCompuertaCompleja, "EventBasedGateway": TipoCompuertaEventos,
	"DataObjectReference": TipoObjetoDatos, "DataObject": TipoObjetoDatos, "DataStoreReference": TipoAlmacenDatos,
	"TextAnnotation": TipoAnotacion, "Group": TipoGrupo,
}

// Familia agrupa los tipos: evento, tarea, compuerta, subproceso o artefacto.
func Familia(t Tipo) string {
	switch t {
	case TipoEventoInicio, TipoEventoFin, TipoEventoIntermedio, TipoEventoBorde:
		return "evento"
	case TipoSubproceso:
		return "subproceso"
	case TipoCompuertaExclusiva, TipoCompuertaParalela, TipoCompuertaInclusiva, TipoCompuertaCompleja, TipoCompuertaEventos:
		return "compuerta"
	case TipoObjetoDatos, TipoAlmacenDatos, TipoAnotacion, TipoGrupo, TipoOtro:
		return "artefacto"
	}
	return "tarea"
}

// TipoFlujo distingue los flujos.
type TipoFlujo string

// Tipos de flujo.
const (
	FlujoSecuencia  TipoFlujo = "secuencia"
	FlujoMensaje    TipoFlujo = "mensaje"
	FlujoAsociacion TipoFlujo = "asociacion"
)

// TipoEjecutable clasifica el contenido ejecutable de RF-113.
type TipoEjecutable string

// Tipos de contenido ejecutable.
const (
	EjecutableScript      TipoEjecutable = "script"
	EjecutableExpresion   TipoEjecutable = "expresion"
	EjecutableImportacion TipoEjecutable = "importacion"
	EjecutableManejador   TipoEjecutable = "manejador"
	EjecutableURL         TipoEjecutable = "url-javascript"
)

// Modelo semántico de una revisión BPMN (data-model.md, T016).
type Modelo struct {
	Formato        Formato
	Colaboraciones []Colaboracion
	Procesos       []Proceso
	// Ejecutables: contenido que haría ejecutar código o cargar recursos;
	// se conserva como texto y nunca se ejecuta ni se carga (RF-113).
	Ejecutables []Ejecutable
	// Extensiones conservadas sin interpretar.
	Extensiones []Extension
	NoAdmitidos []NoAdmitido
	// Formas y Aristas de BPMN DI por identificador del elemento.
	Formas  map[string]diagrams.Rect
	Aristas map[string][]diagrams.Punto
	// Rotulos son los límites de BPMNLabel y Verticales, las formas con
	// isHorizontal="false" (RF-113b y c).
	Rotulos    map[string]diagrams.Rect
	Verticales map[string]bool
}

// Colaboracion con sus participantes y flujos de mensaje.
type Colaboracion struct {
	ID            string
	Nombre        string
	Participantes []Participante
	Flujos        []Flujo
	Rango         diagrams.Rango
}

// Participante (piscina) de una colaboración.
type Participante struct {
	ID, Nombre, Proceso string
	Rango               diagrams.Rango
}

// Proceso BPMN; ID es su atributo id.
type Proceso struct {
	ID        string
	Nombre    string
	Carriles  []Carril
	Elementos []ElementoBPMN
	Flujos    []Flujo
	Rango     diagrams.Rango
}

// Elemento busca un elemento por identificador.
func (p *Proceso) Elemento(id string) (ElementoBPMN, bool) {
	for _, e := range p.Elementos {
		if e.ID == id {
			return e, true
		}
	}
	return ElementoBPMN{}, false
}

// Flujo busca un flujo por identificador.
func (p *Proceso) Flujo(id string) (Flujo, bool) {
	for _, f := range p.Flujos {
		if f.ID == id {
			return f, true
		}
	}
	return Flujo{}, false
}

// Carril es un contenedor en la escena. Padre es el carril que lo contiene.
type Carril struct {
	ID, Nombre, Padre string
	Elementos         []string
	Rango             diagrams.Rango
}

// ElementoBPMN: evento, tarea, compuerta, subproceso o artefacto.
type ElementoBPMN struct {
	ID         string
	Tipo       Tipo
	Nombre     string
	Ejecutable bool
	// Padre es el subproceso que lo contiene, o vacío.
	Padre string
	// Carril más interno que lo nombra, o vacío.
	Carril string
	// Adjunto es la actividad de un evento de borde.
	Adjunto string
	// Definicion del evento (por ejemplo TimerEventDefinition).
	Definicion string
	// Lanza indica un evento que emite su definición (fin e intermedio de
	// lanzamiento).
	Lanza bool
	// Texto de una anotación.
	Texto string
	// Invisible: un dataObject es un dato del proceso; se dibuja su referencia.
	Invisible bool
	Rango     diagrams.Rango
}

// Flujo de secuencia, de mensaje o asociación. Origen o Destino vacíos
// indican una rama sin ese extremo.
type Flujo struct {
	ID         string
	Tipo       TipoFlujo
	Nombre     string
	Origen     string
	Destino    string
	Condicion  *Condicion
	Ejecutable bool
	Padre      string
	// Defecto: su origen lo declara como flujo por defecto. Punta: abierta en
	// asociaciones con dirección y en asociaciones de datos.
	Defecto  bool
	Dirigido bool
	Rango    diagrams.Rango
}

// Condicion de un flujo, conservada como texto.
type Condicion struct {
	Lenguaje string
	Rango    diagrams.Rango
}

// Extension conservada sin interpretar; Elemento es su dueño.
type Extension struct {
	Elemento string
	Rango    diagrams.Rango
}

// Ejecutable es un contenido ejecutable con su dueño y su rango.
type Ejecutable struct {
	Elemento string
	Tipo     TipoEjecutable
	Rango    diagrams.Rango
}

// NoAdmitido es un elemento o atributo que no se modela.
type NoAdmitido struct {
	Nombre string
	Rango  diagrams.Rango
}

// proceso devuelve el proceso con ese identificador.
func (m *Modelo) proceso(id string) *Proceso {
	for i := range m.Procesos {
		if m.Procesos[i].ID == id {
			return &m.Procesos[i]
		}
	}
	return nil
}
