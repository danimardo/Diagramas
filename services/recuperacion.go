package services

import (
	"context"
	"slices"

	"diagramas/internal/recovery"
	"diagramas/internal/validation"
)

// ResolverRecuperacionDTO elige una opción verificable (RF-090).
type ResolverRecuperacionDTO struct {
	OperacionID string `json:"operacionId"`
	Accion      string `json:"accion"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ResolverRecuperacionDTO) UnmarshalJSON(d []byte) error {
	type alias ResolverRecuperacionDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ResolverRecuperacionDTO(a)
	return err
}

// ElementoRecuperacionDTO es la situación verificada de un destino.
type ElementoRecuperacionDTO struct {
	DocumentoID string `json:"documentoId"`
	Ruta        string `json:"ruta"`
	Situacion   string `json:"situacion"`
}

// PendienteDTO es una operación interrumpida.
type PendienteDTO struct {
	ID         string                    `json:"id"`
	ProyectoID string                    `json:"proyectoId"`
	Tipo       string                    `json:"tipo"`
	Estado     string                    `json:"estado"`
	Creada     string                    `json:"creada"`
	Elementos  []ElementoRecuperacionDTO `json:"elementos"`
	Opciones   []string                  `json:"opciones"`
}

// RecuperacionService ofrece las operaciones interrumpidas (UI-DEC-005).
type RecuperacionService struct{ n *Nucleo }

// NuevoRecuperacion crea el servicio.
func NuevoRecuperacion(d *Dependencias) *RecuperacionService {
	return &RecuperacionService{n: nucleo(d)}
}

// Pendientes lista las operaciones sin cerrar con su estado verificado.
func (s *RecuperacionService) Pendientes() ([]PendienteDTO, error) {
	ps, err := s.n.diario.Pendientes(context.Background())
	if err != nil {
		return nil, err
	}
	out := make([]PendienteDTO, 0, len(ps))
	for _, p := range ps {
		d := PendienteDTO{ID: p.ID, ProyectoID: p.ProyectoID, Tipo: p.Tipo, Estado: p.Estado, Creada: p.Creada,
			Elementos: make([]ElementoRecuperacionDTO, 0, len(p.Elementos)), Opciones: make([]string, 0, len(p.Opciones))}
		for _, e := range p.Elementos {
			d.Elementos = append(d.Elementos, ElementoRecuperacionDTO{DocumentoID: e.DocumentoID, Ruta: e.Ruta, Situacion: string(e.Situacion)})
		}
		for _, o := range p.Opciones {
			d.Opciones = append(d.Opciones, string(o))
		}
		out = append(out, d)
	}
	return out, nil
}

// Resolver aplica una opción que la verificación ofrece.
func (s *RecuperacionService) Resolver(r ResolverRecuperacionDTO) error {
	ctx := context.Background()
	ps, err := s.n.diario.Pendientes(ctx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(ps, func(p recovery.Pendiente) bool { return p.ID == r.OperacionID })
	if i < 0 {
		return validation.Nuevo(recovery.CodigoOperacionDesconocida, nil)
	}
	if !slices.Contains(ps[i].Opciones, recovery.Opcion(r.Accion)) {
		return validation.Nuevo(CodigoRecuperacionNoValida, nil)
	}
	switch recovery.Opcion(r.Accion) {
	case recovery.OpcionCompletar:
		err = s.n.diario.Completar(ctx, r.OperacionID)
	case recovery.OpcionRevertir:
		err = s.n.diario.Revertir(ctx, r.OperacionID)
	default:
		err = s.n.diario.CerrarManual(ctx, r.OperacionID)
	}
	s.n.refrescarRecuperacion(ctx)
	return err
}
