package services

import (
	"context"
	"path/filepath"
	"slices"

	"diagramas/internal/documents"
	"diagramas/internal/policy"
	"diagramas/internal/projects"
	"diagramas/internal/recovery"
	"diagramas/internal/validation"
)

// EtiquetarDTO sustituye las etiquetas de un documento (011 RF-034).
type EtiquetarDTO struct {
	ProyectoID  string   `json:"proyectoId"`
	DocumentoID string   `json:"documentoId"`
	Etiquetas   []string `json:"etiquetas"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *EtiquetarDTO) UnmarshalJSON(d []byte) error {
	type alias EtiquetarDTO
	a, err := decodificar[alias](d, topeRef)
	*x = EtiquetarDTO(a)
	return err
}

// EtiquetarDocumento guarda las etiquetas en el manifiesto del proyecto.
func (s *ProyectosService) EtiquetarDocumento(x EtiquetarDTO) (ProyectoDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return ProyectoDTO{}, err
	}
	ctx := context.Background()
	p, err := s.n.proyecto(x.ProyectoID)
	if err != nil {
		return ProyectoDTO{}, err
	}
	if motivo := s.n.motivoRestriccion(ctx, p); motivo != "" {
		return ProyectoDTO{}, validation.Nuevo(documents.CodigoSoloLectura, map[string]string{"motivo": motivo})
	}
	if p.soloLectura || p.copia {
		return ProyectoDTO{}, validation.Nuevo(documents.CodigoSoloLectura, nil)
	}
	s.n.guardando.Lock()
	defer s.n.guardando.Unlock()
	if p.paquete != "" && huellaArchivo(p.paquete) != p.huellaPaquete {
		return ProyectoDTO{}, validation.Nuevo(documents.CodigoConflicto, map[string]string{"motivo": "paquete"})
	}
	m := *p.m
	m.Documentos = slices.Clone(p.m.Documentos)
	if err = m.Etiquetar(x.DocumentoID, x.Etiquetas); err != nil {
		return ProyectoDTO{}, err
	}
	datos, err := m.Serializar()
	if err != nil {
		return ProyectoDTO{}, err
	}
	ruta := filepath.Join(p.raiz, projects.ArchivoManifiesto)
	previo, err := contenidoPrevio(ruta)
	if err != nil {
		return ProyectoDTO{}, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	if err = recovery.EscribirSeguro(ruta, datos); err != nil {
		return ProyectoDTO{}, validation.Nuevo(documents.CodigoSinPermiso, map[string]string{"motivo": "escritura"})
	}
	if err = s.n.reempaquetar(p); err != nil {
		deshacerEscritos([]escrito{{ruta, previo}})
		return ProyectoDTO{}, err
	}
	s.n.mu.Lock()
	p.m = &m
	s.n.mu.Unlock()
	return s.n.proyectoDTO(ctx, p)
}
