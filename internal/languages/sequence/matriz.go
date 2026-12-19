package sequence

// CodigoEdicionCambiaEstructura: operación gráfica no admitida porque cambia
// la estructura; la interfaz muestra «edítalo en el código» (R-006).
const CodigoEdicionCambiaEstructura = "SEQ-EDICION-CAMBIA-ESTRUCTURA"

// OperacionEdicion gráfica sobre una secuencia (RF-116).
type OperacionEdicion string

// Operaciones de la matriz de R-006.
const (
	OpMover                OperacionEdicion = "mover-redimensionar"
	OpEstilos              OperacionEdicion = "estilos"
	OpReordenar            OperacionEdicion = "reordenar-participantes"
	OpCambiarEtiqueta      OperacionEdicion = "cambiar-etiqueta"
	OpCambiarTipoMensaje   OperacionEdicion = "cambiar-tipo-mensaje"
	OpCrear                OperacionEdicion = "crear"
	OpBorrar               OperacionEdicion = "borrar"
	OpMoverEntreFragmentos OperacionEdicion = "mover-entre-fragmentos"
)

// ModoEdicion indica cómo se aplica una operación admitida.
type ModoEdicion string

// Modos de edición.
const (
	// ModoComplemento: se guarda en el complemento sin tocar la fuente.
	ModoComplemento ModoEdicion = "complemento"
	// ModoEdicionMinima: cambia solo el fragmento de fuente afectado.
	ModoEdicionMinima ModoEdicion = "edicion-minima"
	// ModoInsercion: inserta en la posición elegida.
	ModoInsercion ModoEdicion = "insercion"
	// ModoDiferencias: se aplica tras mostrar las diferencias.
	ModoDiferencias ModoEdicion = "diferencias"
	// ModoNoAdmitida: la operación no está disponible.
	ModoNoAdmitida ModoEdicion = "no-admitida"
)

// CapacidadEdicion es una fila de la matriz que 007 entrega a 010.
type CapacidadEdicion struct {
	Operacion OperacionEdicion
	Admitida  bool
	Modo      ModoEdicion
	Motivo    string // código si no está admitida
}

// MatrizEdicion devuelve la matriz de D-007-3, común a las tres sintaxis.
func MatrizEdicion() []CapacidadEdicion {
	return []CapacidadEdicion{
		{Operacion: OpMover, Admitida: true, Modo: ModoComplemento},
		{Operacion: OpEstilos, Admitida: true, Modo: ModoComplemento},
		{Operacion: OpReordenar, Admitida: true, Modo: ModoEdicionMinima},
		{Operacion: OpCambiarEtiqueta, Admitida: true, Modo: ModoEdicionMinima},
		{Operacion: OpCambiarTipoMensaje, Admitida: true, Modo: ModoEdicionMinima},
		{Operacion: OpCrear, Admitida: true, Modo: ModoInsercion},
		{Operacion: OpBorrar, Admitida: true, Modo: ModoDiferencias},
		{Operacion: OpMoverEntreFragmentos, Modo: ModoNoAdmitida, Motivo: CodigoEdicionCambiaEstructura},
	}
}

// Capacidad devuelve la fila de una operación.
func Capacidad(op OperacionEdicion) (CapacidadEdicion, bool) {
	for _, c := range MatrizEdicion() {
		if c.Operacion == op {
			return c, true
		}
	}
	return CapacidadEdicion{}, false
}
