package services

import (
	"context"

	"diagramas/internal/clock"
	"diagramas/internal/documents"
	"diagramas/internal/history"
	"diagramas/internal/policy"
)

// EtiquetaPrevia marca el punto que se crea antes de restaurar.
const EtiquetaPrevia = "previo-a-operacion"

// CrearPuntoDTO pide un punto manual.
type CrearPuntoDTO struct {
	DocumentoID string `json:"documentoId"`
	Etiqueta    string `json:"etiqueta,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *CrearPuntoDTO) UnmarshalJSON(d []byte) error {
	type alias CrearPuntoDTO
	a, err := decodificar[alias](d, topeRef)
	*x = CrearPuntoDTO(a)
	return err
}

// PuntoRefDTO identifica un punto.
type PuntoRefDTO struct {
	PuntoID string `json:"puntoId"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *PuntoRefDTO) UnmarshalJSON(d []byte) error {
	type alias PuntoRefDTO
	a, err := decodificar[alias](d, topeRef)
	*x = PuntoRefDTO(a)
	return err
}

// PuntoDTO es un punto del historial.
type PuntoDTO struct {
	ID          string `json:"id"`
	DocumentoID string `json:"documentoId"`
	Clase       string `json:"clase"`
	Creado      string `json:"creado"`
	Etiqueta    string `json:"etiqueta,omitempty"`
	Tamano      int64  `json:"tamano"`
}

// PrevisualizacionDTO es el texto de un punto, sin restaurarlo.
type PrevisualizacionDTO struct {
	Punto PuntoDTO `json:"punto"`
	Texto string   `json:"texto"`
}

func puntoDTO(p history.Punto) PuntoDTO {
	return PuntoDTO{ID: p.ID, DocumentoID: p.DocumentoID, Clase: string(p.Clase), Creado: clock.FormatoInstante(p.Creado), Etiqueta: p.Etiqueta, Tamano: p.Tamano}
}

// HistorialService consulta y restaura puntos (RF-009).
type HistorialService struct{ n *Nucleo }

// NuevoHistorial crea el servicio.
func NuevoHistorial(d *Dependencias) *HistorialService { return &HistorialService{n: nucleo(d)} }

// Puntos lista los puntos de un documento.
func (s *HistorialService) Puntos(r RefDocumentoDTO) ([]PuntoDTO, error) {
	ps, err := s.n.hist.Puntos(context.Background(), r.DocumentoID)
	if err != nil {
		return nil, err
	}
	out := make([]PuntoDTO, 0, len(ps))
	for _, p := range ps {
		out = append(out, puntoDTO(p))
	}
	return out, nil
}

// CrearPunto guarda un punto manual con el texto vigente.
func (s *HistorialService) CrearPunto(c CrearPuntoDTO) (PuntoDTO, error) {
	i, err := s.n.docs.Instantanea(c.DocumentoID)
	if err != nil {
		return PuntoDTO{}, err
	}
	p, err := s.n.hist.CrearPunto(context.Background(), c.DocumentoID, []byte(i.Texto), history.Manual, c.Etiqueta)
	s.n.degradado(err)
	return puntoDTO(p), err
}

// Previsualizar devuelve el texto de un punto.
func (s *HistorialService) Previsualizar(r PuntoRefDTO) (PrevisualizacionDTO, error) {
	ctx := context.Background()
	p, err := s.n.hist.Punto(ctx, r.PuntoID)
	if err != nil {
		return PrevisualizacionDTO{}, err
	}
	datos, err := s.n.hist.LeerContenido(ctx, p.ContenidoSHA)
	if err != nil {
		return PrevisualizacionDTO{}, err
	}
	return PrevisualizacionDTO{Punto: puntoDTO(p), Texto: string(datos)}, nil
}

// Restaurar sustituye el texto del documento abierto por el del punto, tras
// crear un punto previo-a-operacion. Es un paso más de deshacer.
func (s *HistorialService) Restaurar(r PuntoRefDTO) (RevisionDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return RevisionDTO{}, err
	}
	ctx := context.Background()
	prev, err := s.Previsualizar(r)
	if err != nil {
		return RevisionDTO{}, err
	}
	id := prev.Punto.DocumentoID
	i, err := s.n.docs.Instantanea(id)
	if err != nil {
		return RevisionDTO{}, err
	}
	if _, err = s.n.hist.CrearPunto(ctx, id, []byte(i.Texto), history.Manual, EtiquetaPrevia); err != nil {
		s.n.degradado(err)
		return RevisionDTO{}, err
	}
	if err = s.n.docs.RestaurarGrupo(map[string]string{id: prev.Texto}, "restaurar-"+r.PuntoID, documents.OrigenCodigo); err != nil {
		return RevisionDTO{}, err
	}
	texto, rev := s.n.docs.Texto(id)
	s.n.degradado(s.n.hist.RegistrarEstado(ctx, history.EntradaDeshacer{DocumentoID: id, Grupo: "restaurar-" + r.PuntoID,
		Origen: string(documents.OrigenCodigo), Ambito: history.AmbitoDocumento, Datos: []byte(texto)}))
	return RevisionDTO{Revision: rev}, nil
}
