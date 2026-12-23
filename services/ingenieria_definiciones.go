package services

import (
	"context"
	"os"

	"diagramas/internal/policy"
	"diagramas/internal/reverse"
	"diagramas/internal/validation"
)

// Retirada de las definiciones conservadas (014 RF-058, CA-058). Solo cambia
// la referencia guardada de la importación: no consulta la base ni toca el
// documento, y conserva la estructura y el linaje ya calculado.

// CodigoInversaSoloLectura: la referencia está en un proyecto que no admite
// escritura, así que sus definiciones no se pueden retirar.
const CodigoInversaSoloLectura = "RI-SOLO-LECTURA"

// DefinicionesInversaDTO indica si la referencia de un documento conserva
// definiciones SQL y cuántas. Nunca lleva su texto.
type DefinicionesInversaDTO struct {
	Conservadas bool `json:"conservadas"`
	Cantidad    int  `json:"cantidad"`
}

func definicionesDTO(imp reverse.Importacion) DefinicionesInversaDTO {
	return DefinicionesInversaDTO{Conservadas: imp.DefinicionesConservadas, Cantidad: len(imp.Definiciones)}
}

// referenciaBloqueada indica que la referencia vive en un proyecto abierto
// que no admite escritura. Guardarla entonces solo crearía una copia en la
// cuenta y el proyecto seguiría llevando las definiciones.
func (di *DependenciasIngenieria) referenciaBloqueada(ctx context.Context, reg reverse.Registro) (bool, error) {
	if di.nucleo == nil || reg.ProyectoID == "" || di.escribibleDe(ctx, reg.ProyectoID) != nil {
		return false, nil
	}
	p, err := di.nucleo.proyecto(reg.ProyectoID)
	if err != nil {
		// Sin proyecto abierto, la referencia leída es la de la cuenta.
		return false, nil
	}
	raiz, err := os.OpenRoot(p.raiz)
	if err != nil {
		return false, err
	}
	defer raiz.Close()
	_, enProyecto, err := reverse.NuevasReferencias(raiz).Cargar(reg.DocumentoID)
	return enProyecto, err
}

// Definiciones informa de las definiciones que conserva la importación del
// documento. No consulta la base.
func (s *IngenieriaInversaService) Definiciones(r RefDocumentoDTO) (DefinicionesInversaDTO, error) {
	_, reg, err := s.registro(r.DocumentoID)
	if err != nil {
		return DefinicionesInversaDTO{}, err
	}
	return definicionesDTO(reg.Importacion), nil
}

// RetirarDefiniciones borra las definiciones conservadas de la referencia del
// documento. La interfaz pide confirmación antes de llamarlo.
func (s *IngenieriaInversaService) RetirarDefiniciones(r RefDocumentoDTO) (DefinicionesInversaDTO, error) {
	di, reg, err := s.registro(r.DocumentoID)
	if err != nil {
		return DefinicionesInversaDTO{}, err
	}
	if !reg.Importacion.DefinicionesConservadas && len(reg.Importacion.Definiciones) == 0 {
		return definicionesDTO(reg.Importacion), nil
	}
	if err = s.n.exigir(policy.OpEditar); err != nil {
		return DefinicionesInversaDTO{}, err
	}
	ctx := context.Background()
	bloqueada, err := di.referenciaBloqueada(ctx, reg)
	if err != nil {
		return DefinicionesInversaDTO{}, err
	}
	if bloqueada {
		return DefinicionesInversaDTO{}, validation.Nuevo(CodigoInversaSoloLectura, nil)
	}
	reg.Importacion = reg.Importacion.SinDefiniciones()
	if err = di.guardarRegistro(ctx, reg); err != nil {
		return DefinicionesInversaDTO{}, err
	}
	return definicionesDTO(reg.Importacion), nil
}
