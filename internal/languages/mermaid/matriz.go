package mermaid

import "diagramas/internal/languages/sequence"

// Matriz de edición gráfica de Mermaid (D-009-2, opción A, R-005), que
// consume el registro de capacidades de 010 (RF-116 ajustado). mermaid
// calcula la distribución: redimensionar se muestra deshabilitado con su
// motivo. Mover sí se admite (RF-116, 26-12-2026): la posición va al
// complemento y la fuente no cambia. Las operaciones
// admitidas se declaran aquí; su aplicación sobre la fuente es de 010.

// Motivos de las operaciones no admitidas: la interfaz compone el texto
// («Mermaid calcula la distribución»).
const (
	CodigoEdicionDistribucion      = "MMD-EDICION-DISTRIBUCION-AUTOMATICA"
	CodigoEdicionSoloVisualizacion = "MMD-EDICION-SOLO-VISUALIZACION"
)

// OperacionEdicion gráfica sobre un diagrama Mermaid.
type OperacionEdicion string

// Operaciones de la matriz.
const (
	OpEstilos         OperacionEdicion = "estilos"
	OpCambiarEtiqueta OperacionEdicion = "cambiar-etiqueta"
	OpMover           OperacionEdicion = "mover"
	OpRedimensionar   OperacionEdicion = "redimensionar"
)

// ModoEdicion indica cómo se aplica una operación admitida; usa los mismos
// valores que la matriz de 007.
type ModoEdicion string

// Modos de edición.
const (
	ModoComplemento   ModoEdicion = "complemento"
	ModoEdicionMinima ModoEdicion = "edicion-minima"
	ModoNoAdmitida    ModoEdicion = "no-admitida"
)

// CapacidadEdicion es una fila de la matriz. Motivo es un código si la
// operación no está admitida.
type CapacidadEdicion struct {
	Operacion OperacionEdicion
	Admitida  bool
	Modo      ModoEdicion
	Motivo    string
}

// MatrizEdicion devuelve la matriz de una familia del inventario:
//   - sequence: la de 007 (D-007-3), que también rige su edición;
//   - una familia con escena: estilos, etiquetas y mover admitidos;
//     redimensionar no;
//   - una de solo visualización (R-006): nada admitido, porque sus
//     elementos no están ligados a la fuente.
//
// Una familia excluida o desconocida no tiene matriz (false).
func MatrizEdicion(familia string) ([]CapacidadEdicion, bool) {
	f, ok := FamiliaPorID(familia)
	if !ok || f.Estado == Excluida {
		return nil, false
	}
	if f.Estado == Delegada {
		var out []CapacidadEdicion
		for _, c := range sequence.MatrizEdicion() {
			out = append(out, CapacidadEdicion{Operacion: OperacionEdicion(c.Operacion), Admitida: c.Admitida, Modo: ModoEdicion(c.Modo), Motivo: c.Motivo})
		}
		return out, true
	}
	distribucion := []CapacidadEdicion{
		{Operacion: OpMover, Admitida: true, Modo: ModoComplemento},
		{Operacion: OpRedimensionar, Modo: ModoNoAdmitida, Motivo: CodigoEdicionDistribucion},
	}
	if f.SoloVisualizacion {
		return append([]CapacidadEdicion{
			{Operacion: OpEstilos, Modo: ModoNoAdmitida, Motivo: CodigoEdicionSoloVisualizacion},
			{Operacion: OpCambiarEtiqueta, Modo: ModoNoAdmitida, Motivo: CodigoEdicionSoloVisualizacion},
		},
			// Sin elementos ligados a la fuente no hay nada que mover.
			CapacidadEdicion{Operacion: OpMover, Modo: ModoNoAdmitida, Motivo: CodigoEdicionDistribucion},
			distribucion[1]), true
	}
	return append([]CapacidadEdicion{
		{Operacion: OpEstilos, Admitida: true, Modo: ModoComplemento},
		{Operacion: OpCambiarEtiqueta, Admitida: true, Modo: ModoEdicionMinima},
	}, distribucion...), true
}
