package services

import (
	"context"
	"slices"

	"diagramas/internal/history"
	"diagramas/internal/policy"
)

// Preferencias › Almacenamiento (002 T086, RF-088): consumo del historial por
// proyecto y tipo, liberación con vista previa y límites editables.

// UsoTipoDTO es el espacio de un tipo de entrada.
type UsoTipoDTO struct {
	Tipo  string `json:"tipo"`
	Bytes int64  `json:"bytes"`
}

// UsoProyectoDTO es el espacio de un proyecto. ID vacío reúne los archivos
// sueltos y lo que no tiene proyecto conocido.
type UsoProyectoDTO struct {
	ID     string       `json:"id"`
	Nombre string       `json:"nombre"`
	Bytes  int64        `json:"bytes"`
	Tipos  []UsoTipoDTO `json:"tipos"`
}

// LimitesHistorialDTO son los límites editables.
type LimitesHistorialDTO struct {
	Dias      int   `json:"dias"`
	Versiones int   `json:"versiones"`
	Megabytes int64 `json:"megabytes"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *LimitesHistorialDTO) UnmarshalJSON(d []byte) error {
	type alias LimitesHistorialDTO
	a, err := decodificar[alias](d, topeRef)
	*x = LimitesHistorialDTO(a)
	return err
}

// AlmacenamientoDTO es el estado de la pantalla.
type AlmacenamientoDTO struct {
	Bytes     int64               `json:"bytes"`
	Proyectos []UsoProyectoDTO    `json:"proyectos"`
	Limites   LimitesHistorialDTO `json:"limites"`
}

// LiberarHistorialDTO elige de qué proyectos se liberan puntos automáticos.
type LiberarHistorialDTO struct {
	Proyectos []string `json:"proyectos"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *LiberarHistorialDTO) UnmarshalJSON(d []byte) error {
	type alias LiberarHistorialDTO
	a, err := decodificar[alias](d, topeRef)
	*x = LiberarHistorialDTO(a)
	return err
}

// LiberacionDTO es lo que se quita, o se quitaría.
type LiberacionDTO struct {
	Puntos int   `json:"puntos"`
	Bytes  int64 `json:"bytes"`
}

// ordenTipos fija el orden en que se muestran los tipos.
var ordenTipos = []string{"manual", "emergencia", "borrador", "deshacer", "automatico"}

func limitesDe(x LimitesHistorialDTO) history.Limites {
	// Un valor enorme de megabytes se satura para que no desborde al escalar.
	return history.Limites{Dias: x.Dias, VersionesPorDocumento: x.Versiones,
		BytesTotales: max(min(x.Megabytes, history.MaxBytes>>20+1), 0) << 20}
}

// Almacenamiento devuelve el consumo del historial y sus límites.
func (s *HistorialService) Almacenamiento() (AlmacenamientoDTO, error) {
	ctx := context.Background()
	usos, err := s.n.hist.Desglose(ctx)
	if err != nil {
		return AlmacenamientoDTO{}, err
	}
	c, err := s.n.hist.Consumo(ctx)
	if err != nil {
		return AlmacenamientoDTO{}, err
	}
	l := s.n.hist.Limites()
	out := AlmacenamientoDTO{Bytes: c.Bytes, Proyectos: []UsoProyectoDTO{},
		Limites: LimitesHistorialDTO{Dias: l.Dias, Versiones: l.VersionesPorDocumento, Megabytes: l.BytesTotales >> 20}}
	for _, u := range usos {
		i := slices.IndexFunc(out.Proyectos, func(p UsoProyectoDTO) bool { return p.ID == u.ProyectoID })
		if i < 0 {
			i = len(out.Proyectos)
			out.Proyectos = append(out.Proyectos, UsoProyectoDTO{ID: u.ProyectoID, Nombre: u.Nombre})
		}
		out.Proyectos[i].Bytes += u.Bytes
		out.Proyectos[i].Tipos = append(out.Proyectos[i].Tipos, UsoTipoDTO{Tipo: u.Tipo, Bytes: u.Bytes})
	}
	for _, p := range out.Proyectos {
		slices.SortFunc(p.Tipos, func(a, b UsoTipoDTO) int {
			return slices.Index(ordenTipos, a.Tipo) - slices.Index(ordenTipos, b.Tipo)
		})
	}
	return out, nil
}

// PrevisualizarLiberacion dice qué quitaría Liberar, sin cambiar nada.
func (s *HistorialService) PrevisualizarLiberacion(x LiberarHistorialDTO) (LiberacionDTO, error) {
	l, err := s.n.hist.VistaLiberar(context.Background(), x.Proyectos)
	return LiberacionDTO(l), err
}

// Liberar quita los puntos automáticos de los proyectos elegidos; nunca
// borradores, puntos manuales o de emergencia ni copias.
func (s *HistorialService) Liberar(x LiberarHistorialDTO) (LiberacionDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return LiberacionDTO{}, err
	}
	ctx := context.Background()
	l, err := s.n.hist.Liberar(ctx, x.Proyectos)
	if err == nil {
		s.n.purgar(ctx) // puede dejar de haber un límite superado
	}
	return LiberacionDTO(l), err
}

// PrevisualizarLimites dice qué quitaría la retención con otros límites.
func (s *HistorialService) PrevisualizarLimites(x LimitesHistorialDTO) (LiberacionDTO, error) {
	l, err := s.n.hist.VistaLimites(context.Background(), limitesDe(x))
	return LiberacionDTO(l), err
}

// GuardarLimites guarda los límites y los aplica.
func (s *HistorialService) GuardarLimites(x LimitesHistorialDTO) (AlmacenamientoDTO, error) {
	if err := s.n.exigir(policy.OpEditar); err != nil {
		return AlmacenamientoDTO{}, err
	}
	ctx := context.Background()
	if err := s.n.hist.FijarLimites(ctx, limitesDe(x)); err != nil {
		return AlmacenamientoDTO{}, err
	}
	s.n.purgar(ctx)
	return s.Almacenamiento()
}
