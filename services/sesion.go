package services

import (
	"context"
	"encoding/json"
	"slices"

	"diagramas/internal/documents"
	"diagramas/internal/history"
	"diagramas/internal/session"
	"diagramas/internal/validation"
)

// ventanaPrincipal es la única ventana de documentos mientras no haya varias.
const ventanaPrincipal = "principal"

// PestanaSesionDTO es una pestaña con su vista: un objeto JSON opaco que la
// interfaz usa para reabrirla (referencia, selección, zoom…).
type PestanaSesionDTO struct {
	DocumentoID string `json:"documentoId"`
	Activa      bool   `json:"activa,omitempty"`
	Vista       string `json:"vista"`
}

// SesionDTO es la sesión de la ventana principal (RF-006).
type SesionDTO struct {
	Pestanas []PestanaSesionDTO `json:"pestanas"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *SesionDTO) UnmarshalJSON(d []byte) error {
	type alias SesionDTO
	a, err := decodificar[alias](d, session.MaxPestanas*(session.MaxVista+1024))
	*x = SesionDTO(a)
	return err
}

// BorradorDTO identifica un «Sin título» que recuperar.
type BorradorDTO struct {
	DocumentoID string `json:"documentoId"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *BorradorDTO) UnmarshalJSON(d []byte) error {
	type alias BorradorDTO
	a, err := decodificar[alias](d, topeRef)
	*x = BorradorDTO(a)
	return err
}

// SesionService guarda y restaura las pestañas y recupera borradores
// (PAR-028, UI-TEST-013). Decidido por delegación: amplía el contrato.
type SesionService struct{ n *Nucleo }

// NuevoSesion crea el servicio.
func NuevoSesion(d *Dependencias) *SesionService { return &SesionService{n: nucleo(d)} }

// Guardar sustituye la sesión guardada.
func (s *SesionService) Guardar(x SesionDTO) error {
	v := session.Ventana{ID: ventanaPrincipal, Pestanas: make([]session.Pestana, 0, len(x.Pestanas))}
	for _, p := range x.Pestanas {
		v.Pestanas = append(v.Pestanas, session.Pestana{DocumentoID: p.DocumentoID, Activa: p.Activa, Vista: json.RawMessage(p.Vista)})
	}
	return s.n.sesion.Guardar(context.Background(), session.Estado{Ventanas: []session.Ventana{v}})
}

// Cargar devuelve la sesión guardada de la ventana principal.
func (s *SesionService) Cargar() (SesionDTO, error) {
	e, err := s.n.sesion.Cargar(context.Background())
	if err != nil {
		return SesionDTO{}, err
	}
	out := SesionDTO{Pestanas: []PestanaSesionDTO{}}
	i := slices.IndexFunc(e.Ventanas, func(v session.Ventana) bool { return v.ID == ventanaPrincipal })
	if i < 0 {
		return out, nil
	}
	for _, p := range e.Ventanas[i].Pestanas {
		out.Pestanas = append(out.Pestanas, PestanaSesionDTO{DocumentoID: p.DocumentoID, Activa: p.Activa, Vista: string(p.Vista)})
	}
	return out, nil
}

// RecuperarBorrador reabre un documento sin ruta con su borrador más
// reciente. Si el documento ya está abierto desde su archivo y sin cambios,
// aplica sobre él el borrador sin tocar el archivo (RF-007, CA-007).
func (s *SesionService) RecuperarBorrador(b BorradorDTO) (DocumentoDTO, error) {
	ctx := context.Background()
	if i, err := s.n.docs.Instantanea(b.DocumentoID); err == nil {
		return s.sobreArchivo(ctx, i)
	}
	ultimo, err := s.ultimoBorrador(ctx, b.DocumentoID)
	if err != nil {
		return DocumentoDTO{}, err
	}
	if ultimo == nil {
		return DocumentoDTO{}, validation.Nuevo(documents.CodigoNoEncontrado, nil)
	}
	datos, err := s.n.hist.LeerContenido(ctx, ultimo.ContenidoSHA)
	if err != nil {
		return DocumentoDTO{}, err
	}
	i, err := s.n.docs.Recuperar(b.DocumentoID, b.Nombre, b.Tipo, string(datos))
	if err != nil {
		return DocumentoDTO{}, err
	}
	s.n.preparar(ctx, i)
	return documentoDTO(i, ""), nil
}

func (s *SesionService) ultimoBorrador(ctx context.Context, id string) (*history.Punto, error) {
	puntos, err := s.n.hist.Puntos(ctx, id)
	if err != nil {
		return nil, err
	}
	var ultimo *history.Punto
	for i := range puntos {
		if puntos[i].Clase == history.Borrador {
			ultimo = &puntos[i]
		}
	}
	return ultimo, nil
}

// sobreArchivo aplica el borrador más reciente a un documento recién abierto.
// Si el archivo cambió después del borrador, queda en conflicto (RF-005).
func (s *SesionService) sobreArchivo(ctx context.Context, i documents.Instantanea) (DocumentoDTO, error) {
	actual := (&DocumentosService{n: s.n}).dto(i)
	if i.Ruta == "" || i.Estado != documents.Limpio || i.SoloLectura {
		return actual, nil
	}
	ultimo, err := s.ultimoBorrador(ctx, i.ID)
	if err != nil {
		return DocumentoDTO{}, err
	}
	if ultimo == nil {
		return actual, nil
	}
	datos, err := s.n.hist.LeerContenido(ctx, ultimo.ContenidoSHA)
	if err != nil {
		return DocumentoDTO{}, err
	}
	r, err := s.n.docs.AplicarBorrador(i.ID, string(datos), ultimo.Creado)
	if err != nil {
		return DocumentoDTO{}, err
	}
	return (&DocumentosService{n: s.n}).dto(r), nil
}

// PermitirCierre autoriza cerrar la ventana cuando la interfaz ya resolvió
// el diálogo de cierre agrupado, y la cierra (RF-007).
func (s *SesionService) PermitirCierre() { s.n.permitirCierre() }
