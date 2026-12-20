package editing

import (
	"diagramas/internal/text"
)

// EstadoGrupo de un grupo de cambios (data-model.md, GrupoCambios.estado).
type EstadoGrupo string

// Estados de los grupos.
const (
	GrupoAplicable     EstadoGrupo = "aplicable"
	GrupoBloqueado     EstadoGrupo = "bloqueado"
	GrupoIndependiente EstadoGrupo = "independiente"
)

// GrupoCambios reúne los documentos que deben cambiar juntos para no romper
// referencias. Se aplica como una operación de 002.
type GrupoCambios struct {
	ID         string
	Documentos []string
	Estado     EstadoGrupo
	Motivo     string
}

// Resultados de aplicar un grupo.
const (
	ResultadoAplicado  = "aplicado"
	ResultadoOmitido   = "omitido"
	ResultadoFallido   = "fallido"
	ResultadoRevertido = "revertido"
)

// ResultadoGrupo informa de lo que pasó con un grupo al aplicar.
type ResultadoGrupo struct {
	GrupoID    string
	Estado     string
	Motivo     string
	Revisiones map[string]int64
	Error      error
}

// grupoListo es un grupo con sus solicitudes, preparado para aplicar.
type grupoListo struct {
	id  string
	sol []Solicitud
}

func longitud(s string) int { return text.LongitudUTF16(s) }

// gruposDe prepara los grupos que se aplican: sin grupos declarados, toda
// la propuesta es un solo grupo.
func gruposDe(p *Propuesta, _ Seleccion) ([]grupoListo, error) {
	g := grupoListo{id: p.ID}
	for _, c := range p.Documentos {
		g.sol = append(g.sol, Solicitud{DocumentoID: c.DocumentoID, RevisionBase: c.RevisionBase, Cambios: c.Cambios})
	}
	return []grupoListo{g}, nil
}

// aplicarGrupos aplica cada grupo como una operación de 002: todo el grupo o
// nada. Si el deshacer no se registra, el grupo se revierte con los textos
// previos y se informa.
func (s *Servicio) aplicarGrupos(p *Propuesta, grupos []grupoListo) []ResultadoGrupo {
	out := make([]ResultadoGrupo, 0, len(grupos))
	for _, g := range grupos {
		out = append(out, s.aplicarGrupo(p, g))
	}
	return out
}

func (s *Servicio) aplicarGrupo(p *Propuesta, g grupoListo) ResultadoGrupo {
	r := ResultadoGrupo{GrupoID: g.id}
	previos := map[string]string{}
	ids := make([]string, 0, len(g.sol))
	sols := make([]Solicitud, 0, len(g.sol))
	for _, x := range g.sol {
		d, err := s.alm.Leer(x.DocumentoID)
		if err != nil {
			r.Estado, r.Error = ResultadoFallido, err
			return r
		}
		previos[x.DocumentoID] = d.Texto
		ids = append(ids, x.DocumentoID)
		sols = append(sols, Solicitud{DocumentoID: x.DocumentoID, RevisionBase: x.RevisionBase, Cambios: enOrdenDescendente(x.Cambios)})
	}
	revs, err := s.alm.Aplicar(g.id, p.Origen, sols)
	if err != nil {
		r.Estado, r.Error = ResultadoFallido, err
		return r
	}
	if err = s.alm.RegistrarDeshacer(g.id, p.Origen, ids); err != nil {
		r.Estado, r.Error = ResultadoRevertido, err
		if errR := s.alm.Restaurar(g.id, previos); errR != nil {
			r.Estado = ResultadoFallido
		}
		return r
	}
	r.Estado, r.Revisiones = ResultadoAplicado, revs
	return r
}
