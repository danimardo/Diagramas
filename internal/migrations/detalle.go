package migrations

import "diagramas/internal/migrations/emit"

// Tipos de operación que conoce el generador.
const (
	OpCrearTabla       = emit.CrearTabla
	OpBorrarTabla      = emit.BorrarTabla
	OpRenombrarTabla   = emit.RenombrarTabla
	OpAnadirColumna    = emit.AnadirColumna
	OpBorrarColumna    = emit.BorrarColumna
	OpRenombrarColumna = emit.RenombrarColumna
	OpCambiarTipo      = emit.CambiarTipo
	OpCambiarNulidad   = emit.CambiarNulidad
	OpCambiarPredeterm = emit.CambiarPredeterm
	OpCrearIndice      = emit.CrearIndice
	OpBorrarIndice     = emit.BorrarIndice
	OpCrearUnica       = emit.CrearUnica
	OpBorrarUnica      = emit.BorrarUnica
	OpCrearClavePrim   = emit.CrearClavePrim
	OpBorrarClavePrim  = emit.BorrarClavePrim
	OpCrearForanea     = TipoClaveDiferida
	OpBorrarForanea    = emit.BorrarForanea
	OpCrearVista       = "crear-vista"
	OpBorrarVista      = "borrar-vista"
	OpCrearRutina      = "crear-rutina"
	OpBorrarRutina     = "borrar-rutina"
	OpCrearDisparador  = "crear-trigger"
	OpBorrarDisparador = "borrar-trigger"
	OpCrearSecuencia   = "crear-secuencia"
	OpBorrarSecuencia  = "borrar-secuencia"
)

// ColumnaDef describe una columna al crear una tabla o añadirla.
type ColumnaDef struct {
	Nombre         string
	Tipo           string
	Nula           bool
	Predeterminado string
}

// Detalle reúne lo que necesita la emisión y la simulación. Es de datos:
// ninguna cadena se interpreta como SQL; los identificadores se citan al
// emitir y los tipos se validan.
type Detalle struct {
	Esquema string
	Tabla   string
	// Columna es la columna afectada; Nuevo, el nombre nuevo de un renombrado.
	Columna string
	Nuevo   string
	// Nombre de índice, restricción, vista o rutina.
	Nombre string
	// TipoAntes y TipoDespues en el dialecto de destino.
	TipoAntes   string
	TipoDespues string
	Cambio      CambioTipo
	Nula        bool
	// Predeterminado: expresión ya validada o vacía.
	Predeterminado string
	Columnas       []string
	Definiciones   []ColumnaDef
	Clave          []string
	Unico          bool
	// Referencia de una clave foránea.
	RefEsquema   string
	RefTabla     string
	RefColumnas  []string
	AlBorrar     string
	AlActualizar string
	// Definicion de una vista o rutina: texto que viene de la persona; se
	// copia a revisión manual, nunca se interpreta.
	Definicion string
}

// CambioTipo clasifica el cambio de tipo de una columna.
type CambioTipo string

// Cambios de tipo.
const (
	CambioAmplia        CambioTipo = "amplia"
	CambioReduce        CambioTipo = "reduce"
	CambioPerdida       CambioTipo = "perdida"
	CambioIndeterminado CambioTipo = ""
)
