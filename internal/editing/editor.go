// Package editing une el código y el lienzo (010, contracts/servicios.md):
// la interfaz Editor que implementa cada lenguaje, el registro de
// capacidades de RF-116, las propuestas sin efectos hasta aplicar, la
// edición parcial con la escena obsoleta, el renombrado multidocumento y
// los grupos de cambios. No depende de Wails: los servicios lo componen con
// la fuente y el deshacer de 002 mediante el puerto Almacen.
package editing

import (
	"context"
	"slices"
	"sync"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// Códigos estables de 010 (contracts/servicios.md).
const (
	CodigoNoAdmitida         = "EDI-NO-ADMITIDA"
	CodigoEscenaObsoleta     = "EDI-ESCENA-OBSOLETA"
	CodigoAmbigua            = "EDI-AMBIGUA"
	CodigoNombreDuplicado    = "EDI-NOMBRE-DUPLICADO"
	CodigoPropuestaCaducada  = "EDI-PROPUESTA-CADUCADA"
	CodigoPropuestaNoExiste  = "EDI-PROPUESTA-DESCONOCIDA"
	CodigoNoValida           = "EDI-NO-VALIDA"
	CodigoVerificacionFalla  = "EDI-VERIFICACION-FALLIDA"
	CodigoConfirmacionFaltan = "EDI-REQUIERE-CONFIRMACION"
)

// Motivos de EDI-NO-ADMITIDA que compone la interfaz. Los de cada lenguaje
// (por ejemplo MMD-EDICION-DISTRIBUCION-AUTOMATICA) se publican tal cual.
const (
	MotivoDesconocida      = "desconocida"
	MotivoSinEditor        = "sin-editor"
	MotivoFuenteConErrores = "fuente-con-errores"
	MotivoPendiente        = "EDI-OPERACION-PENDIENTE"
	// MotivoParcialSinColumnas: borrar dejaría un TablePartial sin columnas.
	MotivoParcialSinColumnas = "parcial-sin-columnas"
	// MotivoConRecords: borrar dejaría filas de «records» sin tabla o sin
	// columna (RF-055l de 006).
	MotivoConRecords = "con-records"
)

// Estado de una operación en la matriz (data-model.md, Capacidad.estado).
type Estado string

// Estados de la matriz.
const (
	Admitida       Estado = "admitida"
	ConDiferencias Estado = "con-diferencias"
	NoAdmitida     Estado = "no-admitida"
)

// Capacidad es una fila del registro de RF-116. Familia vacía vale para
// todas las familias del lenguaje. Motivo es un código, nunca texto.
type Capacidad struct {
	Lenguaje  diagrams.Lenguaje
	Familia   string
	Operacion string
	Estado    Estado
	Motivo    string
}

// OperacionGrafica es lo que pide el lienzo (data-model.md). Revision es la
// de la escena que vio el usuario; ElementoID, un identificador de esa escena.
type OperacionGrafica struct {
	Tipo        string
	DocumentoID string
	Revision    int64
	ElementoID  diagrams.ID
	Parametros  map[string]string
	// Geometrias mueve o redimensiona varios elementos a la vez (010 T023).
	Geometrias []Geometria
}

// Geometria es la posición y el tamaño que pide el lienzo para un elemento.
type Geometria struct {
	ElementoID diagrams.ID
	Rect       diagrams.Rect
}

// CambiosDocumento es la respuesta de un adaptador: cambios mínimos que no se
// solapan, en unidades UTF-16 sobre la fuente recibida. Regeneracion pide
// mostrar las diferencias y confirmar (CA-FUENTE-01); SoloComplemento indica
// que la fuente no cambia (geometría y estilos del complemento visual).
type CambiosDocumento struct {
	Cambios         []languages.Cambio
	Regeneracion    bool
	SoloComplemento bool
	// SinForma son los elementos de Geometrias que la fuente no puede
	// guardar: van al complemento.
	SinForma []diagrams.ID
	// TablasAfectadas son las otras tablas que el cambio también modifica
	// (RF-055f de 006): aplicar exige confirmarlas.
	TablasAfectadas []string
	// ExpresionesAfectadas siguen usando el nombre anterior de una columna
	// renombrada (RF-055i de 006): aplicar exige confirmarlas.
	ExpresionesAfectadas []ExpresionAfectada
}

// ExpresionAfectada es una expresión de la fuente que no se reescribe. Origen
// es la tabla o el parcial donde está.
type ExpresionAfectada struct {
	Origen    string
	Expresion string
}

// Fragmento es una parte aislable y válida de la fuente (RF-052): una tabla,
// un participante, un elemento BPMN o un nodo.
type Fragmento struct {
	ElementoID diagrams.ID
	Rango      diagrams.Rango
}

// Editor lo implementa cada lenguaje de 006 a 009 (contracts/servicios.md).
// Sus métodos no modifican la fuente y son seguros para uso concurrente.
// Decidido por delegación: Fragmentos recibe un contexto y devuelve error
// porque el análisis puede ejecutarse en el anfitrión JS, cancelable.
type Editor interface {
	// Capacidades devuelve la matriz aprobada del lenguaje.
	Capacidades() []Capacidad
	// Proponer calcula los cambios de una operación sobre la fuente vigente,
	// tras volver a analizarla y comprobar que el resultado es el pedido.
	Proponer(ctx context.Context, fuente languages.Fuente, escena *diagrams.Escena, op OperacionGrafica) (CambiosDocumento, error)
	// Fragmentos devuelve los fragmentos aislables y válidos de la fuente.
	Fragmentos(ctx context.Context, fuente languages.Fuente) ([]Fragmento, error)
}

// ConFamilia lo implementa un editor cuya matriz depende de la familia de la
// fuente (Mermaid, D-009-2).
type ConFamilia interface {
	Familia(fuente string) string
}

// Registro asocia cada lenguaje con su editor.
type Registro struct {
	mu   sync.RWMutex
	data map[diagrams.Lenguaje]Editor
}

// NuevoRegistro crea un registro vacío.
func NuevoRegistro() *Registro { return &Registro{data: map[diagrams.Lenguaje]Editor{}} }

func noValida(campo string) error {
	return validation.Nuevo(CodigoNoValida, map[string]string{"campo": campo})
}

func noAdmitida(motivo string) error {
	return validation.Nuevo(CodigoNoAdmitida, map[string]string{"motivo": motivo})
}

// Registrar añade un editor; rechaza uno nulo, un lenguaje vacío o repetido
// y una matriz que incumple RF-116, sin cambiar el registro.
func (r *Registro) Registrar(l diagrams.Lenguaje, e Editor) error {
	if l == "" || e == nil {
		return noValida("editor")
	}
	if err := ComprobarMatriz(e.Capacidades()); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.data[l]; ok {
		return noValida("lenguaje")
	}
	r.data[l] = e
	return nil
}

// Obtener devuelve el editor de un lenguaje.
func (r *Registro) Obtener(l diagrams.Lenguaje) (Editor, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.data[l]
	return e, ok
}

// Capacidades devuelve las filas que se aplican a la fuente: las comunes y
// las de su familia. Sin editor no hay ninguna.
func (r *Registro) Capacidades(l diagrams.Lenguaje, fuente string) []Capacidad {
	e, ok := r.Obtener(l)
	if !ok {
		return nil
	}
	return capacidadesDe(e, fuente)
}

func capacidadesDe(e Editor, fuente string) []Capacidad {
	familia := ""
	if f, ok := e.(ConFamilia); ok {
		familia = f.Familia(fuente)
	}
	var out []Capacidad
	for _, c := range e.Capacidades() {
		if c.Familia == "" || c.Familia == familia {
			out = append(out, c)
		}
	}
	return out
}

// Validar busca la operación en la matriz. Una operación desconocida o no
// admitida devuelve EDI-NO-ADMITIDA con su motivo y no llega al adaptador.
func Validar(cs []Capacidad, operacion string) (Capacidad, error) {
	i := slices.IndexFunc(cs, func(c Capacidad) bool { return c.Operacion == operacion })
	if i < 0 {
		return Capacidad{}, noAdmitida(MotivoDesconocida)
	}
	if cs[i].Estado == NoAdmitida {
		return cs[i], noAdmitida(cs[i].Motivo)
	}
	return cs[i], nil
}

// ComprobarMatriz exige estados conocidos, operaciones únicas por familia y
// un motivo en cada operación no admitida (RF-116).
func ComprobarMatriz(cs []Capacidad) error {
	vistas := map[[2]string]bool{}
	for _, c := range cs {
		clave := [2]string{c.Familia, c.Operacion}
		switch {
		case c.Operacion == "" || vistas[clave]:
			return noValida("operacion")
		case c.Estado != Admitida && c.Estado != ConDiferencias && c.Estado != NoAdmitida:
			return noValida("estado")
		case c.Estado == NoAdmitida && c.Motivo == "":
			return noValida("motivo")
		}
		vistas[clave] = true
	}
	return nil
}
