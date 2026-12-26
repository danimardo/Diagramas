package services

import (
	"context"
	"strconv"
	"strings"

	"diagramas/internal/clock"
	"diagramas/internal/documents"
	"diagramas/internal/history"
	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// EtiquetaPrevia marca el punto que se crea antes de restaurar.
const EtiquetaPrevia = history.EtiquetaPrevia

// prefijoPaso distingue, en PuntoRefDTO, un paso del historial de un punto:
// «paso:<secuencia>:<documentoId>».
const prefijoPaso = "paso:"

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

// EntradaHistorialDTO es un paso del historial compartido entre código y
// lienzo (010, RF-011). PuntoID sirve para Previsualizar y Restaurar; vacío
// si el paso no se puede restaurar.
type EntradaHistorialDTO struct {
	PuntoID     string `json:"puntoId,omitempty"`
	Grupo       string `json:"grupo"`
	Origen      string `json:"origen"`
	Ambito      string `json:"ambito"`
	Descripcion string `json:"descripcion,omitempty"`
	Instante    string `json:"instante,omitempty"`
	Actual      bool   `json:"actual"`
	Deshecha    bool   `json:"deshecha"`
	Disponible  bool   `json:"disponible"`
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
type HistorialService struct {
	n *Nucleo
	d *Dependencias
}

// NuevoHistorial crea el servicio.
func NuevoHistorial(d *Dependencias) *HistorialService { return &HistorialService{n: nucleo(d), d: d} }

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

// Entradas devuelve los pasos de código y lienzo del documento, del más
// reciente al más antiguo, con la posición actual marcada (010, UI-SCR-020).
func (s *HistorialService) Entradas(r RefDocumentoDTO) ([]EntradaHistorialDTO, error) {
	ps, err := s.n.hist.Entradas(context.Background(), r.DocumentoID)
	if err != nil {
		return nil, err
	}
	out := make([]EntradaHistorialDTO, 0, len(ps))
	for _, p := range ps {
		e := EntradaHistorialDTO{Grupo: p.Grupo, Origen: p.Origen, Ambito: p.Ambito, Descripcion: p.Descripcion,
			Actual: p.Actual, Deshecha: p.Deshecha, Disponible: p.Disponible}
		if !p.Creado.IsZero() {
			e.Instante = clock.FormatoInstante(p.Creado)
		}
		if p.Disponible && p.Ambito == history.AmbitoDocumento {
			e.PuntoID = prefijoPaso + strconv.FormatInt(p.Secuencia, 10) + ":" + r.DocumentoID
		}
		out = append(out, e)
	}
	return out, nil
}

// previsualizarPaso lee el texto de un paso del historial.
func (s *HistorialService) previsualizarPaso(ctx context.Context, puntoID string) (PrevisualizacionDTO, error) {
	sec, doc, ok := strings.Cut(strings.TrimPrefix(puntoID, prefijoPaso), ":")
	n, err := strconv.ParseInt(sec, 10, 64)
	if !ok || err != nil {
		return PrevisualizacionDTO{}, validation.Nuevo(history.CodigoSinHistorial, nil)
	}
	e, err := s.n.hist.LeerPaso(ctx, doc, n)
	if err != nil {
		return PrevisualizacionDTO{}, err
	}
	if e.Ambito != history.AmbitoDocumento {
		return PrevisualizacionDTO{}, validation.Nuevo(history.CodigoEntradaNoValida, nil)
	}
	return PrevisualizacionDTO{Punto: PuntoDTO{ID: puntoID, DocumentoID: doc, Tamano: int64(len(e.Datos))}, Texto: string(e.Datos)}, nil
}

// CrearPunto guarda un punto manual con el texto vigente.
func (s *HistorialService) CrearPunto(c CrearPuntoDTO) (PuntoDTO, error) {
	i, err := s.n.docs.Instantanea(c.DocumentoID)
	if err != nil {
		return PuntoDTO{}, err
	}
	p, err := s.n.hist.CrearPunto(context.Background(), c.DocumentoID, []byte(i.Texto), history.Manual, c.Etiqueta)
	if err != nil {
		s.n.degradado(err)
		return puntoDTO(p), err
	}
	// Un punto manual puede dejar el historial fuera de sus límites (CA-009).
	s.n.purgar(context.Background())
	return puntoDTO(p), nil
}

// Previsualizar devuelve el texto de un punto.
func (s *HistorialService) Previsualizar(r PuntoRefDTO) (PrevisualizacionDTO, error) {
	ctx := context.Background()
	if strings.HasPrefix(r.PuntoID, prefijoPaso) {
		return s.previsualizarPaso(ctx, r.PuntoID)
	}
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
		Origen: string(documents.OrigenCodigo), Descripcion: "restaurar", Ambito: history.AmbitoDocumento, Datos: []byte(texto)}))
	return RevisionDTO{Revision: rev}, nil
}
