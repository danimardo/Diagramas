package services

import (
	"context"
	"slices"
	"strconv"
	"time"

	"diagramas/internal/corrections"
	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/languages"
	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

const (
	maxCodigosCorreccion      = 64
	maxCorreccionesAplicadas  = 256
	maxIDCorreccion           = 128
	plazoDiagnosticosCorrecc  = 5 * time.Second
	prefijoGrupoCorreccion    = "correccion:"
	origenCorreccionDocumento = "codigo"
)

// ProponerDTO es la entrada de Proponer: sin códigos, todos los diagnósticos.
type ProponerDTO struct {
	DocumentoID string   `json:"documentoId"`
	Revision    int64    `json:"revision"`
	Codigos     []string `json:"codigos"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ProponerDTO) UnmarshalJSON(d []byte) error {
	type alias ProponerDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ProponerDTO(a)
	return err
}

// AplicarCorreccionesDTO es la entrada de Aplicar: identificadores de Proponer.
type AplicarCorreccionesDTO struct {
	DocumentoID  string   `json:"documentoId"`
	Revision     int64    `json:"revision"`
	Correcciones []string `json:"correcciones"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *AplicarCorreccionesDTO) UnmarshalJSON(d []byte) error {
	type alias AplicarCorreccionesDTO
	a, err := decodificar[alias](d, topeRef)
	*x = AplicarCorreccionesDTO(a)
	return err
}

// DiferenciaDTO muestra lo que hay y lo que habrá en un tramo de la revisión base.
type DiferenciaDTO struct {
	Desde   int    `json:"desde"`
	Hasta   int    `json:"hasta"`
	Antes   string `json:"antes"`
	Despues string `json:"despues"`
}

// CorreccionDTO es una corrección determinista con su diferencia.
type CorreccionDTO struct {
	ID                string          `json:"id"`
	DiagnosticoCodigo string          `json:"diagnosticoCodigo"`
	DocumentoID       string          `json:"documentoId"`
	RevisionBase      int64           `json:"revisionBase"`
	Diferencias       []DiferenciaDTO `json:"diferencias"`
}

// CorreccionesService propone y aplica correcciones deterministas (RF-051, 004 T014).
type CorreccionesService struct {
	d      *Dependencias
	n      *Nucleo
	reg    *languages.Registro
	reglas *activacionReglas
}

// NuevoCorrecciones crea el servicio. Los adaptadores se registran en Dependencias.Lenguajes.
func NuevoCorrecciones(d *Dependencias) *CorreccionesService {
	reg := languages.NuevoRegistro()
	if d != nil && d.Lenguajes != nil {
		reg = d.Lenguajes
	}
	return &CorreccionesService{d: d, n: nucleo(d), reg: reg, reglas: reglasDe(d)}
}

// preparar valida el documento y la revisión y devuelve las propuestas de la
// revisión vigente, que se recalculan en cada llamada: una corrección nunca
// sobrevive a un cambio de revisión.
func (s *CorreccionesService) preparar(documentoID string, revision int64, codigos []string) ([]corrections.Propuesta, int64, error) {
	if s.n == nil {
		return nil, 0, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	inst, err := s.n.docs.Instantanea(documentoID)
	if err != nil {
		return nil, 0, err
	}
	texto, vigente := s.n.docs.Texto(documentoID)
	if revision != vigente {
		return nil, 0, validation.Nuevo(documents.CodigoRevisionObsoleta, nil)
	}
	lenguaje := lenguajeDeTipo(inst.Tipo)
	adaptador, ok := s.reg.Obtener(lenguaje)
	if !ok {
		return nil, vigente, nil
	}
	sintaxis := diagrams.SintaxisDeTipo(inst.Tipo)
	ds := s.diagnosticos(lenguaje, sintaxis, documentoID, vigente, texto)
	filtrados := ds[:0:0]
	apagadas := s.reglas.apagadas()
	for _, d := range ds {
		if len(codigos) > 0 && !slices.Contains(codigos, d.Codigo) {
			continue
		}
		if apagadas[string(lenguaje)+"/"+d.Codigo] {
			continue
		}
		filtrados = append(filtrados, d)
	}
	return corrections.Proponer(adaptador, languages.Fuente{DocumentoID: documentoID, Revision: vigente, Texto: texto, Sintaxis: sintaxis}, filtrados), vigente, nil
}

// diagnosticos pregunta al motor del lenguaje por los diagnósticos de la
// revisión, sin pasar por el planificador de escenas para no cancelar la
// escena que muestra la ventana. Sin motor no hay diagnósticos.
func (s *CorreccionesService) diagnosticos(lenguaje diagrams.Lenguaje, sintaxis, documentoID string, revision int64, texto string) []diagrams.Diagnostico {
	for _, m := range s.n.op.Motores {
		if !slices.Contains(m.Capacidades().Lenguajes, lenguaje) {
			continue
		}
		ctx, cancelar := context.WithTimeout(context.Background(), plazoDiagnosticosCorrecc)
		defer cancelar()
		r, err := m.Renderizar(ctx, diagrams.SolicitudEscena{DocumentoID: documentoID, Revision: revision, Lenguaje: lenguaje, Sintaxis: sintaxis, Fuente: texto})
		if err != nil {
			return []diagrams.Diagnostico{diagrams.DesdeError(err, documentoID)}
		}
		for i := range r.Diagnosticos {
			if r.Diagnosticos[i].DocumentoID == "" {
				r.Diagnosticos[i].DocumentoID = documentoID
			}
		}
		return r.Diagnosticos
	}
	return nil
}

// Proponer devuelve las correcciones deterministas de la revisión vigente,
// con su diferencia. Con una revisión distinta responde DOC-REVISION-OBSOLETA.
func (s *CorreccionesService) Proponer(x ProponerDTO) ([]CorreccionDTO, error) {
	if err := validation.CantidadMax("codigos", len(x.Codigos), maxCodigosCorreccion); err != nil {
		return nil, err
	}
	for _, c := range x.Codigos {
		if err := validation.TextoMax("codigos", c, maxCodigoRegla); err != nil {
			return nil, err
		}
	}
	ps, _, err := s.preparar(x.DocumentoID, x.Revision, x.Codigos)
	if err != nil {
		return nil, err
	}
	out := make([]CorreccionDTO, 0, len(ps))
	for _, p := range ps {
		c := CorreccionDTO{ID: p.ID, DiagnosticoCodigo: p.DiagnosticoCodigo, DocumentoID: p.DocumentoID, RevisionBase: p.RevisionBase,
			Diferencias: make([]DiferenciaDTO, 0, len(p.Diferencias))}
		for _, d := range p.Diferencias {
			c.Diferencias = append(c.Diferencias, DiferenciaDTO{Desde: d.Desde, Hasta: d.Hasta, Antes: d.Antes, Despues: d.Despues})
		}
		out = append(out, c)
	}
	return out, nil
}

// Aplicar aplica las correcciones elegidas como un único cambio, y por tanto
// un único paso de deshacer. Falla sin cambiar nada con DOC-REVISION-OBSOLETA,
// COR-YA-NO-APLICABLE o COR-CAMBIOS-SOLAPADOS.
func (s *CorreccionesService) Aplicar(x AplicarCorreccionesDTO) (RevisionDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return RevisionDTO{}, err
	}
	if err := validation.CantidadMax("correcciones", len(x.Correcciones), maxCorreccionesAplicadas); err != nil {
		return RevisionDTO{}, err
	}
	for _, c := range x.Correcciones {
		if err := validation.TextoMax("correcciones", c, maxIDCorreccion); err != nil {
			return RevisionDTO{}, err
		}
	}
	ps, vigente, err := s.preparar(x.DocumentoID, x.Revision, nil)
	if err != nil {
		return RevisionDTO{}, err
	}
	cambios, err := corrections.Componer(ps, x.Correcciones, vigente)
	if err != nil {
		return RevisionDTO{}, err
	}
	dto := make([]CambioDTO, len(cambios))
	for i, c := range cambios {
		dto[i] = CambioDTO{Desde: c.Desde, Hasta: c.Hasta, Texto: c.Texto}
	}
	return NuevoDocumentos(s.d).AplicarCambios(CambiosDTO{DocumentoID: x.DocumentoID, RevisionBase: vigente, Cambios: dto,
		Grupo: prefijoGrupoCorreccion + x.DocumentoID + ":" + strconv.FormatInt(vigente, 10), Origen: origenCorreccionDocumento})
}
