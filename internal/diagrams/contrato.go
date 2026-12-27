// Package diagrams define el contrato de escena de 003: la solicitud, la
// escena con identificadores estables, los diagnósticos sin texto libre y la
// interfaz Motor que implementan los lenguajes de 006 a 009 (RF-099 a
// RF-104). No depende de Wails ni de ningún motor concreto.
package diagrams

import (
	"context"
	"errors"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"diagramas/internal/validation"
)

// Códigos de 003 (contracts/escena.md).
const (
	CodigoRevisionDesconocida  = "REN-REVISION-DESCONOCIDA"
	CodigoLenguajeNoAdmitido   = "REN-LENGUAJE-NO-ADMITIDO"
	CodigoOperacionDesconocida = "REN-OPERACION-DESCONOCIDA"
	CodigoMotorFallo           = "REN-MOTOR-FALLO"
	CodigoTopeSuperado         = "REN-TOPE-SUPERADO"
	CodigoCancelada            = "REN-CANCELADA"
	// CodigoSolicitudNoValida: opciones fuera del contrato (tema que no es
	// un token o detalle desconocido). Añadido por delegación.
	CodigoSolicitudNoValida = "REN-SOLICITUD-NO-VALIDA"
)

// Topes de D-003-1 y del contrato.
const (
	MaxFuente    = 16 << 20 // bytes de la fuente
	MaxElementos = 25000    // elementos más relaciones de una escena
	MaxID        = 256
	MaxParametro = 256
	maxToken     = 64
)

// SinRevision marca una solicitud sin revisión: las revisiones de 002
// empiezan en 0.
const SinRevision int64 = -1

// Lenguaje de la fuente.
type Lenguaje string

// Lenguajes del producto.
const (
	LenguajeDBML       Lenguaje = "dbml"
	LenguajeSecuencias Lenguaje = "secuencias"
	LenguajeBPMN       Lenguaje = "bpmn"
	LenguajeMermaid    Lenguaje = "mermaid"
)

var lenguajes = []Lenguaje{LenguajeDBML, LenguajeSecuencias, LenguajeBPMN, LenguajeMermaid}

// Detalle de representación.
const (
	DetalleCompleto = "completo"
	DetalleResumen  = "resumen"
)

// Opciones de representación: solo referencias a tokens, nunca colores.
type Opciones struct {
	Tema            string
	Detalle         string
	VistaGuardadaID string
}

// SolicitudEscena es la entrada de un motor (RF-099).
type SolicitudEscena struct {
	DocumentoID string
	Revision    int64
	Lenguaje    Lenguaje
	Fuente      string
	// Sintaxis es el dialecto de «secuencias» que fija el tipo del documento
	// (007 H-1): «diagrams» para un .seq y «plantuml» para un .puml. Vacía solo
	// cuando no hay tipo; entonces el motor la detecta por el contenido.
	Sintaxis    string
	Opciones    Opciones
	OperacionID string
}

// SintaxisDeTipo devuelve la sintaxis de secuencias que impone un tipo de
// documento, o «» si el tipo no es de secuencias propias.
func SintaxisDeTipo(tipo string) string {
	if tipo == "plantuml" || tipo == "diagrams" {
		return tipo
	}
	return ""
}

var (
	reToken = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	reTipo  = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	reCod   = regexp.MustCompile(`^[A-Z]+(-[A-Z0-9]+)+$`)
	reClave = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]*$`)
)

// EsToken indica si v es el nombre de un token de estilo.
func EsToken(v string) bool { return len(v) <= maxToken && reToken.MatchString(v) }

func solicitudNoValida(campo string) error {
	return validation.Nuevo(CodigoSolicitudNoValida, map[string]string{"campo": campo})
}

// Validar rechaza la solicitud antes de invocar un motor (CA-099).
func (s SolicitudEscena) Validar(admitidos []Lenguaje) error {
	if s.Revision < 0 {
		return validation.Nuevo(CodigoRevisionDesconocida, nil)
	}
	if !slices.Contains(lenguajes, s.Lenguaje) || !slices.Contains(admitidos, s.Lenguaje) {
		return validation.Nuevo(CodigoLenguajeNoAdmitido, map[string]string{"lenguaje": recortar(string(s.Lenguaje))})
	}
	if s.Sintaxis != "" && s.Sintaxis != "diagrams" && s.Sintaxis != "plantuml" {
		return solicitudNoValida("sintaxis")
	}
	if len(s.Fuente) > MaxFuente {
		return validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": "fuente", "maximo": strconv.Itoa(MaxFuente)})
	}
	if s.Opciones.Tema != "" && !EsToken(s.Opciones.Tema) {
		return solicitudNoValida("tema")
	}
	if s.Opciones.Detalle != "" && s.Opciones.Detalle != DetalleCompleto && s.Opciones.Detalle != DetalleResumen {
		return solicitudNoValida("detalle")
	}
	if len(s.Opciones.VistaGuardadaID) > MaxID {
		return solicitudNoValida("vistaGuardadaId")
	}
	return nil
}

func recortar(s string) string {
	if len(s) > 32 {
		return s[:32]
	}
	return s
}

// ID es un identificador estable con prefijo de tipo, como
// «tabla:ventas.pedidos» (RF-100, R-002).
type ID string

// NuevoID compone un identificador con su tipo y las partes de su identidad.
func NuevoID(tipo string, partes ...string) ID {
	return ID(tipo + ":" + strings.Join(partes, "."))
}

// Tipo devuelve el prefijo del identificador.
func (id ID) Tipo() string {
	t, _, _ := strings.Cut(string(id), ":")
	return t
}

// Valido indica si el identificador tiene prefijo de tipo, resto no vacío,
// sin espacios y dentro del tope.
func (id ID) Valido() bool {
	if len(id) == 0 || len(id) > MaxID {
		return false
	}
	t, resto, ok := strings.Cut(string(id), ":")
	return ok && resto != "" && reTipo.MatchString(t) && !strings.ContainsAny(resto, " \t\r\n")
}

// Rango de la fuente en unidades de código UTF-16 sobre la revisión.
type Rango struct {
	Desde int
	Hasta int
}

func (r *Rango) valido() bool { return r == nil || (r.Desde >= 0 && r.Hasta >= r.Desde) }

// Rect es una geometría en unidades de la escena.
type Rect struct {
	X, Y, Ancho, Alto float64
}

// Punto de una relación.
type Punto struct {
	X, Y float64
}

// EstadoEscena de una escena.
type EstadoEscena string

// Estados de la escena.
const (
	Vigente  EstadoEscena = "vigente"
	Obsoleta EstadoEscena = "obsoleta"
)

// MotorInfo identifica el motor y su versión (RF-103).
type MotorInfo struct {
	Nombre  string
	Version string
}

// Elemento de la escena.
type Elemento struct {
	ID        ID
	Tipo      string
	Geometria Rect
	Estilo    string // token
	Etiqueta  string
	Rango     *Rango
	Padre     ID
	// 006 RF-054e · Color de una tabla o de un grupo: «cat-N», «neutro» o el
	// color de la fuente adaptado al tema claro; ColorOscuro solo lo acompaña
	// en este último caso.
	Color       string
	ColorOscuro string
	// Area es el área deducida de una tabla sin grupo (vacía: «Otras») y
	// AreaColor y AreaColorOscuro, los de su encabezado.
	Area            string
	AreaColor       string
	AreaColorOscuro string
	// Campo describe una columna de tabla, un miembro de clase o un atributo.
	Campo *Campo
	// Forma es cómo se dibuja el elemento (009 RF-115a a c); vacía, la propia
	// de su tipo.
	Forma string
	// Icono acompaña al nombre y dice lo mismo que el color (007 RF-112a, 009
	// RF-115a).
	Icono string
	// Estereotipo va sobre el nombre de una clase.
	Estereotipo string
	// Declarado son los colores escritos en la fuente para este elemento; los
	// de la persona mandan sobre ellos.
	Declarado *Colores
	// 008 RF-113b a d · Marcador de un evento o de un subproceso plegado, si el
	// evento lo lanza, caja del rótulo escrito fuera del símbolo y si el
	// participante o el carril son verticales.
	Marcador string
	Lanza    bool
	Rotulo   *Rect
	Vertical bool
}

// Colores escritos en la fuente, como #RRGGBB; vacío, el del tema.
type Colores struct {
	Relleno string
	Borde   string
	Texto   string
}

// Formas de la escena que no dependen del tipo (009 RF-115a a c).
const (
	FormaRectangulo     = "rectangulo"
	FormaRedondeada     = "redondeada"
	FormaEstadio        = "estadio"
	FormaRombo          = "rombo"
	FormaCilindro       = "cilindro"
	FormaCirculo        = "circulo"
	FormaDobleCirculo   = "doble-circulo"
	FormaHexagono       = "hexagono"
	FormaParalelogramo  = "paralelogramo"
	FormaParalelogramoI = "paralelogramo-inv"
	FormaTrapecio       = "trapecio"
	FormaTrapecioI      = "trapecio-inv"
	FormaBandera        = "bandera"
	FormaSubrutina      = "subrutina"
	FormaZona           = "zona"
	FormaRegion         = "region"
	FormaTarjeta        = "tarjeta"
	FormaFila           = "fila"
	FormaInicio         = "inicio"
	FormaFin            = "fin"
	FormaBarra          = "barra"
	FormaNota           = "nota"
)

// Campo es lo que una fila de tabla muestra además de su nombre (006 RF-054b).
type Campo struct {
	Tipo    string
	Familia string
	Nulable bool
	PK      bool
	FK      bool
	Unico   bool
	Indice  bool
	// Visibilidad es el símbolo UML de un miembro: +, -, # o ~.
	Visibilidad string
	Estatico    bool
	Abstracto   bool
	// Extra es el comentario de un atributo.
	Extra string
}

// Relacion entre dos elementos de la escena.
type Relacion struct {
	ID           ID
	Tipo         string
	Origen       ID
	Destino      ID
	Puntos       []Punto
	Estilo       string // token
	Cardinalidad string
	Rango        *Rango
	// Etiqueta es el texto de la relación y Trazo, «discontinuo» o «punteado»
	// (vacío: el propio de su tipo).
	Etiqueta string
	Trazo    string
	Grueso   bool
	// PuntaOrigen y PuntaDestino: «flecha», «triangulo», «rombo», «rombo-hueco»,
	// «circulo» o «cruz».
	PuntaOrigen  string
	PuntaDestino string
	// Color escrito en la fuente para el trazo (`linkStyle`).
	Color string
	// Rotulo es la caja de la etiqueta que declara la fuente (008 RF-113e).
	Rotulo *Rect
}

// Escena producida por un motor (RF-100).
type Escena struct {
	DocumentoID string
	Revision    int64
	Estado      EstadoEscena
	Motor       MotorInfo
	Elementos   []Elemento
	Relaciones  []Relacion
	Limites     Rect
}

func escenaNoValida(campo string) error {
	return validation.Nuevo(CodigoMotorFallo, map[string]string{"motivo": "escena-no-valida", "campo": campo})
}

// Validar comprueba lo que un motor debe garantizar: identificadores únicos
// y con prefijo, referencias existentes, rangos y estilos por token.
func (e Escena) Validar() error {
	if n := len(e.Elementos) + len(e.Relaciones); n > MaxElementos {
		return validation.Nuevo(CodigoTopeSuperado, map[string]string{"campo": "elementos", "maximo": strconv.Itoa(MaxElementos)})
	}
	if e.Estado != Vigente && e.Estado != Obsoleta {
		return escenaNoValida("estado")
	}
	ids := make(map[ID]bool, len(e.Elementos)+len(e.Relaciones))
	for _, el := range e.Elementos {
		if !el.ID.Valido() || ids[el.ID] {
			return escenaNoValida("elemento.id")
		}
		ids[el.ID] = true
	}
	for _, el := range e.Elementos {
		switch {
		case el.Padre != "" && !ids[el.Padre]:
			return escenaNoValida("elemento.padre")
		case !el.Rango.valido():
			return escenaNoValida("elemento.rango")
		case el.Estilo != "" && !EsToken(el.Estilo):
			return escenaNoValida("elemento.estilo")
		case !finita(el.Geometria.X, el.Geometria.Y, el.Geometria.Ancho, el.Geometria.Alto):
			return escenaNoValida("elemento.geometria")
		}
	}
	elementos := ids
	rels := make(map[ID]bool, len(e.Relaciones))
	for _, r := range e.Relaciones {
		switch {
		case !r.ID.Valido() || elementos[r.ID] || rels[r.ID]:
			return escenaNoValida("relacion.id")
		case !elementos[r.Origen]:
			return escenaNoValida("relacion.origen")
		case !elementos[r.Destino]:
			return escenaNoValida("relacion.destino")
		case !r.Rango.valido():
			return escenaNoValida("relacion.rango")
		case r.Estilo != "" && !EsToken(r.Estilo):
			return escenaNoValida("relacion.estilo")
		}
		rels[r.ID] = true
	}
	return nil
}

func finita(vs ...float64) bool {
	for _, v := range vs {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// Gravedad de un diagnóstico (RF-050).
type Gravedad string

// Gravedades.
const (
	Error         Gravedad = "error"
	Advertencia   Gravedad = "advertencia"
	Recomendacion Gravedad = "recomendacion"
	Informacion   Gravedad = "informacion"
)

// Clase de un diagnóstico.
type Clase string

// Clases: solo la sintaxis suspende el guardado automático (RF-003).
const (
	Sintaxis  Clase = "sintaxis"
	Semantica Clase = "semantica"
)

// Diagnostico sin texto libre: la interfaz compone el texto (RF-101).
type Diagnostico struct {
	Codigo      string
	Gravedad    Gravedad
	Clase       Clase
	Rango       *Rango
	Parametros  map[string]string
	DocumentoID string
}

func diagnosticoNoValido(campo string) error {
	return validation.Nuevo(CodigoMotorFallo, map[string]string{"motivo": "diagnostico-no-valido", "campo": campo})
}

// Validar comprueba la forma del diagnóstico.
func (d Diagnostico) Validar() error {
	switch {
	case len(d.Codigo) > 64 || !reCod.MatchString(d.Codigo):
		return diagnosticoNoValido("codigo")
	case !slices.Contains([]Gravedad{Error, Advertencia, Recomendacion, Informacion}, d.Gravedad):
		return diagnosticoNoValido("gravedad")
	case d.Clase != Sintaxis && d.Clase != Semantica:
		return diagnosticoNoValido("clase")
	case !d.Rango.valido():
		return diagnosticoNoValido("rango")
	}
	for k, v := range d.Parametros {
		if len(k) > 32 || !reClave.MatchString(k) || len(v) > MaxParametro {
			return diagnosticoNoValido("parametros")
		}
	}
	return nil
}

// SuspendeGuardado indica si el diagnóstico suspende el guardado automático.
func (d Diagnostico) SuspendeGuardado() bool { return d.Clase == Sintaxis && d.Gravedad == Error }

// DesdeError convierte un error de motor en diagnóstico (contracts/escena.md).
// Un error de validación conserva su código; cualquier otro es REN-MOTOR-FALLO.
func DesdeError(err error, documentoID string) Diagnostico {
	d := Diagnostico{Codigo: CodigoMotorFallo, Gravedad: Error, Clase: Semantica, DocumentoID: documentoID}
	if v, ok := errors.AsType[*validation.Error](err); ok && strings.HasPrefix(v.Codigo, "REN-") {
		d.Codigo = v.Codigo
		d.Parametros = v.Parametros
	}
	return d
}

// EstadoResultado de una operación de renderizado.
type EstadoResultado string

// Estados del resultado.
const (
	Terminada EstadoResultado = "terminada"
	Cancelada EstadoResultado = "cancelada"
	Fallida   EstadoResultado = "fallida"
)

// ResultadoEscena es la salida de una operación.
type ResultadoEscena struct {
	OperacionID  string
	Estado       EstadoResultado
	Escena       *Escena
	Diagnosticos []Diagnostico
}

// Capacidades de un motor.
type Capacidades struct {
	Motor     MotorInfo
	Lenguajes []Lenguaje
}

// Motor produce escenas. Lo implementan los adaptadores de 006 a 009 y lo
// consume internal/rendering.
type Motor interface {
	Capacidades() Capacidades
	Renderizar(ctx context.Context, s SolicitudEscena) (ResultadoEscena, error)
}

// FondoSuave indica los elementos de una secuencia que llevan un fondo suave:
// bloques (alt, loop, opt, par…) y notas (007 RF-112a). El resaltado conserva
// el color de la fuente.
func FondoSuave(tipo string) bool {
	return strings.HasPrefix(tipo, "nota-") || (strings.HasPrefix(tipo, "fragmento-") && tipo != "fragmento-resaltado")
}
