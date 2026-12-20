package bpmn

import (
	"context"

	"diagramas/internal/diagrams"
)

// Motor implementa diagrams.Motor para BPMN (contrato de escena de 003).
type Motor struct {
	an *Analizador
}

// NuevoMotor crea el motor sobre un analizador.
func NuevoMotor(an *Analizador) *Motor { return &Motor{an: an} }

var info = diagrams.MotorInfo{Nombre: "bpmn-moddle", Version: VersionBPMN}

// Capacidades declara el motor y el lenguaje BPMN.
func (m *Motor) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: info, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeBPMN}}
}

// Renderizar analiza la fuente y produce la escena. Si la fuente se rechaza
// o no se puede leer, devuelve los diagnósticos sin escena: el planificador
// conserva la última válida como obsoleta (RF-052). El contenido ejecutable
// se marca con BPMN-NO-SE-EJECUTA y nunca se ejecuta ni se carga (RF-113).
func (m *Motor) Renderizar(ctx context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	modelo, diags, err := m.an.Analizar(ctx, s.Fuente)
	if err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	for i := range diags {
		diags[i].DocumentoID = s.DocumentoID
	}
	r := diagrams.ResultadoEscena{OperacionID: s.OperacionID, Estado: diagrams.Terminada, Diagnosticos: diags}
	if modelo == nil {
		return r, nil
	}
	e := Escena(modelo)
	e.DocumentoID, e.Revision, e.Estado, e.Motor = s.DocumentoID, s.Revision, diagrams.Vigente, info
	r.Escena = &e
	return r, nil
}
