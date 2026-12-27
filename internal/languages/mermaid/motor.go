package mermaid

import (
	"context"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/sequence"
	"diagramas/internal/languages/sequence/adaptador"
)

// Motor implementa diagrams.Motor para Mermaid (contrato de escena de 003 y
// contracts/adaptador.md de 009).
type Motor struct {
	an *Analizador
}

// NuevoMotor crea el motor sobre un analizador.
func NuevoMotor(an *Analizador) *Motor { return &Motor{an: an} }

var info = diagrams.MotorInfo{Nombre: "mermaid", Version: VersionMermaid}

// Capacidades declara el motor y el lenguaje Mermaid.
func (m *Motor) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: info, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeMermaid}}
}

// Renderizar detecta la familia y produce la escena:
//   - familia excluida o desconocida: su diagnóstico, sin escena y sin
//     invocar mermaid (RF-114);
//   - sequenceDiagram: la escena del modelo de 007 con la sintaxis Mermaid;
//   - las demás: el dibujo seguro de mermaid y su escena (R-006).
//
// Sin escena, el planificador conserva la última válida como obsoleta
// (RF-052). Los errores del anfitrión y los topes se devuelven como error.
func (m *Motor) Renderizar(ctx context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	if err := ctx.Err(); err != nil {
		return diagrams.ResultadoEscena{}, cancelada()
	}
	if err := TopesPrevios(s.Fuente); err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	doc, d := Detectar(s.Fuente)
	r := diagrams.ResultadoEscena{OperacionID: s.OperacionID, Estado: diagrams.Terminada}
	if d != nil {
		d.DocumentoID = s.DocumentoID
		r.Diagnosticos = []diagrams.Diagnostico{*d}
		return r, nil
	}
	if doc.Familia.Estado == Delegada {
		return adaptador.RenderizarSintaxis(ctx, s, sequence.SintaxisMermaid)
	}
	dib, diags, err := m.an.Dibujar(ctx, s.Fuente)
	if err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	for i := range diags {
		diags[i].DocumentoID = s.DocumentoID
	}
	r.Diagnosticos = diags
	if dib == nil {
		return r, nil
	}
	e := diagrams.Escena{Limites: diagrams.Rect{}}
	if !doc.Familia.SoloVisualizacion {
		e = construirEscena(dib.escena, dib.pos)
		aspecto(doc.Familia.ID, &e, dib.escena)
	} else {
		e.Limites = construirEscena(escenaJS{Limites: dib.escena.Limites}, dib.pos).Limites
	}
	e.DocumentoID, e.Revision, e.Estado, e.Motor = s.DocumentoID, s.Revision, diagrams.Vigente, info
	r.Escena = &e
	return r, nil
}
