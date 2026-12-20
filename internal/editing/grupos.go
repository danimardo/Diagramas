package editing

import (
	"context"
	"slices"
	"strings"

	"diagramas/internal/documents"
	"diagramas/internal/languages"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// EstadoGrupo de un grupo de cambios (data-model.md, GrupoCambios.estado).
type EstadoGrupo string

// Estados de los grupos (R-005): aplicable si depende de otros documentos y
// es seguro; independiente si no depende de ninguno; bloqueado si algún
// documento no se puede escribir o está en conflicto.
const (
	GrupoAplicable     EstadoGrupo = "aplicable"
	GrupoBloqueado     EstadoGrupo = "bloqueado"
	GrupoIndependiente EstadoGrupo = "independiente"
)

// Motivos de un grupo bloqueado.
const (
	MotivoSoloLectura = "solo-lectura"
	MotivoConflicto   = "conflicto"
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

// CambioMasivo son los cambios de un documento dentro de un cambio masivo,
// con las claves de dependencia que comparte con otros documentos (por
// ejemplo, el símbolo que renombra). Sin claves, el documento es
// independiente.
type CambioMasivo struct {
	DocumentoID  string
	RevisionBase int64
	Cambios      []languages.Cambio
	Claves       []string
}

// grupoListo es un grupo con sus solicitudes, preparado para aplicar.
type grupoListo struct {
	GrupoCambios
	sol []Solicitud
}

func longitud(s string) int { return text.LongitudUTF16(s) }

// formarGrupos une los documentos que comparten alguna clave (unión de
// conjuntos). El identificador es estable: el de su primer documento.
func formarGrupos(cs []CambioMasivo) []grupoListo {
	padre := make([]int, len(cs))
	for i := range padre {
		padre[i] = i
	}
	raiz := func(i int) int {
		for padre[i] != i {
			padre[i] = padre[padre[i]]
			i = padre[i]
		}
		return i
	}
	duenio := map[string]int{}
	for i, c := range cs {
		for _, k := range c.Claves {
			if j, ok := duenio[k]; ok {
				padre[raiz(i)] = raiz(j)
			} else {
				duenio[k] = i
			}
		}
	}
	por := map[int]*grupoListo{}
	var orden []int
	for i, c := range cs {
		r := raiz(i)
		g, ok := por[r]
		if !ok {
			g = &grupoListo{}
			por[r] = g
			orden = append(orden, r)
		}
		g.Documentos = append(g.Documentos, c.DocumentoID)
		g.sol = append(g.sol, Solicitud{DocumentoID: c.DocumentoID, RevisionBase: c.RevisionBase, Cambios: c.Cambios})
		if len(c.Claves) > 0 {
			g.Estado = GrupoAplicable
		}
	}
	out := make([]grupoListo, 0, len(orden))
	for _, r := range orden {
		g := por[r]
		slices.Sort(g.Documentos)
		g.ID = "grupo:" + g.Documentos[0]
		if g.Estado == "" {
			g.Estado = GrupoIndependiente
		}
		out = append(out, *g)
	}
	slices.SortFunc(out, func(a, b grupoListo) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// evaluar bloquea el grupo si algún documento no se puede escribir o está en
// conflicto con el disco (huella de 002).
func (s *Servicio) evaluar(g *grupoListo) {
	for _, id := range g.Documentos {
		d, err := s.alm.Leer(id)
		switch {
		case err != nil:
			g.Estado, g.Motivo = GrupoBloqueado, "no-encontrado"
		case d.SoloLectura:
			g.Estado, g.Motivo = GrupoBloqueado, MotivoSoloLectura
		case d.EnConflicto:
			g.Estado, g.Motivo = GrupoBloqueado, MotivoConflicto
		default:
			continue
		}
		return
	}
}

// ProponerMasivo crea una propuesta de varios documentos dividida en grupos
// por dependencia (RF-089). Nada se aplica hasta Aplicar.
func (s *Servicio) ProponerMasivo(operacion string, cs []CambioMasivo) (Propuesta, error) {
	if len(cs) == 0 {
		return Propuesta{}, noValida("cambios")
	}
	p := &Propuesta{Operacion: operacion, Origen: OrigenRefactor, RequiereRevision: true, masivo: slices.Clone(cs)}
	for _, c := range cs {
		d, err := s.alm.Leer(c.DocumentoID)
		if err != nil {
			return Propuesta{}, err
		}
		if d.Revision != c.RevisionBase {
			return Propuesta{}, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
		}
		if _, err = AplicarCambios(d.Texto, c.Cambios); err != nil {
			return Propuesta{}, err
		}
		p.Documentos = append(p.Documentos, CambiosPropuestos{DocumentoID: c.DocumentoID, RevisionBase: c.RevisionBase, Cambios: c.Cambios,
			Diferencias: diferencias(d.Texto, c.Cambios)})
	}
	for _, g := range formarGrupos(cs) {
		s.evaluar(&g)
		p.Grupos = append(p.Grupos, g.GrupoCambios)
	}
	return s.guardar(p), nil
}

// gruposDe prepara los grupos que se aplican según la propuesta y la
// selección: por ocurrencias (renombrado), por cambio masivo o, si no, toda
// la propuesta como un solo grupo.
func (s *Servicio) gruposDe(p *Propuesta, sel Seleccion) ([]grupoListo, error) {
	var gs []grupoListo
	switch {
	case len(p.Ocurrencias) > 0:
		cs, err := cambiosDeOcurrencias(p, sel.Ocurrencias)
		if err != nil {
			return nil, err
		}
		gs = formarGrupos(cs)
	case len(p.masivo) > 0:
		gs = formarGrupos(p.masivo)
	default:
		g := grupoListo{GrupoCambios: GrupoCambios{ID: p.ID, Estado: GrupoIndependiente}}
		for _, c := range p.Documentos {
			g.Documentos = append(g.Documentos, c.DocumentoID)
			g.sol = append(g.sol, Solicitud{DocumentoID: c.DocumentoID, RevisionBase: c.RevisionBase, Cambios: c.Cambios})
		}
		gs = []grupoListo{g}
	}
	if len(sel.Grupos) > 0 {
		gs = slices.DeleteFunc(gs, func(g grupoListo) bool { return !slices.Contains(sel.Grupos, g.ID) })
		if len(gs) == 0 {
			return nil, noValida("grupos")
		}
	}
	for i := range gs {
		s.evaluar(&gs[i])
	}
	return gs, nil
}

// aplicarGrupos aplica cada grupo seguro como una operación de 002; los
// bloqueados se omiten y se informan, y uno que falla no impide los demás.
func (s *Servicio) aplicarGrupos(ctx context.Context, p *Propuesta, grupos []grupoListo) []ResultadoGrupo {
	out := make([]ResultadoGrupo, 0, len(grupos))
	for _, g := range grupos {
		deshacer := p.ID
		if len(grupos) > 1 {
			deshacer = p.ID + "/" + g.ID
		}
		if g.Estado == GrupoBloqueado {
			out = append(out, ResultadoGrupo{GrupoID: g.ID, Estado: ResultadoOmitido, Motivo: g.Motivo, Error: errorBloqueo(g.Motivo)})
			continue
		}
		if err := s.verificarGrupo(ctx, p, g); err != nil {
			out = append(out, ResultadoGrupo{GrupoID: g.ID, Estado: ResultadoFallido, Error: err})
			continue
		}
		out = append(out, s.aplicarGrupo(p, g, deshacer))
	}
	return out
}

func errorBloqueo(motivo string) error {
	switch motivo {
	case MotivoSoloLectura:
		return validation.Nuevo(documents.CodigoSoloLectura, nil)
	case MotivoConflicto:
		return validation.Nuevo(documents.CodigoConflicto, nil)
	}
	return validation.Nuevo(documents.CodigoNoEncontrado, nil)
}

// verificarGrupo vuelve a analizar el texto resultante de cada documento
// antes de aplicar, si la propuesta lo pide (renombrado).
func (s *Servicio) verificarGrupo(ctx context.Context, p *Propuesta, g grupoListo) error {
	if p.verificar == nil {
		return nil
	}
	for _, x := range g.sol {
		d, err := s.alm.Leer(x.DocumentoID)
		if err != nil {
			return err
		}
		nuevo, err := AplicarCambios(d.Texto, x.Cambios)
		if err != nil {
			return err
		}
		if err = p.verificar(ctx, d, nuevo); err != nil {
			return err
		}
	}
	return nil
}

func (s *Servicio) aplicarGrupo(p *Propuesta, g grupoListo, deshacer string) ResultadoGrupo {
	r := ResultadoGrupo{GrupoID: g.ID}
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
	revs, err := s.alm.Aplicar(deshacer, p.Origen, sols)
	if err != nil {
		r.Estado, r.Error = ResultadoFallido, err
		return r
	}
	if err = s.alm.RegistrarDeshacer(deshacer, p.Origen, ids); err != nil {
		r.Estado, r.Error = ResultadoRevertido, err
		if errR := s.alm.Restaurar(deshacer, previos); errR != nil {
			r.Estado = ResultadoFallido
		}
		return r
	}
	r.Estado, r.Revisiones = ResultadoAplicado, revs
	return r
}
