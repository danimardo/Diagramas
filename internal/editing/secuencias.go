package editing

import (
	"context"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/languages/sequence"
	"diagramas/internal/languages/sequence/adaptador"
)

// EditorSecuencias aplica la matriz de D-007-3 (007 T015), común a las tres
// sintaxis. 007 entrega la edición mínima de «cambiar etiqueta»
// (adaptador.CambiarEtiqueta); mover, redimensionar y estilos son del
// complemento. Las demás operaciones que la matriz admite aún no tienen
// edición mínima en 007 y se publican deshabilitadas con el motivo
// EDI-OPERACION-PENDIENTE hasta que existan (decidido por delegación).
type EditorSecuencias struct {
	// sintaxis fija la sintaxis (Mermaid delega aquí su familia sequence);
	// vacía la detecta en cada fuente.
	sintaxis sequence.Sintaxis
	lenguaje diagrams.Lenguaje
	familia  string
}

// NuevoEditorSecuencias crea el editor del lenguaje «secuencias».
func NuevoEditorSecuencias() *EditorSecuencias {
	return &EditorSecuencias{lenguaje: diagrams.LenguajeSecuencias}
}

var _ Editor = (*EditorSecuencias)(nil)

// implementadasSecuencias son las operaciones de la matriz que 010 aplica.
var implementadasSecuencias = map[sequence.OperacionEdicion]bool{
	sequence.OpMover: true, sequence.OpEstilos: true, sequence.OpCambiarEtiqueta: true,
}

// Capacidades publica la matriz de D-007-3 con las operaciones pendientes
// deshabilitadas con su motivo.
func (e *EditorSecuencias) Capacidades() []Capacidad {
	var out []Capacidad
	for _, c := range sequence.MatrizEdicion() {
		x := Capacidad{Lenguaje: e.lenguaje, Familia: e.familia, Operacion: string(c.Operacion), Estado: Admitida, Motivo: c.Motivo}
		switch {
		case !c.Admitida:
			x.Estado = NoAdmitida
		case c.Modo == sequence.ModoDiferencias:
			x.Estado = ConDiferencias
		}
		if x.Estado != NoAdmitida && !implementadasSecuencias[c.Operacion] {
			x.Estado, x.Motivo = NoAdmitida, MotivoPendiente
		}
		out = append(out, x)
	}
	return out
}

// sintaxisDe: la del editor (Mermaid); si no, la que fija el tipo del documento y,
// solo sin tipo, la que se detecta por el contenido (007 H-1).
func (e *EditorSecuencias) sintaxisDe(f languages.Fuente) sequence.Sintaxis {
	if e.sintaxis != "" {
		return e.sintaxis
	}
	return adaptador.SintaxisDe(f.Sintaxis, f.Texto)
}

func participantePorID(s *sequence.Secuencia, id diagrams.ID) *sequence.Participante {
	if s == nil {
		return nil
	}
	for _, p := range s.Participantes {
		if p.ID() == id {
			return p
		}
	}
	return nil
}

// Proponer aplica las operaciones implementadas y verifica el resultado.
func (e *EditorSecuencias) Proponer(_ context.Context, f languages.Fuente, _ *diagrams.Escena, op OperacionGrafica) (CambiosDocumento, error) {
	if _, err := Validar(e.Capacidades(), op.Tipo); err != nil {
		return CambiosDocumento{}, err
	}
	s := e.sintaxisDe(f)
	switch sequence.OperacionEdicion(op.Tipo) {
	case sequence.OpMover, sequence.OpEstilos:
		return CambiosDocumento{SoloComplemento: true}, nil
	case sequence.OpCambiarEtiqueta:
	default:
		return CambiosDocumento{}, noAdmitida(MotivoPendiente)
	}
	antes := adaptador.Analizar(f.Texto, s)
	p := participantePorID(antes.Secuencia, op.ElementoID)
	if p == nil {
		if antes.TieneErrores() {
			return CambiosDocumento{}, noAdmitida(MotivoFuenteConErrores)
		}
		return CambiosDocumento{}, noValida("elemento")
	}
	etiqueta := parametro(op, "etiqueta")
	cambios, err := adaptador.CambiarEtiqueta(f.Texto, s, p.Alias, etiqueta)
	if err != nil {
		return CambiosDocumento{}, traducirError(err)
	}
	nuevo, err := AplicarCambios(f.Texto, cambios)
	if err != nil {
		return CambiosDocumento{}, err
	}
	despues := adaptador.Analizar(nuevo, s)
	q := participantePorID(despues.Secuencia, op.ElementoID)
	switch {
	case despues.TieneErrores() || q == nil:
		return CambiosDocumento{}, verificacionFallida("fuente-no-valida")
	case q.Texto() != etiquetaLimpia(etiqueta) || len(despues.Secuencia.Participantes) != len(antes.Secuencia.Participantes):
		return CambiosDocumento{}, verificacionFallida("escena-distinta")
	}
	return CambiosDocumento{Cambios: cambios}, nil
}

// Fragmentos devuelve los participantes declarados de una fuente sin
// errores. Con errores 007 no edita (SEQ-EDICION-FUENTE-CON-ERRORES), así
// que no hay fragmentos aislables.
func (e *EditorSecuencias) Fragmentos(_ context.Context, f languages.Fuente) ([]Fragmento, error) {
	r := adaptador.Analizar(f.Texto, e.sintaxisDe(f))
	if r.Secuencia == nil || r.TieneErrores() {
		return nil, nil
	}
	var out []Fragmento
	for _, p := range r.Secuencia.Participantes {
		if p.Explicito {
			out = append(out, Fragmento{ElementoID: p.ID(), Rango: p.Rango})
		}
	}
	return out, nil
}
